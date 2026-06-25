package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application configuration
type Config struct {
	// Server
	Port int
	Host string

	// Redis
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// Worker
	WorkerCount       int
	MaxRetries        int
	RetryBackoffBase  time.Duration
	TaskTimeout       time.Duration
	PollInterval      time.Duration

	// Logging
	LogLevel string
}

// Load loads configuration from environment variables
func Load() *Config {
	cfg := &Config{
		Port:              getEnvInt("APP_PORT", 8080),
		Host:              getEnv("APP_HOST", "0.0.0.0"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		WorkerCount:       getEnvInt("WORKER_COUNT", 4),
		MaxRetries:        getEnvInt("MAX_RETRIES", 3),
		RetryBackoffBase:  time.Duration(getEnvInt("RETRY_BACKOFF_MS", 1000)) * time.Millisecond,
		TaskTimeout:       time.Duration(getEnvInt("TASK_TIMEOUT_SEC", 300)) * time.Second,
		PollInterval:      time.Duration(getEnvInt("POLL_INTERVAL_MS", 100)) * time.Millisecond,
		LogLevel:          getEnv("LOG_LEVEL", "info"),
	}
	return cfg
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
