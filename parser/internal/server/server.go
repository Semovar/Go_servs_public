package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"parser/internal/config"
	"parser/internal/events"
	"parser/internal/handlers"
	"parser/internal/middleware"
	"parser/internal/repository"
	"parser/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
}

func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Инициализируем сервисы
	storageService := services.NewMinIOStorageService(
		cfg.MinIO.Endpoint,
		cfg.MinIO.AccessKey,
		cfg.MinIO.SecretKey,
		cfg.MinIO.Bucket,
		cfg.MinIO.Secure,
		logger,
	)

	kafkaService := services.NewKafkaService(
		cfg.Kafka.Brokers,
		cfg.Kafka.TopicPrefix,
		logger,
	)

	// Инициализируем Redis для хранения jobs
	jobStorage, err := services.NewRedisJobStorage(
		cfg.Redis.Address,
		cfg.Redis.Password,
		cfg.Redis.DB,
		24*time.Hour, // TTL 24 часа
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Redis job storage: %w", err)
	}

	// Инициализируем PDF extractor
	pdfExtractor := services.NewPDFExtractor(logger)

	// Инициализируем PostgreSQL для Outbox Pattern
	// URL-кодируем пароль для безопасной передачи специальных символов
	encodedPassword := url.QueryEscape(cfg.Database.Password)
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		encodedPassword,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)
	
	dbPool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create database connection pool: %w", err)
	}
	
	if err := dbPool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	
	logger.Info("connected to PostgreSQL for outbox",
		zap.String("host", cfg.Database.Host),
		zap.Int("port", cfg.Database.Port),
	)
	
	// Инициализируем Outbox Repository
	outboxRepo := repository.NewOutboxRepository(dbPool)
	
	// Инициализируем Kafka Producer для Outbox Worker
	kafkaProducer := events.NewProducer(
		cfg.Kafka.Brokers,
		cfg.Kafka.TopicPrefix,
		logger,
	)
	
	// Инициализируем Outbox Worker
	outboxWorker := events.NewOutboxWorker(
		outboxRepo,
		kafkaProducer,
		logger,
	)
	go outboxWorker.Start(context.Background())
	logger.Info("started outbox worker")

	parseService := services.NewParseService(
		storageService,
		kafkaService,
		jobStorage,
		pdfExtractor,
		outboxRepo, // Передаем outboxRepo для Outbox Pattern
		logger,
	)

	// Инициализируем handlers
	h := handlers.NewHandlers(parseService, logger)

	// Инициализируем health handler
	healthHandler := handlers.NewHealthHandler(dbPool, kafkaProducer.GetWriter(), logger)

	// Настраиваем роутер
	router := gin.Default()

	// Add Prometheus metrics middleware
	router.Use(middleware.MetricsMiddleware())

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Health endpoints
	healthHandler.RegisterRoutes(router)

	// Legacy health check
	router.GET("/healthz", h.Health)
	router.HEAD("/healthz", h.Health)

	// API routes
	api := router.Group("/api/v1")
	{
		parser := api.Group("/parser")
		{
			parser.POST("/upload", h.UploadFile)
			parser.GET("/result/:job_id", h.GetResult)
			parser.POST("/commit/:job_id", h.Commit)
		}
	}

	httpServer := &http.Server{
		Addr:    cfg.Server.Address,
		Handler: router,
	}

	return &Server{
		httpServer: httpServer,
		logger:     logger,
	}, nil
}

func (s *Server) Start() error {
	s.logger.Info("starting parser service",
		zap.String("address", s.httpServer.Addr),
	)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down parser service")
	return s.httpServer.Shutdown(ctx)
}

