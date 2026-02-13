package metrics

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTP request metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"method", "endpoint"},
	)

	// Error rate metrics by endpoint
	httpRequestErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_request_errors_total",
			Help: "Total number of HTTP request errors by endpoint",
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// Application metrics
	tasksCreated = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tasks_created_total",
			Help: "Total number of tasks created",
		},
	)

	tasksUpdated = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tasks_updated_total",
			Help: "Total number of tasks updated",
		},
	)

	tasksDeleted = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "tasks_deleted_total",
			Help: "Total number of tasks deleted",
		},
	)

	tasksTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "tasks_total",
			Help: "Current total number of tasks",
		},
	)

	// Health check metrics
	healthCheckTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "health_check_total",
			Help: "Total number of health check requests",
		},
		[]string{"status"},
	)

	healthCheckDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "health_check_duration_seconds",
			Help:    "Health check duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		},
	)
)

// MetricsMiddleware records HTTP request metrics
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		c.Next()

		duration := time.Since(start).Seconds()
		status := c.Writer.Status()
		method := c.Request.Method

		httpRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(duration)

		// Record errors (4xx and 5xx status codes)
		if status >= 400 {
			httpRequestErrors.WithLabelValues(method, path, http.StatusText(status)).Inc()
		}
	}
}

// MetricsHandler returns the Prometheus metrics endpoint handler
func MetricsHandler() gin.HandlerFunc {
	handler := promhttp.Handler()
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}

// RecordTaskCreated increments the tasks created counter
func RecordTaskCreated() {
	tasksCreated.Inc()
}

// RecordTaskUpdated increments the tasks updated counter
func RecordTaskUpdated() {
	tasksUpdated.Inc()
}

// RecordTaskDeleted increments the tasks deleted counter
func RecordTaskDeleted() {
	tasksDeleted.Inc()
}

// SetTasksTotal sets the current total number of tasks
func SetTasksTotal(count int) {
	tasksTotal.Set(float64(count))
}

// RecordHealthCheck records a health check request
func RecordHealthCheck(status string, duration time.Duration) {
	healthCheckTotal.WithLabelValues(status).Inc()
	healthCheckDuration.Observe(duration.Seconds())
}

