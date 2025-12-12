package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type HealthHandler struct {
	db          *pgxpool.Pool
	kafkaWriter *kafka.Writer
	logger      *zap.Logger
}

func NewHealthHandler(db *pgxpool.Pool, kafkaWriter *kafka.Writer, logger *zap.Logger) *HealthHandler {
	return &HealthHandler{
		db:          db,
		kafkaWriter: kafkaWriter,
		logger:      logger,
	}
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health/live", h.Liveness)
	r.GET("/health/ready", h.Readiness)
	r.GET("/health", h.Health)
}

func (h *HealthHandler) Liveness(c *gin.Context) {
	c.Status(http.StatusOK)
}

func (h *HealthHandler) Readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	checks := map[string]string{
		"database": "ok",
		"kafka":    "ok",
	}

	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			checks["database"] = "error: " + err.Error()
			h.logger.Warn("Database health check failed", zap.Error(err))
		}
	} else {
		checks["database"] = "not configured"
	}

	if h.kafkaWriter != nil {
		checks["kafka"] = "ok"
	} else {
		checks["kafka"] = "not configured"
	}

	for _, status := range checks {
		if status != "ok" && status != "not configured" {
			c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
				"status": "not ready",
				"checks": checks,
			})
			return
		}
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"status": "ready",
		"checks": checks,
	})
}

func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks":    make(map[string]interface{}),
	}

	checks := health["checks"].(map[string]interface{})

	if h.db != nil {
		dbCheck := map[string]interface{}{
			"status": "ok",
		}
		if err := h.db.Ping(ctx); err != nil {
			dbCheck["status"] = "error"
			dbCheck["error"] = err.Error()
			health["status"] = "degraded"
		}
		checks["database"] = dbCheck
	} else {
		checks["database"] = map[string]interface{}{
			"status": "not configured",
		}
	}

	if h.kafkaWriter != nil {
		checks["kafka"] = map[string]interface{}{
			"status": "ok",
		}
	} else {
		checks["kafka"] = map[string]interface{}{
			"status": "not configured",
		}
	}

	statusCode := http.StatusOK
	if health["status"] == "degraded" {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, health)
}

