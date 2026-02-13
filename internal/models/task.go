package models

import (
	"errors"
	"time"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
)

// Task represents a task in our system
type Task struct {
	ID          int        `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	Status      TaskStatus `json:"status" db:"status"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// CreateTaskRequest represents the request to create a new task
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=255"`
	Description string `json:"description" binding:"max=1000"`
}

// UpdateTaskRequest represents the request to update a task
type UpdateTaskRequest struct {
	Title       *string     `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string     `json:"description,omitempty" binding:"omitempty,max=1000"`
	Status      *TaskStatus `json:"status,omitempty"`
}

// Validate validates the task model
func (t *Task) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	if len(t.Title) > 255 {
		return errors.New("title cannot exceed 255 characters")
	}
	if len(t.Description) > 1000 {
		return errors.New("description cannot exceed 1000 characters")
	}
	// Only validate status if it's set (for new tasks, status can be empty)
	if t.Status != "" && !t.Status.IsValid() {
		return errors.New("invalid status")
	}
	return nil
}

// IsValid checks if the task status is valid
func (ts TaskStatus) IsValid() bool {
	switch ts {
	case TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted:
		return true
	}
	return false
}

// String returns the string representation of TaskStatus
func (ts TaskStatus) String() string {
	return string(ts)
}
