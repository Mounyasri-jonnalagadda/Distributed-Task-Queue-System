package worker

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/models"
	"github.com/example/task-queue/internal/repository"
)

// Pool represents a worker pool
type Pool struct {
	repo            *repository.RedisRepository
	logger          *logger.Logger
	workerCount     int
	maxRetries      int
	retryBackoff    time.Duration
	taskTimeout     time.Duration
	pollInterval    time.Duration
	workers         []*Worker
	ctx             context.Context
	cancel          context.CancelFunc
	jobQueue        chan *models.Task
}

// New creates a new worker pool
func New(repo *repository.RedisRepository, log *logger.Logger,
	workerCount, maxRetries int, retryBackoff, taskTimeout, pollInterval time.Duration) *Pool {

	ctx, cancel := context.WithCancel(context.Background())

	return &Pool{
		repo:         repo,
		logger:       log,
		workerCount:  workerCount,
		maxRetries:   maxRetries,
		retryBackoff: retryBackoff,
		taskTimeout:  taskTimeout,
		pollInterval: pollInterval,
		workers:      make([]*Worker, 0, workerCount),
		ctx:          ctx,
		cancel:       cancel,
		jobQueue:     make(chan *models.Task, workerCount*2),
	}
}

// Start starts the worker pool
func (p *Pool) Start() error {
	p.logger.Info("Starting worker pool", "worker_count", p.workerCount)

	// Start individual workers
	for i := 0; i < p.workerCount; i++ {
		worker := &Worker{
			id:          i,
			repo:        p.repo,
			logger:      p.logger,
			maxRetries:  p.maxRetries,
			retryBackoff: p.retryBackoff,
			taskTimeout: p.taskTimeout,
			jobQueue:    p.jobQueue,
			ctx:         p.ctx,
		}
		p.workers = append(p.workers, worker)
		go worker.Start()
	}

	// Start task dispatcher
	go p.dispatcher()

	p.logger.Info("Worker pool started")
	return nil
}

// Stop gracefully shuts down the worker pool
func (p *Pool) Stop() error {
	p.logger.Info("Stopping worker pool")
	p.cancel()

	// Wait for all workers to finish
	for _, worker := range p.workers {
		worker.Stop()
	}

	close(p.jobQueue)
	p.logger.Info("Worker pool stopped")
	return nil
}

// dispatcher pulls tasks from Redis and distributes to workers
func (p *Pool) dispatcher() {
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			// Try to fetch a task from Redis
			task, err := p.repo.DequeueTask(p.ctx)
			if err != nil {
				p.logger.Error("Error dequeuing task", "error", err)
				continue
			}

			if task == nil {
				// No task available
				continue
			}

			// Send to worker pool (non-blocking)
			select {
			case p.jobQueue <- task:
				p.logger.Debug("Task sent to worker pool", "task_id", task.ID)
			case <-p.ctx.Done():
				return
			}
		}
	}
}

// Worker processes tasks
type Worker struct {
	id           int
	repo         *repository.RedisRepository
	logger       *logger.Logger
	maxRetries   int
	retryBackoff time.Duration
	taskTimeout  time.Duration
	jobQueue     chan *models.Task
	ctx          context.Context
}

// Start starts the worker
func (w *Worker) Start() {
	w.logger.Debug("Worker started", "worker_id", w.id)

	for {
		select {
		case task := <-w.jobQueue:
			if task == nil {
				return
			}
			w.processTask(task)
		case <-w.ctx.Done():
			w.logger.Debug("Worker shutting down", "worker_id", w.id)
			return
		}
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	w.logger.Debug("Worker stopped", "worker_id", w.id)
}

// processTask processes a single task
func (w *Worker) processTask(task *models.Task) {
	w.logger.Info("Processing task", "task_id", task.ID, "type", task.Type, "worker_id", w.id)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(w.ctx, w.taskTimeout)
	defer cancel()

	// Simulate task processing
	result, err := w.executeTask(ctx, task)

	if err != nil {
		w.logger.Error("Task execution failed", "task_id", task.ID, "error", err)
		w.handleTaskFailure(task, err.Error())
	} else {
		w.logger.Info("Task completed successfully", "task_id", task.ID, "result", result)
		w.handleTaskSuccess(task, result)
	}
}

// executeTask executes the actual task logic
func (w *Worker) executeTask(ctx context.Context, task *models.Task) (interface{}, error) {
	// This is a placeholder for actual task execution logic
	// In production, you'd dispatch to different handlers based on task type

	switch task.Type {
	case "echo":
		// Simple echo task
		return task.Payload, nil

	case "sleep":
		// Simulate long-running task
		duration, ok := task.Payload.(float64)
		if !ok {
			return nil, fmt.Errorf("invalid payload for sleep task")
		}
		select {
		case <-time.After(time.Duration(duration) * time.Second):
			return "completed", nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}

	case "fail":
		// Simulate task failure
		return nil, fmt.Errorf("intentional failure")

	default:
		return nil, fmt.Errorf("unknown task type: %s", task.Type)
	}
}

// handleTaskSuccess handles successful task completion
func (w *Worker) handleTaskSuccess(task *models.Task, result interface{}) {
	task.Result = result
	if err := w.repo.MarkTaskCompleted(w.ctx, task); err != nil {
		w.logger.Error("Failed to mark task as completed", "task_id", task.ID, "error", err)
	}
}

// handleTaskFailure handles task failure with retry logic
func (w *Worker) handleTaskFailure(task *models.Task, errMsg string) {
	if task.Retries < task.MaxRetry {
		// Calculate exponential backoff
		backoffDuration := w.calculateBackoff(task.Retries)
		w.logger.Info("Task will be retried", "task_id", task.ID, "retry_count", task.Retries+1,
			"backoff_ms", backoffDuration.Milliseconds())

		// In production, implement retry with delay using scheduled queue
		if err := w.repo.MarkTaskFailed(w.ctx, task, errMsg); err != nil {
			w.logger.Error("Failed to mark task as failed", "task_id", task.ID, "error", err)
		}
	} else {
		// Max retries reached, move to DLQ
		if err := w.repo.MarkTaskFailed(w.ctx, task, errMsg); err != nil {
			w.logger.Error("Failed to move task to DLQ", "task_id", task.ID, "error", err)
		}
	}
}

// calculateBackoff calculates exponential backoff duration
func (w *Worker) calculateBackoff(retryCount int) time.Duration {
	// Exponential backoff: base * (2 ^ retryCount)
	multiplier := math.Pow(2, float64(retryCount))
	return time.Duration(float64(w.retryBackoff.Milliseconds())*multiplier) * time.Millisecond
}
