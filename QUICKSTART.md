# QUICKSTART.md

## 🚀 5-Minute Setup

### With Docker (Recommended)

```bash
# 1. Start the system
docker-compose up -d

# 2. Verify it's running
curl http://localhost:8080/health

# 3. Create a task
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"type":"echo","payload":{"msg":"Hello"}}'

# 4. Check metrics
curl http://localhost:8080/metrics

# 5. Stop when done
docker-compose down
```

### Local Development

```bash
# 1. Prerequisites: Go 1.21+, Redis
# 2. Start Redis: redis-server
# 3. Build & Run:

make build
make run

# 4. API is ready at http://localhost:8080
```

## 📋 API Quick Reference

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/tasks` | Create task |
| GET | `/tasks/{id}` | Get task status |
| GET | `/metrics` | Queue stats |
| GET | `/health` | Health check |

## 📊 Task Status Flow

```
Pending → Processing → Completed ✓
             ↓
          Failure → Retry (max retries)
             ↓
          Dead-Letter Queue (final)
```

## 🔧 Common Commands

```bash
# View logs
docker-compose logs -f

# Access Redis
docker-compose exec redis redis-cli

# Run tests
go test ./...

# Build image
docker build -t task-queue .

# Monitor metrics
watch -n 1 "curl -s http://localhost:8080/metrics | jq ."
```

## 📚 Documentation

- **README.md** - Complete documentation
- **DEVELOPMENT.md** - Developer guide
- **DEPLOYMENT.md** - Production deployment
- **API_EXAMPLES.md** - API usage examples

## ⚙️ Configuration

Environment variables (see .env.example):
```env
WORKER_COUNT=4              # Number of workers
MAX_RETRIES=3              # Retry attempts
TASK_TIMEOUT_SEC=300       # Task timeout
POLL_INTERVAL_MS=100       # Queue poll rate
LOG_LEVEL=info             # Logging level
```

## 🐛 Troubleshooting

**Redis Connection Failed**
```bash
# Check Redis is running
redis-cli ping

# If using Docker, verify it's connected
docker-compose exec redis redis-cli ping
```

**Port 8080 Already in Use**
```bash
# Change port
export APP_PORT=9090
go run ./cmd/main.go

# Or kill process using port
lsof -i :8080 | kill -9 <PID>
```

**Tasks Not Processing**
```bash
# Check worker logs
docker-compose logs task-queue | grep -i error

# Check queue depth
docker-compose exec redis redis-cli LLEN task:queue
```

## 💡 Examples

### Echo Task
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"type":"echo","payload":{"message":"Hello"}}'
```

### Long-Running Task (5 seconds sleep)
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"type":"sleep","payload":5}'
```

### Check Task Status
```bash
curl http://localhost:8080/tasks/YOUR_TASK_ID
```

### Get Full Metrics
```bash
curl http://localhost:8080/metrics | jq .
```

## 🎯 Next Steps

1. ✅ Run the quickstart above
2. 📖 Read README.md for full features
3. 🧪 Run tests: `make test`
4. 🔨 Customize task types in `internal/worker/pool.go`
5. 🚀 Deploy with docker-compose or Kubernetes

## 📞 Need Help?

- Check README.md FAQ section
- Read DEVELOPMENT.md for setup issues
- Review logs: `docker-compose logs`
- Check Redis: `redis-cli`

---

**Status**: Production-ready • **Version**: 1.0.0 • **License**: MIT
