package server

import (
	"core/internal/config"
	"core/internal/handlers"
	"core/internal/middleware"
	"core/internal/repository"
	"core/internal/services"
	"core/internal/events"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type Server struct {
	router     *chi.Mux
	repos      *repository.Repositories
	handlers   *handlers.Handlers
	cfg        *config.Config
	logger     *zap.Logger
	httpServer *http.Server
}

func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Initialize repositories (подключается через pgDoorman по умолчанию)
	repos, err := repository.NewRepositories(cfg, logger)
	if err != nil {
		return nil, err
	}

	// Initialize event producer
	eventProducer := events.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.TopicPrefix, logger)

	// Initialize services
	transactionService := services.NewTransactionService(
		repos.Transaction,
		repos.Account,
		repos.Goal,
		repos.BatchJob,
		repos.Outbox,
		eventProducer,
		logger,
	)

	accountService := services.NewAccountService(repos.Account, logger)
	goalService := services.NewGoalService(repos.Goal, logger)
	bankService := services.NewBankService(repos.Bank, logger)
	categoryService := services.NewCategoryService(repos.Category, repos.Supercategory, logger)
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	authService, err := services.NewAuthService(
		repos.Auth,
		cfg.Auth.PrivateKeyPath,
		cfg.Auth.PublicKeyPath,
		cfg.Auth.Issuer,
		cfg.Auth.Audience,
		cfg.Auth.TokenTTL,
		cfg.Auth.RefreshTokenTTL,
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth service: %w", err)
	}
	calculatorService := services.NewCalculatorService(logger)
	investmentService := services.NewInvestmentService(repos.Investment, logger)
	viewRefreshService := services.NewViewRefreshService(repos.ViewRefresh, logger)

	appHandlers := handlers.NewHandlers(
		transactionService,
		accountService,
		goalService,
		bankService,
		categoryService,
		analyticsService,
		authService,
		calculatorService,
		investmentService,
		viewRefreshService,
		logger,
	)

	// Initialize Kafka consumers with idempotency and DLQ support
	// Consumer for transactions.classified (ML → Core)
	classifiedHandler := events.NewTransactionsClassifiedHandler(transactionService, logger)
	classifiedConsumer := events.NewConsumer(
		cfg.Kafka.Brokers,
		"core-service",
		"transactions.classified",
		cfg.Kafka.TopicPrefix,
		logger,
		repos.ProcessedEvent,
		repos.DLQ,
	)
	classifiedConsumer.SetHandler(classifiedHandler)
	go classifiedConsumer.Start(context.Background())

	// Consumer for parser.csv.parsed (Parser → Core) with batch processing
	parserHandler := events.NewParserCSVParsedHandler(transactionService, logger)
	parserConsumer := events.NewConsumer(
		cfg.Kafka.Brokers,
		"core-service",
		"parser.csv.parsed",
		cfg.Kafka.TopicPrefix,
		logger,
		repos.ProcessedEvent,
		repos.DLQ,
	)
	parserConsumer.SetHandler(parserHandler)
	go parserConsumer.Start(context.Background())

	server := &Server{
		router:   chi.NewRouter(),
		repos:    repos,
		handlers: appHandlers,
		cfg:      cfg,
		logger:   logger,
	}

	// Initialize health handler
	healthHandler := handlers.NewHealthHandler(repos.DB(), eventProducer.GetWriter(), logger)
	
	server.setupRoutes(healthHandler)

	// Start scheduled view refresh (4 times per day - every 6 hours)
	go viewRefreshService.StartScheduledRefresh(context.Background())

	return server, nil
}

