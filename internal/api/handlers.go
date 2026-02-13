package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"task-manager/internal/logger"
	"task-manager/internal/metrics"
	"task-manager/internal/models"
	"task-manager/internal/service"
	"task-manager/internal/tracing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// Handlers holds all HTTP handlers
type Handlers struct {
	taskService service.TaskService
	logger      *logger.Logger
	db          interface{ Ping() error }
}

// NewHandlers creates a new handlers instance
func NewHandlers(taskService service.TaskService, log *logger.Logger, db interface{ Ping() error }) *Handlers {
	return &Handlers{
		taskService: taskService,
		logger:      log,
		db:          db,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// CreateTask handles POST /tasks
func (h *Handlers) CreateTask(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "CreateTask")
	defer span.End()

	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid request body")
		span.SetAttributes(attribute.String("error.type", "validation_error"))

		h.logger.Warnw("Invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	span.SetAttributes(
		attribute.String("task.title", req.Title),
		attribute.String("task.description", req.Description),
	)

	task, err := h.taskService.CreateTask(ctx, &req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to create task")
		span.SetAttributes(attribute.String("error.type", "creation_failed"))

		h.logger.Errorw("Failed to create task", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "creation_failed",
			Message: err.Error(),
		})
		return
	}

	span.SetAttributes(
		attribute.Int("task.id", task.ID),
		attribute.String("task.status", string(task.Status)),
	)
	span.SetStatus(codes.Ok, "Task created successfully")

	// Record metrics
	metrics.RecordTaskCreated()

	c.JSON(http.StatusCreated, task)
}

// GetTask handles GET /tasks/:id
func (h *Handlers) GetTask(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "GetTask")
	defer span.End()

	idStr := c.Param("id")
	span.SetAttributes(attribute.String("task.id_param", idStr))

	id, err := strconv.Atoi(idStr)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid task ID")
		span.SetAttributes(attribute.String("error.type", "invalid_id"))

		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_id",
			Message: "Task ID must be a valid integer",
		})
		return
	}

	span.SetAttributes(attribute.Int("task.id", id))

	task, err := h.taskService.GetTask(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Task not found")
		span.SetAttributes(attribute.String("error.type", "task_not_found"))

		h.logger.Warnw("Task not found", "task_id", id, "error", err)
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "task_not_found",
			Message: err.Error(),
		})
		return
	}

	span.SetAttributes(
		attribute.String("task.title", task.Title),
		attribute.String("task.status", string(task.Status)),
	)
	span.SetStatus(codes.Ok, "Task retrieved successfully")

	c.JSON(http.StatusOK, task)
}

// GetTasks handles GET /tasks
func (h *Handlers) GetTasks(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "GetTasks")
	defer span.End()

	// Parse pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	span.SetAttributes(
		attribute.String("pagination.page_param", pageStr),
		attribute.String("pagination.page_size_param", pageSizeStr),
	)

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	span.SetAttributes(
		attribute.Int("pagination.page", page),
		attribute.Int("pagination.page_size", pageSize),
		attribute.Int("pagination.offset", offset),
	)

	tasks, total, err := h.taskService.GetTasks(ctx, pageSize, offset)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to get tasks")
		span.SetAttributes(attribute.String("error.type", "fetch_failed"))

		h.logger.Errorw("Failed to get tasks", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: err.Error(),
		})
		return
	}

	totalPages := (total + pageSize - 1) / pageSize

	span.SetAttributes(
		attribute.Int("result.total_tasks", total),
		attribute.Int("result.total_pages", totalPages),
		attribute.Int("result.returned_count", len(tasks)),
	)
	span.SetStatus(codes.Ok, "Tasks retrieved successfully")

	response := PaginatedResponse{
		Data:       tasks,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, response)
}

// UpdateTask handles PUT /tasks/:id
func (h *Handlers) UpdateTask(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "UpdateTask")
	defer span.End()

	idStr := c.Param("id")
	span.SetAttributes(attribute.String("task.id_param", idStr))

	id, err := strconv.Atoi(idStr)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid task ID")
		span.SetAttributes(attribute.String("error.type", "invalid_id"))

		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_id",
			Message: "Task ID must be a valid integer",
		})
		return
	}

	span.SetAttributes(attribute.Int("task.id", id))

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid request body")
		span.SetAttributes(attribute.String("error.type", "validation_error"))

		h.logger.Warnw("Invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	// Add update attributes if provided
	if req.Title != nil {
		span.SetAttributes(attribute.String("update.title", *req.Title))
	}
	if req.Description != nil {
		span.SetAttributes(attribute.String("update.description", *req.Description))
	}
	if req.Status != nil {
		span.SetAttributes(attribute.String("update.status", string(*req.Status)))
	}

	task, err := h.taskService.UpdateTask(ctx, id, &req)
	if err != nil {
		span.RecordError(err)

		h.logger.Errorw("Failed to update task", "task_id", id, "error", err)

		// Check if it's a not found error
		if err.Error() == "task with id "+idStr+" not found" {
			span.SetStatus(codes.Error, "Task not found")
			span.SetAttributes(attribute.String("error.type", "task_not_found"))

			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "task_not_found",
				Message: err.Error(),
			})
			return
		}

		span.SetStatus(codes.Error, "Failed to update task")
		span.SetAttributes(attribute.String("error.type", "update_failed"))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
		return
	}

	span.SetAttributes(
		attribute.String("result.title", task.Title),
		attribute.String("result.status", string(task.Status)),
	)
	span.SetStatus(codes.Ok, "Task updated successfully")

	// Record metrics
	metrics.RecordTaskUpdated()

	c.JSON(http.StatusOK, task)
}

