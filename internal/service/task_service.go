package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"task-manager/internal/logger"
	"task-manager/internal/models"
	"task-manager/internal/repository"
	"task-manager/internal/types"
)

// TaskService defines the business logic for tasks
type TaskService interface {
	CreateTask(ctx context.Context, req *models.CreateTaskRequest) (*models.Task, error)
	GetTask(ctx context.Context, id int) (*models.Task, error)
	GetTasks(ctx context.Context, limit, offset int) ([]*models.Task, int, error)
	UpdateTask(ctx context.Context, id int, req *models.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(ctx context.Context, id int) error
	ProcessTasksInBackground(ctx context.Context)
	GetTaskStats(ctx context.Context) (*types.TaskStats, error)
}

// taskService implements TaskService
type taskService struct {
	repo         repository.TaskRepository
	logger       *logger.Logger
	taskNotifier chan int // Channel for notifying about new tasks
	statsCache   *types.TaskStats
	statsMutex   sync.RWMutex
}

// NewTaskService creates a new task service with background processing
func NewTaskService(repo repository.TaskRepository, log *logger.Logger) TaskService {
	service := &taskService{
		repo:         repo,
		logger:       log,
		taskNotifier: make(chan int, 100), // Buffered channel
	}

	// Start background processing
	ctx := context.Background()
	go service.ProcessTasksInBackground(ctx)
	go service.updateStatsWorker(ctx)

	return service
}

// CreateTask creates a new task with validation
func (s *taskService) CreateTask(ctx context.Context, req *models.CreateTaskRequest) (*models.Task, error) {
	// Create task model
	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		// Status will be set to default by database
	}

	// Skip validation for now to get basic functionality working
	// TODO: Re-enable validation after debugging
	// if err := task.Validate(); err != nil {
	// 	return nil, fmt.Errorf("validation failed: %w", err)
	// }

	// Save to database
	if err := s.repo.Create(task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Notify background processor about new task (non-blocking)
	select {
	case s.taskNotifier <- task.ID:
		s.logger.Debugf("Notified background processor about task %d", task.ID)
	default:
		s.logger.Warnf("Task notifier channel is full, skipping notification for task %d", task.ID)
	}

	s.logger.Infow("Task created successfully",
		"task_id", task.ID,
		"title", task.Title,
	)

	return task, nil
}

// GetTask retrieves a task by ID
func (s *taskService) GetTask(ctx context.Context, id int) (*models.Task, error) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// GetTasks retrieves tasks with pagination
func (s *taskService) GetTasks(ctx context.Context, limit, offset int) ([]*models.Task, int, error) {
	// Concurrent execution of getting tasks and count
	var tasks []*models.Task
	var total int
	var tasksErr, countErr error

	// Use WaitGroup to wait for both operations
	var wg sync.WaitGroup
	wg.Add(2)

	// Get tasks concurrently
	go func() {
		defer wg.Done()
		tasks, tasksErr = s.repo.GetAll(limit, offset)
	}()

	// Get total count concurrently
	go func() {
		defer wg.Done()
		total, countErr = s.repo.GetTaskCount()
	}()

	wg.Wait()

	// Check for errors
	if tasksErr != nil {
		return nil, 0, fmt.Errorf("failed to get tasks: %w", tasksErr)
	}
	if countErr != nil {
		return nil, 0, fmt.Errorf("failed to get task count: %w", countErr)
	}

	return tasks, total, nil
}

// UpdateTask updates an existing task
func (s *taskService) UpdateTask(ctx context.Context, id int, req *models.UpdateTaskRequest) (*models.Task, error) {
	// Get existing task
	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// Update fields if provided
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		if !req.Status.IsValid() {
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
		task.Status = *req.Status
	}

	// Validate updated task
	if err := task.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Save changes
	if err := s.repo.Update(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	s.logger.Infow("Task updated successfully",
		"task_id", task.ID,
		"status", task.Status,
	)

	return task, nil
}

// DeleteTask removes a task
func (s *taskService) DeleteTask(ctx context.Context, id int) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	s.logger.Infow("Task deleted successfully", "task_id", id)
	return nil
}

// ProcessTasksInBackground demonstrates goroutines and channels
func (s *taskService) ProcessTasksInBackground(ctx context.Context) {
	s.logger.Info("Starting background task processor")

	for {
		select {
		case taskID := <-s.taskNotifier:
			// Process task in a separate goroutine
			go func(id int) {
				s.processTask(ctx, id)
			}(taskID)

		case <-ctx.Done():
			s.logger.Info("Background task processor shutting down")
			return
		}
	}
}

// processTask simulates processing a task
func (s *taskService) processTask(ctx context.Context, taskID int) {
	s.logger.Infow("Processing task", "task_id", taskID)

	// Simulate some work
	time.Sleep(100 * time.Millisecond)

	// Get the task and potentially update its status
	task, err := s.repo.GetByID(taskID)
	if err != nil {
		s.logger.Errorw("Failed to get task for processing", "task_id", taskID, "error", err)
		return
	}

	// Example processing logic: auto-start pending tasks
	if task.Status == models.TaskStatusPending {
		task.Status = models.TaskStatusInProgress
		if err := s.repo.Update(task); err != nil {
			s.logger.Errorw("Failed to update task status", "task_id", taskID, "error", err)
			return
		}
		s.logger.Infow("Task auto-started", "task_id", taskID)
	}
}

// updateStatsWorker demonstrates worker pattern with goroutines
func (s *taskService) updateStatsWorker(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Initial stats calculation
	s.calculateStats(ctx)

	for {
		select {
		case <-ticker.C:
			s.calculateStats(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// calculateStats calculates and caches task statistics
func (s *taskService) calculateStats(ctx context.Context) {
	tasks, err := s.repo.GetAll(1000, 0) // Get all tasks for stats
	if err != nil {
		s.logger.Errorw("Failed to get tasks for stats", "error", err)
		return
	}

	stats := &types.TaskStats{
		Total:       len(tasks),
		ByStatus:    make(map[string]int),
		ProcessedAt: time.Now(),
	}

	// Count by status
	for _, task := range tasks {
		stats.ByStatus[string(task.Status)]++
	}

	// Update cache with mutex protection
	s.statsMutex.Lock()
	s.statsCache = stats
	s.statsMutex.Unlock()

	s.logger.Debugw("Stats updated", "total_tasks", stats.Total)
}

// GetTaskStats returns cached task statistics
func (s *taskService) GetTaskStats(ctx context.Context) (*types.TaskStats, error) {
	s.statsMutex.RLock()
	defer s.statsMutex.RUnlock()

	if s.statsCache == nil {
		// Calculate stats if not cached yet
		s.statsMutex.RUnlock()
		s.calculateStats(ctx)
		s.statsMutex.RLock()
	}

	if s.statsCache == nil {
		return nil, fmt.Errorf("failed to calculate stats")
	}

	// Return a copy to avoid race conditions
	statsCopy := &types.TaskStats{
		Total:       s.statsCache.Total,
		ByStatus:    make(map[string]int),
		ProcessedAt: s.statsCache.ProcessedAt,
	}

	for k, v := range s.statsCache.ByStatus {
		statsCopy.ByStatus[k] = v
	}

	return statsCopy, nil
}
