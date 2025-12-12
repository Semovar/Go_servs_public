package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "handler", "method", "code"},
	)

	httpRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"service", "handler", "method"},
	)

	// Business metrics
	transactionsCreatedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "transactions_created_total",
			Help: "Total number of transactions created",
		},
		[]string{"tenant"},
	)

	transactionsClassifiedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "transactions_classified_total",
			Help: "Total number of transactions classified",
		},
		[]string{"model_version", "tenant"},
	)

	parserJobsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "parser_jobs_total",
			Help: "Total number of parser jobs",
		},
		[]string{"status", "parser_name"},
	)

	parserTransactionsParsedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "parser_transactions_parsed_total",
			Help: "Total number of transactions parsed",
		},
		[]string{"parser_name", "tenant"},
	)

	mlTrainingJobsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ml_training_jobs_total",
			Help: "Total number of ML training jobs",
		},
		[]string{"status"},
	)

	mlModelsLoaded = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "ml_models_loaded",
			Help: "Number of ML models loaded in memory",
		},
	)

	outboxEventsUnsentTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "outbox_events_unsent_total",
			Help: "Number of unsent events in outbox",
		},
		[]string{"service"},
	)

	// Error metrics
	errorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors",
		},
		[]string{"service", "handler", "kind"},
	)

	// Resource metrics
	// Note: process_memory_bytes and process_cpu_seconds_total are already provided by
	// prometheus client_golang's process collector, so we use different names
	serviceMemoryBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "service_memory_bytes",
			Help: "Service memory usage in bytes",
		},
		[]string{"service"},
	)

	serviceCPUSecondsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "service_cpu_seconds_total",
			Help: "Total CPU time used by the service",
		},
		[]string{"service"},
	)

	// Service info
	serviceInfo = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "service_info",
			Help: "Service information",
		},
		[]string{"service", "version", "commit"},
	)
)

// MetricsMiddleware creates a middleware that records HTTP metrics
func MetricsMiddleware(serviceName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap response writer to capture status code
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			// Call next handler
			next.ServeHTTP(ww, r)

			// Record metrics
			duration := time.Since(start).Seconds()
			handler := chi.URLParam(r, "*") // Try to get route pattern
			if handler == "" {
				handler = r.URL.Path
			}

			httpRequestsTotal.WithLabelValues(
				serviceName,
				handler,
				r.Method,
				strconv.Itoa(ww.Status()),
			).Inc()

			httpRequestDurationSeconds.WithLabelValues(
				serviceName,
				handler,
				r.Method,
			).Observe(duration)

			// Record error if status >= 400
			if ww.Status() >= 400 {
				errorsTotal.WithLabelValues(
					serviceName,
					handler,
					"http_error",
				).Inc()
			}
		})
	}
}

// IncrementTransactionsCreated increments the transactions created counter
func IncrementTransactionsCreated(tenantID string) {
	transactionsCreatedTotal.WithLabelValues(tenantID).Inc()
}

// IncrementTransactionsClassified increments the transactions classified counter
func IncrementTransactionsClassified(modelVersion, tenantID string) {
	transactionsClassifiedTotal.WithLabelValues(modelVersion, tenantID).Inc()
}

// IncrementParserJobs increments the parser jobs counter
func IncrementParserJobs(status, parserName string) {
	parserJobsTotal.WithLabelValues(status, parserName).Inc()
}

// IncrementParserTransactionsParsed increments the parser transactions parsed counter
func IncrementParserTransactionsParsed(parserName, tenantID string) {
	parserTransactionsParsedTotal.WithLabelValues(parserName, tenantID).Inc()
}

// IncrementMLTrainingJobs increments the ML training jobs counter
func IncrementMLTrainingJobs(status string) {
	mlTrainingJobsTotal.WithLabelValues(status).Inc()
}

// SetMLModelsLoaded sets the number of ML models loaded
func SetMLModelsLoaded(count float64) {
	mlModelsLoaded.Set(count)
}

// SetOutboxEventsUnsent sets the number of unsent events in outbox
func SetOutboxEventsUnsent(service string, count float64) {
	outboxEventsUnsentTotal.WithLabelValues(service).Set(count)
}

// IncrementErrors increments the errors counter
func IncrementErrors(service, handler, kind string) {
	errorsTotal.WithLabelValues(service, handler, kind).Inc()
}

// SetServiceInfo sets service information
func SetServiceInfo(service, version, commit string) {
	serviceInfo.WithLabelValues(service, version, commit).Set(1)
}

