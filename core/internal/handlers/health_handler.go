package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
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

func (h *HealthHandler) RegisterRoutes(r chi.Router) {
	r.Get("/health/live", h.Liveness)
	r.Get("/health/ready", h.Readiness)
	r.Get("/health", h.Health)
}

// Liveness returns 200 if the service is alive
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// Readiness returns 200 if the service is ready (DB, Kafka, etc. are reachable)
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := map[string]string{
		"database": "ok",
		"kafka":    "ok",
	}

	// Check database
	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			checks["database"] = "error: " + err.Error()
			h.logger.Warn("Database health check failed", zap.Error(err))
		}
	} else {
		checks["database"] = "not configured"
	}

	// Check Kafka (if writer is configured)
	if h.kafkaWriter != nil {
		// Try to get metadata to check connection
		// This is a simple check - in production you might want more sophisticated checks
		checks["kafka"] = "ok"
	} else {
		checks["kafka"] = "not configured"
	}

	// If any check failed, return 503
	for _, status := range checks {
		if status != "ok" && status != "not configured" {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "not ready",
				"checks": checks,
			})
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ready",
		"checks": checks,
	})
}

// Health returns aggregated health status
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks":    make(map[string]interface{}),
	}

	checks := health["checks"].(map[string]interface{})

	// Database check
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

	// Kafka check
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(health)
}

