package repository

import (
	"database/sql"
	"testing"
	"time"

	"task-manager/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestTaskRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name        string
		task        *models.Task
		setupMock   func()
		wantErr     bool
		errContains string
	}{
		{
			name: "successful creation",
			task: &models.Task{
				Title:       "Test Task",
				Description: "Test Description",
			},
			setupMock: func() {
				mock.ExpectQuery(`INSERT INTO tasks \(title, description, created_at, updated_at\)`).
					WithArgs("Test Task", "Test Description", sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).AddRow(1, "pending"))
			},
			wantErr: false,
		},
		{
			name: "database error",
			task: &models.Task{
				Title:       "Test Task",
				Description: "Test Description",
			},
			setupMock: func() {
				mock.ExpectQuery(`INSERT INTO tasks \(title, description, created_at, updated_at\)`).
					WithArgs("Test Task", "Test Description", sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to create task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			err := repo.Create(tt.task)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, 1, tt.task.ID)
				assert.Equal(t, models.TaskStatusPending, tt.task.Status)
				assert.False(t, tt.task.CreatedAt.IsZero())
				assert.False(t, tt.task.UpdatedAt.IsZero())
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTaskRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name         string
		id           int
		setupMock    func()
		wantErr      bool
		errContains  string
		expectedTask *models.Task
	}{
		{
			name: "successful retrieval",
			id:   1,
			setupMock: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "status", "created_at", "updated_at"}).
					AddRow(1, "Test Task", "Test Description", "pending", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			wantErr: false,
			expectedTask: &models.Task{
				ID:          1,
				Title:       "Test Task",
				Description: "Test Description",
				Status:      models.TaskStatusPending,
			},
		},
		{
			name: "task not found",
			id:   999,
			setupMock: func() {
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:     true,
			errContains: "task with id 999 not found",
		},
		{
			name: "database error",
			id:   1,
			setupMock: func() {
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to get task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			task, err := repo.GetByID(tt.id)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, task)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, tt.expectedTask.ID, task.ID)
				assert.Equal(t, tt.expectedTask.Title, task.Title)
				assert.Equal(t, tt.expectedTask.Description, task.Description)
				assert.Equal(t, tt.expectedTask.Status, task.Status)
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTaskRepository_GetAll(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name        string
		limit       int
		offset      int
		setupMock   func()
		wantErr     bool
		errContains string
		expectedLen int
	}{
		{
			name:   "successful retrieval with results",
			limit:  10,
			offset: 0,
			setupMock: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "status", "created_at", "updated_at"}).
					AddRow(1, "Task 1", "Description 1", "pending", time.Now(), time.Now()).
					AddRow(2, "Task 2", "Description 2", "completed", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(10, 0).
					WillReturnRows(rows)
			},
			wantErr:     false,
			expectedLen: 2,
		},
		{
			name:   "successful retrieval with no results",
			limit:  10,
			offset: 0,
			setupMock: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "status", "created_at", "updated_at"})
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(10, 0).
					WillReturnRows(rows)
			},
			wantErr:     false,
			expectedLen: 0,
		},
		{
			name:   "database error",
			limit:  10,
			offset: 0,
			setupMock: func() {
				mock.ExpectQuery(`SELECT id, title, description, status, created_at, updated_at`).
					WithArgs(10, 0).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to get tasks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			tasks, err := repo.GetAll(tt.limit, tt.offset)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, tasks)
			} else {
				assert.NoError(t, err)
				assert.Len(t, tasks, tt.expectedLen)
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTaskRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name        string
		task        *models.Task
		setupMock   func()
		wantErr     bool
		errContains string
	}{
		{
			name: "successful update",
			task: &models.Task{
				ID:          1,
				Title:       "Updated Task",
				Description: "Updated Description",
				Status:      models.TaskStatusCompleted,
			},
			setupMock: func() {
				mock.ExpectExec(`UPDATE tasks`).
					WithArgs("Updated Task", "Updated Description", "completed", sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			wantErr: false,
		},
		{
			name: "task not found",
			task: &models.Task{
				ID:          999,
				Title:       "Updated Task",
				Description: "Updated Description",
				Status:      models.TaskStatusCompleted,
			},
			setupMock: func() {
				mock.ExpectExec(`UPDATE tasks`).
					WithArgs("Updated Task", "Updated Description", "completed", sqlmock.AnyArg(), 999).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			wantErr:     true,
			errContains: "task with id 999 not found",
		},
		{
			name: "database error",
			task: &models.Task{
				ID:          1,
				Title:       "Updated Task",
				Description: "Updated Description",
				Status:      models.TaskStatusCompleted,
			},
			setupMock: func() {
				mock.ExpectExec(`UPDATE tasks`).
					WithArgs("Updated Task", "Updated Description", "completed", sqlmock.AnyArg(), 1).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to update task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			err := repo.Update(tt.task)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
				assert.False(t, tt.task.UpdatedAt.IsZero())
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTaskRepository_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name        string
		id          int
		setupMock   func()
		wantErr     bool
		errContains string
	}{
		{
			name: "successful deletion",
			id:   1,
			setupMock: func() {
				mock.ExpectExec(`DELETE FROM tasks WHERE id = \$1`).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			wantErr: false,
		},
		{
			name: "task not found",
			id:   999,
			setupMock: func() {
				mock.ExpectExec(`DELETE FROM tasks WHERE id = \$1`).
					WithArgs(999).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			wantErr:     true,
			errContains: "task with id 999 not found",
		},
		{
			name: "database error",
			id:   1,
			setupMock: func() {
				mock.ExpectExec(`DELETE FROM tasks WHERE id = \$1`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to delete task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			err := repo.Delete(tt.id)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestTaskRepository_GetTaskCount(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewTaskRepository(db)

	tests := []struct {
		name          string
		setupMock     func()
		wantErr       bool
		errContains   string
		expectedCount int
	}{
		{
			name: "successful count",
			setupMock: func() {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(5)
				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM tasks`).
					WillReturnRows(rows)
			},
			wantErr:       false,
			expectedCount: 5,
		},
		{
			name: "zero count",
			setupMock: func() {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM tasks`).
					WillReturnRows(rows)
			},
			wantErr:       false,
			expectedCount: 0,
		},
		{
			name: "database error",
			setupMock: func() {
				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM tasks`).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr:     true,
			errContains: "failed to count tasks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous expectations
			mock.ExpectationsWereMet()

			// Setup mock expectations
			tt.setupMock()

			// Execute
			count, err := repo.GetTaskCount()

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Equal(t, 0, count)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCount, count)
			}

			// Verify all expectations were met
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
