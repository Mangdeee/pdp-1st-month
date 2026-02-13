package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaskValidation(t *testing.T) {
	tests := []struct {
		name    string
		task    Task
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid task",
			task: Task{
				Title:       "Test Task",
				Description: "Test Description",
				Status:      TaskStatusPending,
			},
			wantErr: false,
		},
		{
			name: "empty title",
			task: Task{
				Title:       "",
				Description: "Test Description",
				Status:      TaskStatusPending,
			},
			wantErr: true,
			errMsg:  "title is required",
		},
		{
			name: "title too long",
			task: Task{
				Title:       string(make([]byte, 256)), // 256 characters
				Description: "Test Description",
				Status:      TaskStatusPending,
			},
			wantErr: true,
			errMsg:  "title cannot exceed 255 characters",
		},
		{
			name: "description too long",
			task: Task{
				Title:       "Test Task",
				Description: string(make([]byte, 1001)), // 1001 characters
				Status:      TaskStatusPending,
			},
			wantErr: true,
			errMsg:  "description cannot exceed 1000 characters",
		},
		{
			name: "invalid status",
			task: Task{
				Title:       "Test Task",
				Description: "Test Description",
				Status:      "invalid_status",
			},
			wantErr: true,
			errMsg:  "invalid status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.task.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTaskStatusIsValid(t *testing.T) {
	tests := []struct {
		name   string
		status TaskStatus
		want   bool
	}{
		{"pending status", TaskStatusPending, true},
		{"in_progress status", TaskStatusInProgress, true},
		{"completed status", TaskStatusCompleted, true},
		{"invalid status", "invalid", false},
		{"empty status", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.IsValid())
		})
	}
}

func TestTaskStatusString(t *testing.T) {
	tests := []struct {
		name   string
		status TaskStatus
		want   string
	}{
		{"pending", TaskStatusPending, "pending"},
		{"in_progress", TaskStatusInProgress, "in_progress"},
		{"completed", TaskStatusCompleted, "completed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.String())
		})
	}
}
