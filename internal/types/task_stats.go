package types

import "time"

// TaskStats represents statistics about tasks
type TaskStats struct {
	Total       int            `json:"total"`
	ByStatus    map[string]int `json:"by_status"`
	ProcessedAt time.Time      `json:"processed_at"`
}
