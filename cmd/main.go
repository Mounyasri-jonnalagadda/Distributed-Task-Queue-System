package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/example/task-queue/internal/api"
	"github.com/example/task-queue/internal/config"
	"github.com/example/task-queue/internal/logger"
	"github.com/example/task-queue/internal/queue"
	"github.com/example/task-queue/internal/repository"
	"github.com/example/task-queue/internal/worker"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.New(cfg.LogLevel)
	log.Info("Starting Task Queue System", "config", map[string]interface{}{
		"port":          cfg.Port,
		"workers":       cfg.WorkerCount,
		"max_retries":   cfg.MaxRetries,
		"task_timeout":  cfg.TaskTimeout,
	})

	// Initialize Redis repository
	repo := repository.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, log)

	// Check Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := repo.Health(ctx); err != nil {
		log.Error("Failed to connect to Redis", "error", err, "addr", cfg.RedisAddr)
		cancel()
		os.Exit(1)
	}
	cancel()
	log.Info("Connected to Redis", "addr", cfg.RedisAddr)

	// Initialize queue manager
	queueMgr := queue.New(repo, log)

	// Initialize worker pool
	workerPool := worker.New(repo, log, cfg.WorkerCount, cfg.MaxRetries,
		cfg.RetryBackoffBase, cfg.TaskTimeout, cfg.PollInterval)

	// Start worker pool
	if err := workerPool.Start(); err != nil {
		log.Error("Failed to start worker pool", "error", err)
		os.Exit(1)
	}

	// Initialize API handler and start HTTP server
	apiHandler := api.NewHandler(queueMgr, log, cfg.MaxRetries)
	router := apiHandler.Router()

	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("HTTP server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server error", "error", err)
		}
	}()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info("Shutdown signal received, gracefully shutting down...")

	// Create shutdown context with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Wait for operations to complete
	var wg sync.WaitGroup

	// Shutdown HTTP server
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("HTTP server shutdown error", "error", err)
		}
	}()

	// Stop worker pool
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := workerPool.Stop(); err != nil {
			log.Error("Worker pool shutdown error", "error", err)
		}
	}()

	// Close Redis connection
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := repo.Close(); err != nil {
			log.Error("Redis close error", "error", err)
		}
	}()

	wg.Wait()
	log.Info("Shutdown complete")
}
