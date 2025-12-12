package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "handler", "method", "code"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"service", "handler", "method"},
	)

	errorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors",
		},
		[]string{"service", "handler", "kind"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(errorsTotal)
}

func Metrics() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}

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
		statusStr := statusCodeToString(status)

		httpRequestsTotal.WithLabelValues("gateway", handler, method, statusStr).Inc()
		httpRequestDuration.WithLabelValues("gateway", handler, method).Observe(time.Since(start).Seconds())

		if status >= 400 {
			errorsTotal.WithLabelValues("gateway", handler, "http_error").Inc()
		}
	}
}

func statusCodeToString(code int) string {
	return fmt.Sprintf("%d", code)
}

