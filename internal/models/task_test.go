package models

import (
	"testing"
	"time"
)

// TestTaskJSON tests JSON serialization
func TestTaskJSON(t *testing.T) {
	task := &Task{
		ID:        "test-123",
		Type:      "echo",
		Payload:   map[string]string{"msg": "hello"},
		Status:    StatusPending,
		Retries:   0,
		MaxRetry:  3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	json, err := task.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	parsed, err := FromJSON(json)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if parsed.ID != task.ID {
		t.Errorf("Expected ID %s, got %s", task.ID, parsed.ID)
	}

	if parsed.Type != task.Type {
		t.Errorf("Expected Type %s, got %s", task.Type, parsed.Type)
	}

	if parsed.Status != task.Status {
		t.Errorf("Expected Status %s, got %s", task.Status, parsed.Status)
	}
}

// TestTaskResponse tests response conversion
func TestTaskResponse(t *testing.T) {
	task := &Task{
		ID:        "test-123",
		Type:      "echo",
		Status:    StatusCompleted,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	response := task.ToResponse()

	if response.ID != task.ID {
		t.Errorf("Expected ID %s, got %s", task.ID, response.ID)
	}

	if response.Status != task.Status {
		t.Errorf("Expected Status %s, got %s", task.Status, response.Status)
	}
}
