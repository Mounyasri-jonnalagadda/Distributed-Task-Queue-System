package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/models"
	"github.com/redis/go-redis/v9"
)

// RedisRepository handles all Redis operations
type RedisRepository struct {
	client *redis.Client
	logger *logger.Logger
}

// New creates a new Redis repository
func New(redisAddr, redisPassword string, redisDB int, log *logger.Logger) *RedisRepository {
	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})
	return &RedisRepository{
		client: client,
		logger: log,
	}
}

// Keys for Redis storage
const (
	queueKey        = "task:queue"
	processingKey   = "task:processing"
	deadLetterKey   = "task:deadletter"
	taskKeyPrefix   = "task:data:"
	statusKeyPrefix = "task:status:"
)

// Health checks Redis connection
func (r *RedisRepository) Health(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Close closes Redis connection
func (r *RedisRepository) Close() error {
	return r.client.Close()
}

// EnqueueTask adds a task to the queue
func (r *RedisRepository) EnqueueTask(ctx context.Context, task *models.Task) error {
	// Store task data
	taskJSON, err := task.ToJSON()
	if err != nil {
		return err
	}

	taskKey := fmt.Sprintf("%s%s", taskKeyPrefix, task.ID)
	if err := r.client.Set(ctx, taskKey, taskJSON, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to store task data: %w", err)
	}

	// Add to queue
	if err := r.client.LPush(ctx, queueKey, task.ID).Err(); err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	r.logger.Debug("Task enqueued", "task_id", task.ID)
	return nil
}

// DequeueTask removes and returns the next task from queue
func (r *RedisRepository) DequeueTask(ctx context.Context) (*models.Task, error) {
	taskID, err := r.client.RPop(ctx, queueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No task available
		}
		return nil, fmt.Errorf("failed to dequeue task: %w", err)
	}

	// Move to processing
	if err := r.client.LPush(ctx, processingKey, taskID).Err(); err != nil {
		r.logger.Error("Failed to move task to processing", "task_id", taskID, "error", err)
		return nil, err
	}

	// Retrieve task data
	taskKey := fmt.Sprintf("%s%s", taskKeyPrefix, taskID)
	taskJSON, err := r.client.Get(ctx, taskKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve task data: %w", err)
	}

	task, err := models.FromJSON([]byte(taskJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to parse task: %w", err)
	}

	task.Status = models.StatusProcessing
	task.UpdatedAt = time.Now()

	// Update task data
	taskJSON, _ = task.ToJSON()
	r.client.Set(ctx, taskKey, taskJSON, 24*time.Hour)

	return task, nil
}

// MarkTaskCompleted marks task as completed
func (r *RedisRepository) MarkTaskCompleted(ctx context.Context, task *models.Task) error {
	task.Status = models.StatusCompleted
	task.UpdatedAt = time.Now()

	taskJSON, err := task.ToJSON()
	if err != nil {
		return err
	}

	taskKey := fmt.Sprintf("%s%s", taskKeyPrefix, task.ID)
	if err := r.client.Set(ctx, taskKey, taskJSON, 24*time.Hour).Err(); err != nil {
		return err
	}

	// Remove from processing
	r.client.LRem(ctx, processingKey, 1, task.ID)

	r.logger.Debug("Task completed", "task_id", task.ID)
	return nil
}

// MarkTaskFailed marks task as failed and handles retry logic
func (r *RedisRepository) MarkTaskFailed(ctx context.Context, task *models.Task, errMsg string) error {
	task.Error = errMsg
	task.Retries++
	task.UpdatedAt = time.Now()

	taskJSON, err := task.ToJSON()
	if err != nil {
		return err
	}

	taskKey := fmt.Sprintf("%s%s", taskKeyPrefix, task.ID)

	// Check if max retries reached
	if task.Retries >= task.MaxRetry {
		task.Status = models.StatusFailed
		// Move to dead-letter queue
		if err := r.client.Set(ctx, taskKey, taskJSON, 24*time.Hour).Err(); err != nil {
			return err
		}
		if err := r.client.LPush(ctx, deadLetterKey, task.ID).Err(); err != nil {
			return err
		}
		r.logger.Warn("Task moved to DLQ after max retries", "task_id", task.ID, "retries", task.Retries)
	} else {
		// Requeue for retry
		task.Status = models.StatusPending
		if err := r.client.Set(ctx, taskKey, taskJSON, 24*time.Hour).Err(); err != nil {
			return err
		}
		if err := r.client.LPush(ctx, queueKey, task.ID).Err(); err != nil {
			return err
		}
		r.logger.Debug("Task requeued for retry", "task_id", task.ID, "retry_count", task.Retries)
	}

	// Remove from processing
	r.client.LRem(ctx, processingKey, 1, task.ID)

	return nil
}

// GetTask retrieves a task by ID
func (r *RedisRepository) GetTask(ctx context.Context, taskID string) (*models.Task, error) {
	taskKey := fmt.Sprintf("%s%s", taskKeyPrefix, taskID)
	taskJSON, err := r.client.Get(ctx, taskKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	task, err := models.FromJSON([]byte(taskJSON))
	if err != nil {
		return nil, err
	}

	return task, nil
}

// GetMetrics retrieves queue metrics
func (r *RedisRepository) GetMetrics(ctx context.Context) (*models.MetricsResponse, error) {
	pending, _ := r.client.LLen(ctx, queueKey).Result()
	processing, _ := r.client.LLen(ctx, processingKey).Result()

	// Count completed and failed tasks (for demo purposes)
	// In production, you might want to use a separate key or Redis Stream
	completed := int64(0)
	failed, _ := r.client.LLen(ctx, deadLetterKey).Result()

	return &models.MetricsResponse{
		Pending:    pending,
		Processing: processing,
		Completed:  completed,
		Failed:     failed,
		Total:      pending + processing + completed + failed,
	}, nil
}

// ClearQueues clears all queues (for testing)
func (r *RedisRepository) ClearQueues(ctx context.Context) error {
	r.client.Del(ctx, queueKey)
	r.client.Del(ctx, processingKey)
	r.client.Del(ctx, deadLetterKey)
	return nil
}
