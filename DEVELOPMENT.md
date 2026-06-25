# Developer Setup Guide

## Prerequisites

- **Go 1.21+**: Download from https://golang.org/
- **Redis**: Download from https://redis.io/ or use Docker
- **Docker & Docker Compose**: Download from https://docker.com/
- **Git**: For version control

## Local Development Setup

### 1. Install Go Dependencies

```bash
cd Distributed\ Task\ Queue\ System/
go mod download
```

### 2. Start Redis

**Option A: Using Docker**
```bash
docker run -d -p 6379:6379 redis:7-alpine
```

**Option B: Native Installation**
```bash
redis-server
```

### 3. Build the Application

```bash
make build
# or
go build -o task-queue ./cmd/main.go
```

### 4. Run the Application

```bash
make run
# or
go run ./cmd/main.go
```

You should see:
```
[2024-04-13 10:30:00.123] INFO Starting Task Queue System
[2024-04-13 10:30:01.456] INFO Connected to Redis
[2024-04-13 10:30:02.789] INFO HTTP server listening addr=[0.0.0.0:8080]
```

## Running Tests

### Run All Tests
```bash
make test
```

### Run with Race Detector
```bash
make test-race
```

### Run with Coverage Report
```bash
make test-coverage
```

## Docker Development

### Build Docker Image
```bash
make docker-build
```

### Start All Services
```bash
make docker-up
```

### Stop All Services
```bash
make docker-down
```

### View Logs
```bash
make docker-logs
```

## Development Workflow

### 1. Making Changes

- Edit files in `internal/` or `cmd/`
- Changes are hot-reloaded if using a development runner
- Test your changes: `make test`

### 2. Adding New Features

#### New Task Type
1. Edit `internal/worker/pool.go` - `executeTask()` method
2. Add new case for your task type
3. Write tests in `internal/worker/pool_test.go`
4. Update API_EXAMPLES.md with usage

#### New API Endpoint
1. Add handler in `internal/api/handler.go`
2. Register route in `Router()` method
3. Write tests in `internal/api/handler_test.go`
4. Update documentation

#### New Configuration
1. Add to `internal/config/config.go`
2. Add environment variable in `Load()`
3. Update `.env.example`
4. Update README.md

### 3. Code Formatting

```bash
make fmt
```

### 4. Running Linter

```bash
# Install golangci-lint first
brew install golangci-lint  # macOS
# or
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

make lint
```

## Debugging

### Enable Debug Logging
```bash
export LOG_LEVEL=debug
go run ./cmd/main.go
```

### Access Redis CLI
```bash
redis-cli

# Useful commands:
KEYS *                          # List all keys
LLEN task:queue                 # Check queue length
LRANGE task:queue 0 -1         # View all queued tasks
GET task:data:TASK_ID          # Get task data
DEL task:data:TASK_ID          # Delete task
```

### Monitor Task Processing
```bash
# Terminal 1: Watch metrics
watch -n 1 "curl -s http://localhost:8080/metrics | jq ."

# Terminal 2: Create load
for i in {1..100}; do
  curl -s -X POST http://localhost:8080/tasks \
    -H "Content-Type: application/json" \
    -d '{"type":"sleep", "payload":2}' &
done
```

### Profiling

#### CPU Profiling
```bash
go run -cpuprofile=cpu.prof ./cmd/main.go
go tool pprof cpu.prof
```

#### Memory Profiling
```bash
go run -memprofile=mem.prof ./cmd/main.go
go tool pprof mem.prof
```

## Common Development Tasks

### Add a New Worker Pool Size
Update `WORKER_COUNT` environment variable:
```bash
export WORKER_COUNT=8
go run ./cmd/main.go
```

### Increase Task Timeout
```bash
export TASK_TIMEOUT_SEC=600
go run ./cmd/main.go
```

### Change Poll Interval
```bash
export POLL_INTERVAL_MS=50
go run ./cmd/main.go
```

### Run with Different Log Level
```bash
export LOG_LEVEL=debug
go run ./cmd/main.go
```

## Project Structure Reference

```
internal/
├── api/           - HTTP handlers and routes
├── config/        - Configuration management
├── logger/        - Structured logging
├── models/        - Data structures
├── queue/         - Queue interface
├── repository/    - Redis operations
└── worker/        - Worker pool implementation

cmd/
└── main.go        - Application entry point
```

## Testing Strategy

### Unit Tests
```bash
go test ./internal/models
go test ./internal/queue
```

### Integration Tests
```bash
go test -v ./internal/api
go test -v ./internal/repository
```

### Full System Test
```bash
make docker-up
./test-api.sh
make docker-down
```

## Performance Optimization

### Profile Your Application
```bash
go run -cpuprofile=prof.out ./cmd/main.go
# Let it run for a few seconds
go tool pprof prof.out
```

### Benchmark Tests
Add to test files:
```go
func BenchmarkEnqueueTask(b *testing.B) {
    // Your benchmark code
}
```

Run: `go test -bench=. ./...`

## Troubleshooting Development

### Application Won't Start
1. Check Redis is running: `redis-cli ping`
2. Check port 8080 is available: `lsof -i :8080`
3. Check logs for errors: Enable LOG_LEVEL=debug

### Tests Failing
1. Ensure Redis is running
2. Check Redis is accessible: `redis-cli ping`
3. Clear Redis data: `redis-cli FLUSHALL`
4. Run with race detector: `go test -race ./...`

### Redis Connection Issues
```bash
# Test connection
redis-cli ping

# Check Redis status
redis-cli info

# Restart Redis (Docker)
docker restart <redis_container>
```

## Git Workflow

### Typical Development Cycle
```bash
# Create feature branch
git checkout -b feature/task-deduplication

# Make changes
git add .
git commit -m "feat: add task deduplication"

# Run tests
make test

# Push and create PR
git push origin feature/task-deduplication
```

## IDE Setup

### VS Code
1. Install Go extension
2. Create `.vscode/settings.json`:
```json
{
    "go.lintOnSave": "package",
    "[go]": {
        "editor.formatOnSave": true,
        "editor.defaultFormatter": "golang.go"
    }
}
```

### GoLand / IntelliJ IDEA
1. Open project folder
2. Go menu → Enable Go Modules
3. Run → Edit Configurations → Add Go configuration

## Contributing

Before submitting a PR:
1. Run tests: `make test`
2. Format code: `make fmt`
3. Run linter: `make lint`
4. Update documentation
5. Add/update tests for new features

---

Happy Developing! 🚀
