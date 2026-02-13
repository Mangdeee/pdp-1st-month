package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"task-manager/internal/logger"
	"task-manager/internal/mocks"
	"task-manager/internal/models"
	"task-manager/internal/testutils"
	"task-manager/internal/types"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockDB is a mock database for testing
type mockDB struct{}

func (m *mockDB) Ping() error {
	return nil
}

func setupTestRouter(handlers *Handlers) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add routes
	router.POST("/api/v1/tasks", handlers.CreateTask)
	router.GET("/api/v1/tasks/:id", handlers.GetTask)
	router.GET("/api/v1/tasks", handlers.GetTasks)
	router.PUT("/api/v1/tasks/:id", handlers.UpdateTask)
	router.DELETE("/api/v1/tasks/:id", handlers.DeleteTask)
	router.GET("/api/v1/tasks/stats", handlers.GetTaskStats)
	router.GET("/health", handlers.HealthCheck)

	return router
}

func TestHandlers_CreateTask(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful creation",
			requestBody: models.CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
			},
			setupMock: func(mockService *mocks.MockTaskService) {
				task := &models.Task{
					ID:          1,
					Title:       "Test Task",
					Description: "Test Description",
					Status:      models.TaskStatusPending,
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}
				mockService.On("CreateTask", mock.Anything, mock.AnythingOfType("*models.CreateTaskRequest")).Return(task, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:        "invalid JSON",
			requestBody: "invalid json",
			setupMock: func(mockService *mocks.MockTaskService) {
				// No expectations as validation should fail
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "validation_error",
		},
		{
			name: "service error",
			requestBody: models.CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
			},
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("CreateTask", mock.Anything, mock.AnythingOfType("*models.CreateTaskRequest")).Return(nil, errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "creation_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Prepare request body
			var body []byte
			if tt.requestBody != nil {
				body, _ = json.Marshal(tt.requestBody)
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_GetTask(t *testing.T) {
	tests := []struct {
		name           string
		taskID         string
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name:   "successful retrieval",
			taskID: "1",
			setupMock: func(mockService *mocks.MockTaskService) {
				task := &models.Task{
					ID:          1,
					Title:       "Test Task",
					Description: "Test Description",
					Status:      models.TaskStatusPending,
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}
				mockService.On("GetTask", mock.Anything, 1).Return(task, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid task ID",
			taskID:         "invalid",
			setupMock:      func(mockService *mocks.MockTaskService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid_id",
		},
		{
			name:   "task not found",
			taskID: "999",
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("GetTask", mock.Anything, 999).Return(nil, errors.New("task not found"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "task_not_found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/tasks/"+tt.taskID, nil)
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_GetTasks(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name:        "successful retrieval with default pagination",
			queryParams: "",
			setupMock: func(mockService *mocks.MockTaskService) {
				tasks := []*models.Task{
					{ID: 1, Title: "Task 1", Status: models.TaskStatusPending},
					{ID: 2, Title: "Task 2", Status: models.TaskStatusCompleted},
				}
				mockService.On("GetTasks", mock.Anything, 10, 0).Return(tasks, 2, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "successful retrieval with custom pagination",
			queryParams: "?page=2&page_size=5",
			setupMock: func(mockService *mocks.MockTaskService) {
				tasks := []*models.Task{
					{ID: 6, Title: "Task 6", Status: models.TaskStatusPending},
				}
				mockService.On("GetTasks", mock.Anything, 5, 5).Return(tasks, 10, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "service error",
			queryParams: "",
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("GetTasks", mock.Anything, 10, 0).Return(nil, 0, errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "fetch_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/tasks"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			} else {
				var response PaginatedResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.NotNil(t, response.Data)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_UpdateTask(t *testing.T) {
	tests := []struct {
		name           string
		taskID         string
		requestBody    interface{}
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name:   "successful update",
			taskID: "1",
			requestBody: models.UpdateTaskRequest{
				Title:  testutils.StringPtr("Updated Task"),
				Status: testutils.StatusPtr(models.TaskStatusCompleted),
			},
			setupMock: func(mockService *mocks.MockTaskService) {
				task := &models.Task{
					ID:          1,
					Title:       "Updated Task",
					Description: "Test Description",
					Status:      models.TaskStatusCompleted,
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}
				mockService.On("UpdateTask", mock.Anything, 1, mock.AnythingOfType("*models.UpdateTaskRequest")).Return(task, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid task ID",
			taskID:         "invalid",
			requestBody:    models.UpdateTaskRequest{Title: testutils.StringPtr("Updated Task")},
			setupMock:      func(mockService *mocks.MockTaskService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid_id",
		},
		{
			name:        "invalid JSON",
			taskID:      "1",
			requestBody: "invalid json",
			setupMock: func(mockService *mocks.MockTaskService) {
				// No expectations as validation should fail
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "validation_error",
		},
		{
			name:        "task not found",
			taskID:      "999",
			requestBody: models.UpdateTaskRequest{Title: testutils.StringPtr("Updated Task")},
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("UpdateTask", mock.Anything, 999, mock.AnythingOfType("*models.UpdateTaskRequest")).Return(nil, errors.New("task with id 999 not found"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "task_not_found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Prepare request body
			var body []byte
			if tt.requestBody != nil {
				body, _ = json.Marshal(tt.requestBody)
			}

			// Create request
			req := httptest.NewRequest("PUT", "/api/v1/tasks/"+tt.taskID, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_DeleteTask(t *testing.T) {
	tests := []struct {
		name           string
		taskID         string
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name:   "successful deletion",
			taskID: "1",
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("DeleteTask", mock.Anything, 1).Return(nil)
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "invalid task ID",
			taskID:         "invalid",
			setupMock:      func(mockService *mocks.MockTaskService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid_id",
		},
		{
			name:   "task not found",
			taskID: "999",
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("DeleteTask", mock.Anything, 999).Return(errors.New("task with id 999 not found"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "task_not_found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Create request
			req := httptest.NewRequest("DELETE", "/api/v1/tasks/"+tt.taskID, nil)
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_GetTaskStats(t *testing.T) {
	tests := []struct {
		name           string
		setupMock      func(*mocks.MockTaskService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful stats retrieval",
			setupMock: func(mockService *mocks.MockTaskService) {
				stats := &types.TaskStats{
					Total: 5,
					ByStatus: map[string]int{
						"pending":     2,
						"in_progress": 1,
						"completed":   2,
					},
					ProcessedAt: time.Now(),
				}
				mockService.On("GetTaskStats", mock.Anything).Return(stats, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			setupMock: func(mockService *mocks.MockTaskService) {
				mockService.On("GetTaskStats", mock.Anything).Return(nil, errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "stats_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := &mocks.MockTaskService{}
			tt.setupMock(mockService)
			logger := logger.NewForTesting()
			handlers := NewHandlers(mockService, logger, &mockDB{})
			router := setupTestRouter(handlers)

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/tasks/stats", nil)
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Error)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestHandlers_HealthCheck(t *testing.T) {
	// Setup
	mockService := &mocks.MockTaskService{}
	logger := logger.NewForTesting()
	handlers := NewHandlers(mockService, logger, &mockDB{})
	router := setupTestRouter(handlers)

	// Create request
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	// Execute
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
}

// Helper functions are now in testutils package
