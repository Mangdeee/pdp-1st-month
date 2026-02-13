package api

import (
	"task-manager/internal/metrics"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, handlers *Handlers) {
	// Health check endpoints
	router.GET("/health", handlers.HealthCheck)       // Liveness probe
	router.GET("/ready", handlers.ReadinessCheck)     // Readiness probe

	// Prometheus metrics endpoint
	router.GET("/metrics", metrics.MetricsHandler())

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Task routes
		tasks := v1.Group("/tasks")
		{
			tasks.POST("", handlers.CreateTask)        // POST /api/v1/tasks
			tasks.GET("", handlers.GetTasks)           // GET /api/v1/tasks
			tasks.GET("/stats", handlers.GetTaskStats) // GET /api/v1/tasks/stats
			tasks.GET("/:id", handlers.GetTask)        // GET /api/v1/tasks/:id
			tasks.PUT("/:id", handlers.UpdateTask)     // PUT /api/v1/tasks/:id
			tasks.DELETE("/:id", handlers.DeleteTask)  // DELETE /api/v1/tasks/:id
		}
		
		// Test routes (for latency testing)
		test := v1.Group("/test")
		{
			test.GET("/slow", handlers.SlowEndpoint) // GET /api/v1/test/slow?delay=600
		}
	}
}
