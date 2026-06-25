# Distributed Task Queue System

A production-grade distributed task queue system built with Go, Redis, and Docker. Designed for high-performance, scalable asynchronous job processing.

## Features

- ✅ **Asynchronous Task Processing** - Queue tasks and process them asynchronously with worker pools
- ✅ **Horizontal Scalability** - Multiple worker instances can process tasks concurrently
- ✅ **Retry Mechanism** - Automatic retry with exponential backoff for failed tasks
- ✅ **Dead-Letter Queue** - Failed tasks moved to DLQ after max retries
- ✅ **Task Status Tracking** - Real-time status tracking (pending, processing, completed, failed)
- ✅ **RESTful API** - Clean API for task management
- ✅ **Graceful Shutdown** - Safe shutdown with context-based cancellation
- ✅ **Structured Logging** - Comprehensive logging for debugging and monitoring
- ✅ **Docker Support** - Docker and docker-compose setup for easy deployment
- ✅ **Worker Pool Pattern** - Efficient job scheduling with configurable workers

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Redis (included in docker-compose)

### Using Docker Compose (Recommended)

```bash
# Clone/extract the project
cd Distributed\ Task\ Queue\ System

# Start the system
docker-compose up -d

# Verify services are running
docker-compose ps

# View logs
docker-compose logs -f task-queue
```

### Local Development

```bash
# Install dependencies
go mod download

# Start Redis
redis-server

# Run the application (with environment variables)
export REDIS_ADDR=localhost:6379
export WORKER_COUNT=4
export LOG_LEVEL=info
go run ./cmd/main.go
```

## API Endpoints

### 1. Create Task
**POST** `/tasks`

Create a new task in the queue.

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "echo",
    "payload": {"message": "Hello, World!"}
  }'
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "echo",
  "status": "pending",
  "retries": 0,
  "max_retry": 3,
  "created_at": "2024-04-13T10:30:00Z",
  "updated_at": "2024-04-13T10:30:00Z"
}
```

### 2. Get Task Status
**GET** `/tasks/{id}`

Retrieve the status of a task.

```bash
curl http://localhost:8080/tasks/550e8400-e29b-41d4-a716-446655440000
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "echo",
  "status": "completed",
  "retries": 0,
  "max_retry": 3,
  "created_at": "2024-04-13T10:30:00Z",
  "updated_at": "2024-04-13T10:30:05Z",
  "result": {"message": "Hello, World!"}
}
```

### 3. Get Metrics
**GET** `/metrics`

Retrieve queue statistics.

```bash
curl http://localhost:8080/metrics
```

Response:
```json
{
  "pending": 5,
  "processing": 2,
  "completed": 142,
  "failed": 3,
  "total": 152
}
```

### 4. Health Check
**GET** `/health`

Check application health.

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy"
}
```

## Configuration

Environment variables can be set to customize the application:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | 8080 | API server port |
| `APP_HOST` | 0.0.0.0 | API server host |
| `REDIS_ADDR` | localhost:6379 | Redis address |
| `REDIS_PASSWORD` | "" | Redis password |
| `REDIS_DB` | 0 | Redis database number |
| `WORKER_COUNT` | 4 | Number of worker goroutines |
| `MAX_RETRIES` | 3 | Maximum retry attempts |
| `RETRY_BACKOFF_MS` | 1000 | Base retry backoff in milliseconds |
| `TASK_TIMEOUT_SEC` | 300 | Task execution timeout in seconds |
| `POLL_INTERVAL_MS` | 100 | Worker poll interval in milliseconds |
| `LOG_LEVEL` | info | Logging level (debug, info, warn, error) |

### Example .env file

Copy `.env.example` to `.env` and customize:

```bash
cp .env.example .env
```

## Task Types

The system includes built-in task types for demonstration:

### Echo Task
Echoes back the payload.

```json
{
  "type": "echo",
  "payload": {"message": "Hello!"}
}
```

### Sleep Task
Simulates a long-running task.

```json
{
  "type": "sleep",
  "payload": 5
}
```

### Fail Task
Demonstrates retry mechanism by failing initially.

```json
{
  "type": "fail"
}
```

### Custom Task Types

To add custom task types, modify the `executeTask` method in `internal/worker/pool.go`:

```go
case "custom_type":
    // Your implementation here
    return result, nil
```

## Project Structure

```
Distributed Task Queue System/
├── cmd/
│   └── main.go                 # Entry point
├── internal/
│   ├── api/
│   │   ├── handler.go          # HTTP request handlers
│   │   └── handler_test.go     # API tests
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── logger/
│   │   └── logger.go           # Structured logging
│   ├── models/
│   │   └── task.go             # Data models
│   ├── queue/
│   │   └── queue.go            # Queue operations
│   ├── repository/
│   │   └── redis.go            # Redis operations
│   └── worker/
│       └── pool.go             # Worker pool implementation
├── Dockerfile                   # Docker image definition
├── docker-compose.yml          # Multi-container setup
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── .env.example                # Environment template
└── README.md                   # This file
```

## Architecture

### Task Flow

```
┌─────────────┐
│   API       │  POST /tasks
│  Endpoint   │──────────────┐
└─────────────┘              │
                             ▼
                     ┌──────────────┐
                     │ Redis Queue  │
                     │ (Task List)  │
                     └──────────────┘
                             │
                    ┌────────┴────────┐
                    │                 │
                    ▼                 ▼
           ┌──────────────┐   ┌──────────────┐
           │  Worker 1    │   │  Worker N    │
           │ (Goroutine)  │   │ (Goroutine)  │
           └──────────────┘   └──────────────┘
                    │                 │
         Processing │                 │ Processing
                    │                 │
                    ├─────────┬───────┤
                              ▼
                   ┌────────────────────┐
                   │  Task Execution    │
                   └────────────────────┘
                              │
                   ┌──────────┴─────────┐
                   │                    │
                   ▼                    ▼
              Success              Failure
                   │                    │
                   ▼                    ▼
            Completed          Retry/DLQ
            (Redis)            (Redis)
```

