package models

import (
	"encoding/json"
	"time"
)

// TaskStatus represents task status
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusProcessing TaskStatus = "processing"
	StatusCompleted  TaskStatus = "completed"
	StatusFailed     TaskStatus = "failed"
)

// Task represents a task in the queue
type Task struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Status    TaskStatus  `json:"status"`
	Retries   int         `json:"retries"`
	MaxRetry  int         `json:"max_retry"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Result    interface{} `json:"result,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// TaskRequest represents the API request for creating a task
type TaskRequest struct {
	Type    string      `json:"type" binding:"required"`
	Payload interface{} `json:"payload"`
}

// TaskResponse represents the API response for a task
type TaskResponse struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Status    TaskStatus  `json:"status"`
	Retries   int         `json:"retries"`
	MaxRetry  int         `json:"max_retry"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Result    interface{} `json:"result,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// MetricsResponse represents the API response for metrics
type MetricsResponse struct {
	Pending   int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Completed int64 `json:"completed"`
	Failed    int64 `json:"failed"`
	Total     int64 `json:"total"`
}

// ToJSON converts task to JSON bytes
func (t *Task) ToJSON() ([]byte, error) {
	return json.Marshal(t)
}

// FromJSON parses JSON bytes into task
func FromJSON(data []byte) (*Task, error) {
	var task Task
	if err := json.Unmarshal(data, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// ToResponse converts task to response format
func (t *Task) ToResponse() TaskResponse {
	return TaskResponse{
		ID:        t.ID,
		Type:      t.Type,
		Status:    t.Status,
		Retries:   t.Retries,
		MaxRetry:  t.MaxRetry,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
		Result:    t.Result,
		Error:     t.Error,
	}
}