func (s *Server) setupRoutes(healthHandler *handlers.HealthHandler) {
	// Add Prometheus metrics middleware
	s.router.Use(middleware.MetricsMiddleware("core"))
	
	s.router.Use(chiMiddleware.RequestID)
	s.router.Use(middleware.LoggingMiddleware(s.logger))
	s.router.Use(chiMiddleware.Recoverer)

	// Metrics endpoint
	s.router.Handle("/metrics", promhttp.Handler())

	// Health endpoints
	healthHandler.RegisterRoutes(s.router)
	
	// Legacy health check (keep for backward compatibility)
	s.router.Get("/healthz", s.healthCheck)
	s.router.Head("/healthz", s.healthCheck)

	// API routes
	s.router.Route("/api/v1", func(r chi.Router) {
		// Auth routes (без TenantMiddleware - публичные endpoints)
		// Apply rate limiting to auth endpoints: 5 requests per minute per IP
		r.With(middleware.RateLimitMiddleware(5, 1*time.Minute, s.logger)).Post("/auth/register", s.handlers.Auth.Register)
		r.With(middleware.RateLimitMiddleware(5, 1*time.Minute, s.logger)).Post("/auth/login", s.handlers.Auth.Login)
		r.With(middleware.RateLimitMiddleware(5, 1*time.Minute, s.logger)).Post("/auth/refresh", s.handlers.Auth.Refresh)
		
		// Protected routes (требуют TenantMiddleware)
		r.Group(func(r chi.Router) {
			r.Use(middleware.TenantMiddleware)
			
			// Auth protected endpoint
			r.Get("/auth/me", s.handlers.Auth.GetMe)

			// Transactions
			r.Post("/transactions", s.handlers.Transaction.Create)
			r.Get("/transactions", s.handlers.Transaction.List)
			r.Get("/transactions/{id}", s.handlers.Transaction.GetByID)
			r.Patch("/transactions/{id}", s.handlers.Transaction.Update)
			r.Delete("/transactions/{id}", s.handlers.Transaction.Delete)
			r.Post("/transactions/batch", s.handlers.Transaction.BatchCreate)

			// Accounts
			r.Get("/accounts", s.handlers.Account.List)
			r.Post("/accounts", s.handlers.Account.Create)
			r.Get("/accounts/{id}", s.handlers.Account.GetByID)
			r.Put("/accounts/{id}", s.handlers.Account.Update)
			r.Delete("/accounts/{id}", s.handlers.Account.Delete)

			// Categories
			r.Get("/categories", s.handlers.Category.List)
			r.Post("/categories", s.handlers.Category.Create)
			r.Get("/categories/{id}", s.handlers.Category.GetByID)
			r.Put("/categories/{id}", s.handlers.Category.Update)
			r.Delete("/categories/{id}", s.handlers.Category.Delete)

			// Supercategories
			r.Get("/supercategories", s.handlers.Category.ListSupercategories)
			r.Post("/supercategories", s.handlers.Category.CreateSupercategory)
			r.Get("/supercategories/{id}", s.handlers.Category.GetSupercategoryByID)
			r.Put("/supercategories/{id}", s.handlers.Category.UpdateSupercategory)
			r.Delete("/supercategories/{id}", s.handlers.Category.DeleteSupercategory)

			// Banks
			r.Get("/banks", s.handlers.Bank.List)
			r.Post("/banks", s.handlers.Bank.Create)
			r.Get("/banks/{id}", s.handlers.Bank.GetByID)
			r.Put("/banks/{id}", s.handlers.Bank.Update)
			r.Delete("/banks/{id}", s.handlers.Bank.Delete)

			// Goals
			r.Get("/goals", s.handlers.Goal.List)
			r.Post("/goals", s.handlers.Goal.Create)
			r.Get("/goals/{id}", s.handlers.Goal.GetByID)
			r.Put("/goals/{id}", s.handlers.Goal.Update)
			r.Delete("/goals/{id}", s.handlers.Goal.Delete)
			r.Get("/goals/{id}/contributions", s.handlers.Goal.GetContributions)

			// Analytics
			r.Get("/analytics/summary", s.handlers.Analytics.GetSummary)
			r.Get("/analytics/categories", s.handlers.Analytics.GetCategoryAggregation)
			r.Get("/analytics/trends", s.handlers.Analytics.GetMonthlyTrends)
			r.Get("/analytics/top-categories", s.handlers.Analytics.GetTopCategories)
			r.Get("/analytics/accounts", s.handlers.Analytics.GetAccountAggregation)
			r.Get("/analytics/banks", s.handlers.Analytics.GetBankAggregation)
			
			// View Refresh (on-demand)
			r.Post("/analytics/views/refresh", s.handlers.ViewRefresh.RefreshUserViews)
			r.Post("/analytics/views/refresh/{userID}", s.handlers.ViewRefresh.RefreshViewsForUser)

			// Calculators
			r.Get("/calculators", s.handlers.Calculator.ListCalculators)
			r.Post("/calculators/{name}", s.handlers.Calculator.Calculate)

			// ML integration (internal)
			r.Patch("/internal/ml/transactions/{id}/classify", s.handlers.ML.Classify)

			// Investments
			// Accounts
			r.Post("/investments/accounts", s.handlers.Investment.CreateAccount)
			r.Get("/investments/accounts", s.handlers.Investment.ListAccounts)
			
			// Assets
			r.Post("/investments/assets", s.handlers.Investment.CreateAsset)
			r.Get("/investments/assets", s.handlers.Investment.ListAssets)
			
			// Transactions
			r.Post("/investments/transactions", s.handlers.Investment.CreateTransaction)
			r.Get("/investments/accounts/{accountID}/transactions", s.handlers.Investment.ListTransactions)
			
			// Portfolio
			r.Get("/investments/portfolio/summary", s.handlers.Investment.GetPortfolioSummary)
			r.Get("/investments/accounts/{accountID}/positions", s.handlers.Investment.GetPositions)
			r.Get("/investments/accounts/{accountID}/positions/details", s.handlers.Investment.GetPositionsWithDetails)
			r.Get("/investments/accounts/{accountID}/value", s.handlers.Investment.CalculateAccountValue)
			r.Get("/investments/accounts/{accountID}/pnl", s.handlers.Investment.CalculateAccountPnL)
		})
	})

	// 404 handler для API routes
	s.router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		// Логируем все 404 для отладки
		s.logger.Warn("404 not found",
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.String("raw_query", r.URL.RawQuery),
		)
		
		// Если это API запрос, возвращаем JSON
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":  "endpoint not found",
				"path":   r.URL.Path,
				"method": r.Method,
			})
			return
		}
		// Для остальных запросов возвращаем обычный 404
		http.NotFound(w, r)
	})
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	// Simple health check
	// In production, this should check database and Kafka connectivity
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}


func (s *Server) Start() error {
	s.httpServer = &http.Server{
		Addr:         s.cfg.Server.Address,
		Handler:      s.router,
		ReadTimeout:  time.Duration(s.cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.cfg.Server.WriteTimeout) * time.Second,
	}

	s.logger.Info("starting server", zap.String("address", s.cfg.Server.Address))
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

func (s *Server) Close() {
	s.repos.Close()
}

