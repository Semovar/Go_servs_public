package server

import (
	_ "embed"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gateway/internal/clients"
	"gateway/internal/config"
	"gateway/internal/handlers"
	"gateway/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

//go:embed openapi.yaml
var openAPISpec []byte

type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
	router     *gin.Engine
	redisClient *redis.Client
}

func New(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Set Gin mode
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Initialize clients
	coreClient, err := clients.NewCoreClient(cfg.Core.BaseURL, time.Duration(cfg.Core.Timeout)*time.Second, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create core client: %w", err)
	}

	parserClient, err := clients.NewParserClient(cfg.Parser.BaseURL, time.Duration(cfg.Parser.Timeout)*time.Second, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create parser client: %w", err)
	}

	analyticsClient, err := clients.NewAnalyticsClient(cfg.Analytics.BaseURL, time.Duration(cfg.Analytics.Timeout)*time.Second, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create analytics client: %w", err)
	}

	// Initialize auth
	authMiddleware, err := middleware.NewAuthMiddleware(cfg.Auth, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth middleware: %w", err)
	}

	// Initialize Redis client for rate limiting
	var redisClient *redis.Client
	var rateLimiter middleware.RateLimiterInterface
	
	if cfg.RateLimit.Enabled {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		})

		// Test Redis connection
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		if err := redisClient.Ping(ctx).Err(); err != nil {
			logger.Warn("Failed to connect to Redis, falling back to in-memory rate limiting",
				zap.String("redis_addr", cfg.Redis.Addr),
				zap.Error(err),
			)
			// Close Redis client if connection failed
			redisClient.Close()
			redisClient = nil
			// Fallback to in-memory rate limiter
			rateLimiter = middleware.NewInMemoryRateLimiter(
				cfg.RateLimit.Requests,
				time.Duration(cfg.RateLimit.Window)*time.Second,
			)
		} else {
			logger.Info("Connected to Redis for rate limiting",
				zap.String("redis_addr", cfg.Redis.Addr),
			)
			// Use Redis-based rate limiter
			rateLimiter = middleware.NewRedisRateLimiter(
				redisClient,
				cfg.RateLimit.Requests,
				time.Duration(cfg.RateLimit.Window)*time.Second,
				logger,
			)
		}
	}

	// Initialize handlers
	h := handlers.New(coreClient, parserClient, analyticsClient, logger)

	// Apply global middleware
	// Security headers must be first
	router.Use(middleware.SecurityHeaders())
	// CORS must be early to set headers before other middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.RequestID())
	// Request timeout - must be early to set timeout context for all downstream operations
	router.Use(middleware.RequestTimeout(time.Duration(cfg.Server.RequestTimeout)*time.Second, logger))
	router.Use(middleware.Logger(logger))

	// Health and metrics endpoints (no auth)
	// Поддерживаем GET и HEAD для healthcheck
	router.GET("/healthz", h.Health)
	router.HEAD("/healthz", h.Health)
	router.GET("/health/live", h.HealthLive)
	router.GET("/health/ready", h.HealthReady)
	router.GET("/health", h.Health)
	
	// Admin role check endpoint (for nginx auth_request)
	// Requires JWT authentication but no specific role check in middleware
	adminCheck := router.Group("")
	adminCheck.Use(authMiddleware.RequireAuth())
	adminCheck.GET("/auth/check-admin", h.CheckAdminRole)
	if cfg.Metrics.Enabled {
		router.GET(cfg.Metrics.Path, middleware.Metrics())
		// Add metrics middleware to all routes
		router.Use(middleware.MetricsMiddleware())
	}

	// Swagger UI - serve OpenAPI spec
	// CORS middleware will handle headers automatically
	router.GET("/api/openapi.yaml", func(c *gin.Context) {
		c.Header("Content-Type", "application/yaml; charset=utf-8")
		c.Data(http.StatusOK, "application/yaml", openAPISpec)
	})

	// Swagger UI HTML page
	router.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, swaggerUIHTML)
	})
	router.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/docs")
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth routes (no JWT required)
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
			auth.POST("/refresh", h.Refresh)
			auth.GET("/me", authMiddleware.RequireAuth(), h.GetMe)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(authMiddleware.RequireAuth())
		
		// Rate limiting per tenant (using Redis or in-memory fallback)
		if rateLimiter != nil {
			protected.Use(rateLimiter.Middleware())
		}

		// Banks
		protected.GET("/banks", h.ListBanks)
		protected.POST("/banks", h.CreateBank)
		protected.GET("/banks/:id", h.GetBankByID)
		protected.PUT("/banks/:id", h.UpdateBank)
		protected.DELETE("/banks/:id", h.DeleteBank)

		// Accounts
		protected.GET("/accounts", h.ListAccounts)
		protected.POST("/accounts", h.CreateAccount)
		protected.GET("/accounts/:id", h.GetAccountByID)
		protected.PUT("/accounts/:id", h.UpdateAccount)
		protected.DELETE("/accounts/:id", h.DeleteAccount)

		// Categories
		protected.GET("/categories", h.ListCategories)
		protected.POST("/categories", h.CreateCategory)
		protected.GET("/categories/:id", h.GetCategoryByID)
		protected.PUT("/categories/:id", h.UpdateCategory)
		protected.DELETE("/categories/:id", h.DeleteCategory)

		// Supercategories
		protected.GET("/supercategories", h.ListSupercategories)
		protected.POST("/supercategories", h.CreateSupercategory)
		protected.GET("/supercategories/:id", h.GetSupercategoryByID)
		protected.PUT("/supercategories/:id", h.UpdateSupercategory)
		protected.DELETE("/supercategories/:id", h.DeleteSupercategory)

		// Transactions
		protected.POST("/transactions", h.CreateTransaction)
		protected.GET("/transactions", h.ListTransactions)
		protected.GET("/transactions/:id", h.GetTransaction)
		protected.PATCH("/transactions/:id", h.UpdateTransaction)
		protected.DELETE("/transactions/:id", h.DeleteTransaction)
		protected.POST("/transactions/batch", h.BatchCreateTransactions)

		// Parser
		protected.POST("/parser/upload", h.UploadFile)
		protected.GET("/parser/result/:job_id", h.GetParserResult)
		protected.POST("/parser/commit/:job_id", h.CommitParserResult)

		// Goals
		protected.GET("/goals", h.ListGoals)
		protected.POST("/goals", h.CreateGoal)
		protected.GET("/goals/:id", h.GetGoalByID)
		protected.PUT("/goals/:id", h.UpdateGoal)
		protected.DELETE("/goals/:id", h.DeleteGoal)
		protected.GET("/goals/:id/contributions", h.GetGoalContributions)

		// Analytics (basic - from Core)
		protected.GET("/analytics/summary", h.GetAnalyticsSummary)
		protected.GET("/analytics/categories", h.GetCategoryAggregation)
		protected.GET("/analytics/trends", h.GetMonthlyTrends)
		protected.GET("/analytics/top-categories", h.GetTopCategories)

		// Analytics (advanced - from Analytics Service)
		protected.GET("/analytics/user-summary", h.GetAnalyticsUserSummary)
		protected.GET("/analytics/trends-advanced", h.GetAnalyticsTrends)
		protected.GET("/analytics/budget", h.GetAnalyticsBudget)
		protected.GET("/analytics/forecast", h.GetAnalyticsForecast)
		protected.GET("/analytics/anomalies", h.GetAnalyticsAnomalies)

		// Calculators
		protected.GET("/calculators", h.ListCalculators)
		protected.POST("/calculators/:name", h.Calculate)
	}

	// 404 handler для API routes - возвращаем JSON вместо HTML
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		
		// Логируем все 404 для диагностики
		logger.Warn("Route not found",
			zap.String("path", path),
			zap.String("method", method),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)
		
		// Если это API запрос, возвращаем JSON
		if strings.HasPrefix(path, "/api/") {
			// Проверяем, может быть это неправильный метод HTTP
			errorMsg := "endpoint not found"
			details := []string{
				fmt.Sprintf("Path: %s", path),
				fmt.Sprintf("Method: %s", method),
			}
			
			// Подсказки для частых ошибок
			if path == "/api/v1/auth/login" && method != "POST" {
				details = append(details, "Hint: /api/v1/auth/login requires POST method")
			}
			if path == "/api/v1/auth/register" && method != "POST" {
				details = append(details, "Hint: /api/v1/auth/register requires POST method")
			}
			if path == "/api/v1/auth/me" && method != "GET" {
				details = append(details, "Hint: /api/v1/auth/me requires GET method with Authorization header")
			}
			
			c.JSON(http.StatusNotFound, gin.H{
				"error":  errorMsg,
				"path":   path,
				"method": method,
				"details": details,
			})
			return
		}
		// Для не-API запросов (статические файлы, которые не должны попадать сюда)
		// Возвращаем 404 с правильным Content-Type
		// Это помогает браузеру правильно обработать ошибку
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.String(http.StatusNotFound, "404 page not found")
	})
	
	srv := &Server{
		router:      router,
		logger:      logger,
		redisClient: redisClient,
		httpServer: &http.Server{
			Addr:           cfg.Server.Address,
			Handler:        router,
			ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,
			WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second,
			IdleTimeout:    time.Duration(cfg.Server.IdleTimeout) * time.Second,
			MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
		},
	}

	return srv, nil
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	// Close Redis connection if it exists
	if s.redisClient != nil {
		if err := s.redisClient.Close(); err != nil {
			s.logger.Warn("Error closing Redis connection", zap.Error(err))
		}
	}
	return s.httpServer.Shutdown(ctx)
}

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Swagger UI - Budget SaaS API</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: "/api/openapi.yaml",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                validatorUrl: null,
                tryItOutEnabled: true
            });
        };
    </script>
</body>
</html>`

