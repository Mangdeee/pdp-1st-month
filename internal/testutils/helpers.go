package testutils

import "task-manager/internal/models"

// Helper functions for creating test data

// StringPtr returns a pointer to a string value
func StringPtr(s string) *string {
	return &s
}

// StatusPtr returns a pointer to a TaskStatus value
func StatusPtr(s models.TaskStatus) *models.TaskStatus {
	return &s
}

// CreateTestTask creates a test task with default values
func CreateTestTask(id int, title, description string, status models.TaskStatus) *models.Task {
	return &models.Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      status,
	}
}

// CreateTestTaskRequest creates a test CreateTaskRequest
func CreateTestTaskRequest(title, description string) *models.CreateTaskRequest {
	return &models.CreateTaskRequest{
		Title:       title,
		Description: description,
	}
}

// CreateTestUpdateTaskRequest creates a test UpdateTaskRequest
func CreateTestUpdateTaskRequest(title, description *string, status *models.TaskStatus) *models.UpdateTaskRequest {
	return &models.UpdateTaskRequest{
		Title:       title,
		Description: description,
		Status:      status,
	}
}
