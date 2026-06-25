.PHONY: help build run test clean docker-build docker-up docker-down docker-logs lint fmt

help:
	@echo "Task Queue System - Available Commands"
	@echo "======================================"
	@echo "make build          - Build the Go application"
	@echo "make run            - Run the application locally (requires Redis)"
	@echo "make test           - Run tests"
	@echo "make test-race      - Run tests with race detector"
	@echo "make clean          - Clean build artifacts"
	@echo "make fmt            - Format code"
	@echo "make lint           - Run linter"
	@echo "make docker-build   - Build Docker image"
	@echo "make docker-up      - Start Docker containers"
	@echo "make docker-down    - Stop Docker containers"
	@echo "make docker-logs    - View Docker logs"
	@echo "make docker-ps      - List running containers"
	@echo "make dev            - Setup development environment"

build:
	@echo "Building application..."
	go build -o task-queue ./cmd/main.go
	@echo "Build complete: task-queue"

run:
	@echo "Running application..."
	go run ./cmd/main.go

test:
	@echo "Running tests..."
	go test -v ./...

test-race:
	@echo "Running tests with race detector..."
	go test -race -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -cover -v ./...

clean:
	@echo "Cleaning up..."
	rm -f task-queue
	go clean

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Running linter..."
	golangci-lint run ./...

docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	sleep 5
	@echo "Services started! API available at http://localhost:8080"

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs:
	@echo "Displaying Docker logs..."
	docker-compose logs -f

docker-ps:
	@echo "Running containers:"
	docker-compose ps

dev: clean build
	@echo "Development environment ready!"
	@echo "Run 'make run' to start the server"

.DEFAULT_GOAL := help
