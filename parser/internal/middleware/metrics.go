package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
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

	errorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors",
		},
		[]string{"service", "handler", "kind"},
	)
)

func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		handler := path
		method := c.Request.Method

		c.Next()

		status := c.Writer.Status()
		statusStr := strconv.Itoa(status)

		httpRequestsTotal.WithLabelValues("parser", handler, method, statusStr).Inc()
		httpRequestDurationSeconds.WithLabelValues("parser", handler, method).Observe(time.Since(start).Seconds())

		if status >= 400 {
			errorsTotal.WithLabelValues("parser", handler, "http_error").Inc()
		}
	}
}

func IncrementParserJobs(status, parserName string) {
	parserJobsTotal.WithLabelValues(status, parserName).Inc()
}

func IncrementParserTransactionsParsed(parserName, tenantID string) {
	parserTransactionsParsedTotal.WithLabelValues(parserName, tenantID).Inc()
}