// DeleteTask handles DELETE /tasks/:id
func (h *Handlers) DeleteTask(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "DeleteTask")
	defer span.End()

	idStr := c.Param("id")
	span.SetAttributes(attribute.String("task.id_param", idStr))

	id, err := strconv.Atoi(idStr)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid task ID")
		span.SetAttributes(attribute.String("error.type", "invalid_id"))

		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_id",
			Message: "Task ID must be a valid integer",
		})
		return
	}

	span.SetAttributes(attribute.Int("task.id", id))

	err = h.taskService.DeleteTask(ctx, id)
	if err != nil {
		span.RecordError(err)

		errMsg := err.Error()
		h.logger.Errorw("Failed to delete task", "task_id", id, "error", err, "error_message", errMsg)

		// Check if it's a not found error by checking if the error message contains "not found"
		if strings.Contains(errMsg, "not found") {
			h.logger.Infow("Detected not found error", "task_id", id)
			span.SetStatus(codes.Error, "Task not found")
			span.SetAttributes(attribute.String("error.type", "task_not_found"))

			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "task_not_found",
				Message: errMsg,
			})
			return
		}

		h.logger.Warnw("Non-not-found error", "task_id", id, "error_message", errMsg)
		span.SetStatus(codes.Error, "Failed to delete task")
		span.SetAttributes(attribute.String("error.type", "deletion_failed"))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "deletion_failed",
			Message: errMsg,
		})
		return
	}

	span.SetStatus(codes.Ok, "Task deleted successfully")

	// Record metrics
	metrics.RecordTaskDeleted()

	c.JSON(http.StatusNoContent, nil)
}

// GetTaskStats handles GET /tasks/stats
func (h *Handlers) GetTaskStats(c *gin.Context) {
	tracer := tracing.GetTracer("task-manager-handlers")
	ctx, span := tracer.Start(c.Request.Context(), "GetTaskStats")
	defer span.End()

	stats, err := h.taskService.GetTaskStats(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to get task stats")
		span.SetAttributes(attribute.String("error.type", "stats_failed"))

		h.logger.Errorw("Failed to get task stats", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: err.Error(),
		})
		return
	}

	span.SetAttributes(
		attribute.Int("stats.total", stats.Total),
	)

	// Add status-specific counts from the ByStatus map
	for status, count := range stats.ByStatus {
		span.SetAttributes(attribute.Int("stats.by_status."+status, count))
	}
	span.SetStatus(codes.Ok, "Task stats retrieved successfully")

	// Update metrics with current task count
	metrics.SetTasksTotal(stats.Total)

	c.JSON(http.StatusOK, stats)
}

// HealthCheck handles GET /health - liveness probe
func (h *Handlers) HealthCheck(c *gin.Context) {
	start := time.Now()
	
	// Basic liveness check - just verify the service is running
	status := "healthy"
	statusCode := http.StatusOK
	
	// Record metrics
	duration := time.Since(start)
	metrics.RecordHealthCheck(status, duration)
	
	c.JSON(statusCode, gin.H{
		"status":    status,
		"timestamp": time.Now().Unix(),
	})
}

// ReadinessCheck handles GET /ready - readiness probe
func (h *Handlers) ReadinessCheck(c *gin.Context) {
	start := time.Now()
	
	response := gin.H{
		"status":    "ready",
		"timestamp": time.Now().Unix(),
		"checks":    gin.H{},
	}
	
	statusCode := http.StatusOK
	allChecksPass := true
	
	// Check database connectivity
	if h.db != nil {
		if err := h.db.Ping(); err != nil {
			h.logger.Errorw("Database health check failed", "error", err)
			response["checks"].(gin.H)["database"] = gin.H{
				"status": "unhealthy",
				"error":  err.Error(),
			}
			allChecksPass = false
		} else {
			response["checks"].(gin.H)["database"] = gin.H{
				"status": "healthy",
			}
		}
	}
	
	if !allChecksPass {
		response["status"] = "not_ready"
		statusCode = http.StatusServiceUnavailable
	}
	
	// Record metrics
	duration := time.Since(start)
	metrics.RecordHealthCheck(response["status"].(string), duration)
	
	c.JSON(statusCode, response)
}

// SlowEndpoint handles GET /api/v1/test/slow - for latency testing
// Query parameter: ?delay=600 (milliseconds)
func (h *Handlers) SlowEndpoint(c *gin.Context) {
	delayStr := c.DefaultQuery("delay", "600")
	delayMs, err := strconv.Atoi(delayStr)
	if err != nil || delayMs < 0 || delayMs > 10000 {
		delayMs = 600 // Default 600ms
	}
	
	// Sleep for the specified delay to simulate slow processing
	time.Sleep(time.Duration(delayMs) * time.Millisecond)
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Slow endpoint response",
		"delay_ms": delayMs,
		"timestamp": time.Now().Unix(),
	})
}
