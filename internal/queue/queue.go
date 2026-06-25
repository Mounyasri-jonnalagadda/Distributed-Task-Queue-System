package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/models"
	"github.com/example/task-queue/internal/repository"
	"github.com/google/uuid"
)

// Manager handles queue operations
type Manager struct {
	repo   *repository.RedisRepository
	logger *logger.Logger
}

// New creates a new queue manager
func New(repo *repository.RedisRepository, log *logger.Logger) *Manager {
	return &Manager{
		repo:   repo,
		logger: log,
	}
}

// EnqueueTask adds a task to the queue
func (m *Manager) EnqueueTask(ctx context.Context, req *models.TaskRequest, maxRetries int) (*models.Task, error) {
	if req.Type == "" {
		return nil, fmt.Errorf("task type is required")
	}

	task := &models.Task{
		ID:        uuid.New().String(),
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    models.StatusPending,
		Retries:   0,
		MaxRetry:  maxRetries,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := m.repo.EnqueueTask(ctx, task); err != nil {
		return nil, err
	}

	m.logger.Info("Task enqueued", "task_id", task.ID, "type", task.Type)
	return task, nil
}

// GetTask retrieves task status
func (m *Manager) GetTask(ctx context.Context, taskID string) (*models.Task, error) {
	task, err := m.repo.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if task == nil {
		return nil, fmt.Errorf("task not found")
	}

	return task, nil
}

// GetMetrics retrieves queue metrics
func (m *Manager) GetMetrics(ctx context.Context) (*models.MetricsResponse, error) {
	return m.repo.GetMetrics(ctx)
}
