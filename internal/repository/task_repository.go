package repository

import (
	"database/sql"
	"fmt"
	"time"

	"task-manager/internal/models"
)

// TaskRepository defines the interface for task data operations
type TaskRepository interface {
	Create(task *models.Task) error
	GetByID(id int) (*models.Task, error)
	GetAll(limit, offset int) ([]*models.Task, error)
	Update(task *models.Task) error
	Delete(id int) error
	GetTaskCount() (int, error)
}

// taskRepository implements TaskRepository using PostgreSQL
type taskRepository struct {
	db *sql.DB
}

// NewTaskRepository creates a new instance of taskRepository
func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

// Create inserts a new task into the database
func (r *taskRepository) Create(task *models.Task) error {
	query := `
		INSERT INTO tasks (title, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status`

	now := time.Now()
	task.CreatedAt = now
	task.UpdatedAt = now

	err := r.db.QueryRow(
		query,
		task.Title,
		task.Description,
		task.CreatedAt,
		task.UpdatedAt,
	).Scan(&task.ID, &task.Status)

	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	return nil
}

// GetByID retrieves a task by its ID
func (r *taskRepository) GetByID(id int) (*models.Task, error) {
	query := `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = $1`

	task := &models.Task{}
	err := r.db.QueryRow(query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// GetAll retrieves all tasks with pagination
func (r *taskRepository) GetAll(limit, offset int) ([]*models.Task, error) {
	query := `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		task := &models.Task{}
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over tasks: %w", err)
	}

	return tasks, nil
}

// Update modifies an existing task
func (r *taskRepository) Update(task *models.Task) error {
	query := `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, updated_at = $4
		WHERE id = $5`

	task.UpdatedAt = time.Now()

	result, err := r.db.Exec(
		query,
		task.Title,
		task.Description,
		task.Status,
		task.UpdatedAt,
		task.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with id %d not found", task.ID)
	}

	return nil
}

// Delete removes a task from the database
func (r *taskRepository) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}

	return nil
}

// GetTaskCount returns the total number of tasks
func (r *taskRepository) GetTaskCount() (int, error) {
	query := `SELECT COUNT(*) FROM tasks`

	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	return count, nil
}
