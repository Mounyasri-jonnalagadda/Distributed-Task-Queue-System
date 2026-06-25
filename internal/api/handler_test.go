package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/models"
	"github.com/example/task-queue/internal/queue"
	"github.com/example/task-queue/internal/repository"
	"github.com/redis/go-redis/v9"
)

// Helper to create test handler
func createTestHandler(t *testing.T) *Handler {
	// Create mock client
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	log := logger.New("debug")
	repo := &repository.RedisRepository{}
	queueMgr := queue.New(repo, log)

	return NewHandler(queueMgr, log, 3)
}

// Test CreateTask
func TestCreateTask(t *testing.T) {
	handler := createTestHandler(t)

	req := models.TaskRequest{
		Type: "echo",
		Payload: map[string]string{
			"message": "Hello, World!",
		},
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/tasks", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.handleTasks(w, httpReq)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

// Test GetTask
func TestGetTask(t *testing.T) {
	handler := createTestHandler(t)

	httpReq := httptest.NewRequest("GET", "/tasks/test-id", nil)
	w := httptest.NewRecorder()

	handler.handleTaskDetail(w, httpReq)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

// Test GetMetrics
func TestGetMetrics(t *testing.T) {
	handler := createTestHandler(t)

	httpReq := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	handler.handleMetrics(w, httpReq)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// Test Health
func TestHealth(t *testing.T) {
	handler := createTestHandler(t)

	httpReq := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler.handleHealth(w, httpReq)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}
