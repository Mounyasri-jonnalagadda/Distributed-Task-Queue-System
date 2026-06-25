package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/models"
	"github.com/example/task-queue/internal/queue"
)

// Handler handles API requests
type Handler struct {
	queueMgr *queue.Manager
	logger   *logger.Logger
	maxRetry int
}

// NewHandler creates a new API handler
func NewHandler(queueMgr *queue.Manager, log *logger.Logger, maxRetry int) *Handler {
	return &Handler{
		queueMgr: queueMgr,
		logger:   log,
		maxRetry: maxRetry,
	}
}

// Router sets up HTTP routes
func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/tasks", h.handleTasks)
	mux.HandleFunc("/tasks/", h.handleTaskDetail)
	mux.HandleFunc("/metrics", h.handleMetrics)
	mux.HandleFunc("/health", h.handleHealth)

	return loggingMiddleware(h.logger, mux)
}

// handleTasks handles POST /tasks
func (h *Handler) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createTask(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

// handleTaskDetail handles GET /tasks/{id}
func (h *Handler) handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	taskID := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if taskID == "" || taskID == "/" {
		writeError(w, http.StatusBadRequest, "Task ID is required")
		return
	}

	h.getTask(w, r, taskID)
}

// createTask handles task creation
func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req models.TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.queueMgr.EnqueueTask(r.Context(), &req, h.maxRetry)
	if err != nil {
		h.logger.Error("Failed to enqueue task", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task.ToResponse())
}

// getTask handles task status retrieval
func (h *Handler) getTask(w http.ResponseWriter, r *http.Request, taskID string) {
	task, err := h.queueMgr.GetTask(r.Context(), taskID)
	if err != nil {
		h.logger.Warn("Task not found", "task_id", taskID)
		writeError(w, http.StatusNotFound, "Task not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task.ToResponse())
}

// handleMetrics handles metric retrieval
func (h *Handler) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	metrics, err := h.queueMgr.GetMetrics(r.Context())
	if err != nil {
		h.logger.Error("Failed to get metrics", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(metrics)
}

// handleHealth handles health check
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// loggingMiddleware adds request logging
func loggingMiddleware(logger *logger.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("Incoming request", "method", r.Method, "path", r.RequestURI)
		next.ServeHTTP(w, r)
	})
}

// writeError writes error response
func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   true,
		"code":    statusCode,
		"message": message,
	})
}