### Worker Pool Pattern

```
Main
  │
  ├─ Dispatcher Goroutine
  │  └─ Polls Redis Queue
  │     └─ Distributes tasks to job queue
  │
  ├─ Worker 1
  │  └─ Processes tasks from job queue
  │
  ├─ Worker 2
  │  └─ Processes tasks from job queue
  │
  └─ Worker N
     └─ Processes tasks from job queue
```

## Concurrency Model

- **Goroutines**: Each worker runs in its own goroutine for true parallelism
- **Worker Pool**: Configurable pool of workers (default: 4)
- **Job Queue**: Buffered channel distributes tasks to workers
- **Context**: Used for graceful shutdown and task timeouts
- **Backoff**: Exponential backoff for retries

## Retry Logic

Failed tasks are automatically retried with exponential backoff:

- Formula: `backoff = base × (2 ^ retry_count)`
- Default base: 1000ms
- Default max retries: 3

Example progression:
- Retry 1: ~1s delay
- Retry 2: ~2s delay
- Retry 3: ~4s delay
- After 3 failures → Dead-Letter Queue

## Error Handling

- Task execution errors → Logged and retried
- Max retries exceeded → Moved to Dead-Letter Queue
- Worker crashes → Recovered by requeuing in-flight tasks
- Context timeouts → Task marked as failed
- Redis connection errors → Logged and retried

## Graceful Shutdown

The application handles graceful shutdown through:

1. Signal capture (SIGINT, SIGTERM)
2. 30-second shutdown window
3. HTTP server shutdown
4. Worker pool drain
5. Redis connection close

```bash
# Trigger graceful shutdown
ctrl+c
```

## Monitoring & Logging

### Structured Logs

All logs include timestamps and context:

```
[2024-04-13 10:30:00.123] INFO Starting Task Queue System config=[...]
[2024-04-13 10:30:01.456] INFO Connected to Redis addr=[localhost:6379]
[2024-04-13 10:30:02.789] INFO HTTP server listening addr=[0.0.0.0:8080]
```

### Metrics Endpoint

```bash
curl http://localhost:8080/metrics
```

Returns current queue state:
- Pending tasks
- Processing tasks
- Completed tasks
- Failed/Dead-Letter tasks
- Total tasks

## Performance Tuning

### Optimize for throughput:
```env
WORKER_COUNT=16
POLL_INTERVAL_MS=50
TASK_TIMEOUT_SEC=600
```

### Optimize for latency:
```env
WORKER_COUNT=4
POLL_INTERVAL_MS=10
TASK_TIMEOUT_SEC=30
```

### Optimize for reliability:
```env
WORKER_COUNT=8
MAX_RETRIES=5
RETRY_BACKOFF_MS=2000
```

## Testing

Run the included tests:

```bash
go test ./...
go test -v ./internal/api
go test -race ./...  # Race detector
```

## Docker Operations

### Start services
```bash
docker-compose up -d
```

### Stop services
```bash
docker-compose down
```

### View logs
```bash
docker-compose logs -f
docker-compose logs -f task-queue
```

### Scale workers (manual)
1. Update `WORKER_COUNT` in docker-compose.yml
2. Restart the service:
```bash
docker-compose restart task-queue
```

### Access Redis CLI
```bash
docker-compose exec redis redis-cli
```

## Production Checklist

- [ ] Set `LOG_LEVEL=warn` in production
- [ ] Configure appropriate `WORKER_COUNT` based on CPU cores
- [ ] Set realistic `TASK_TIMEOUT_SEC` based on typical job duration
- [ ] Configure Redis persistence and backup
- [ ] Set up external logging (ELK, Splunk, etc.)
- [ ] Implement rate limiting on API
- [ ] Add authentication and authorization
- [ ] Set up monitoring and alerting
- [ ] Configure resource limits in docker-compose
- [ ] Enable Redis authentication
- [ ] Use environment-specific .env files

## Troubleshooting

### Tasks staying in pending state
- Check if workers are running: `docker-compose logs task-queue`
- Verify Redis connection: `docker-compose exec redis redis-cli ping`
- Check worker count: Increase `WORKER_COUNT` if needed

### High Redis memory usage
- Check for stuck tasks: `GET /metrics`
- Clean up old completed tasks in implementation
- Reduce Redis storage with key expiration

### Worker crashes
- Check log level and review error logs
- Verify task implementation handles all error cases
- Increase `TASK_TIMEOUT_SEC` if tasks are timing out

### Slow processing
- Monitor worker utilization: `GET /metrics`
- Increase `WORKER_COUNT`
- Reduce `TASK_TIMEOUT_SEC` if too long
- Profile and optimize task execution

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT License - See LICENSE file for details

## Support

For issues, questions, or suggestions:
1. Check the README and existing documentation
2. Review the code comments
3. Open an issue with detailed description

## Future Enhancements

- [ ] Task scheduling and cron jobs
- [ ] Priority queues
- [ ] Task dependencies
- [ ] Prometheus metrics export
- [ ] WebSocket support for real-time updates
- [ ] Task bulk operations
- [ ] Dashboard UI
- [ ] Distributed tracing (OpenTelemetry)
- [ ] Multiple queue types (FIFO, Priority, Delayed)
- [ ] Database persistence layer

---

**Created with ❤️ in Go**
