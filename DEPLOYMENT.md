# Production Deployment Guide

## Pre-Deployment Checklist

- [ ] All tests passing (`make test`)
- [ ] Code formatted (`make fmt`)
- [ ] Linter clean (`make lint`)
- [ ] Documentation updated
- [ ] Environment variables configured
- [ ] Redis backup/persistence enabled
- [ ] Monitoring/alerting setup
- [ ] Load testing completed

## Environment Configuration

### Production .env File

```env
# Server
APP_PORT=8080
APP_HOST=0.0.0.0

# Redis (use managed service in production)
REDIS_ADDR=redis-cluster.internal:6379
REDIS_PASSWORD=<strong-password>
REDIS_DB=0

# Worker Configuration (tune based on CPU/workload)
WORKER_COUNT=8
MAX_RETRIES=3
RETRY_BACKOFF_MS=2000
TASK_TIMEOUT_SEC=300
POLL_INTERVAL_MS=100

# Logging
LOG_LEVEL=warn
```

## Docker Deployment

### Building for Production

```bash
# Build multi-stage image with optimizations
docker build \
  --target application \
  -t task-queue:1.0.0 \
  -t task-queue:latest \
  .

# Tag for registry
docker tag task-queue:1.0.0 myregistry.azurecr.io/task-queue:1.0.0

# Push to registry
docker push myregistry.azurecr.io/task-queue:1.0.0
```

### Docker Compose for Production

```yaml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    container_name: task-queue-redis
    ports:
      - "6379:6379"
    environment:
      - REDIS_MAXMEMORY=512mb
      - REDIS_MAXMEMORY_POLICY=allkeys-lru
    volumes:
      - redis-data:/data
      - ./redis.conf:/usr/local/etc/redis/redis.conf
    command: redis-server /usr/local/etc/redis/redis.conf
    restart: unless-stopped
    networks:
      - task-queue-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  task-queue:
    image: myregistry.azurecr.io/task-queue:1.0.0
    container_name: task-queue-app
    ports:
      - "8080:8080"
    environment:
      APP_PORT: 8080
      REDIS_ADDR: redis:6379
      REDIS_PASSWORD: ${REDIS_PASSWORD}
      WORKER_COUNT: 8
      LOG_LEVEL: warn
    depends_on:
      redis:
        condition: service_healthy
    restart: unless-stopped
    networks:
      - task-queue-network
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 512M
        reservations:
          cpus: '1'
          memory: 256M

volumes:
  redis-data:
    driver: local

networks:
  task-queue-network:
    driver: bridge
```

## Kubernetes Deployment

### Create Namespace
```bash
kubectl create namespace task-queue
```

### Create ConfigMap
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: task-queue-config
  namespace: task-queue
data:
  APP_PORT: "8080"
  WORKER_COUNT: "8"
  MAX_RETRIES: "3"
  LOG_LEVEL: "warn"
```

### Create Redis Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  namespace: task-queue
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
        resources:
          limits:
            memory: "512Mi"
            cpu: "500m"
          requests:
            memory: "256Mi"
            cpu: "250m"
        volumeMounts:
        - name: redis-data
          mountPath: /data
      volumes:
      - name: redis-data
        emptyDir: {}
---
apiVersion: v1
kind: Service
metadata:
  name: redis
  namespace: task-queue
spec:
  selector:
    app: redis
  ports:
  - port: 6379
    targetPort: 6379
```

### Create Task Queue Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: task-queue
  namespace: task-queue
spec:
  replicas: 3
  selector:
    matchLabels:
      app: task-queue
  template:
    metadata:
      labels:
        app: task-queue
    spec:
      containers:
      - name: task-queue
        image: task-queue:1.0.0
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: task-queue-config
        env:
        - name: REDIS_ADDR
          value: "redis:6379"
        resources:
          limits:
            memory: "512Mi"
            cpu: "1000m"
          requests:
            memory: "256Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 30
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
---
apiVersion: v1
kind: Service
metadata:
  name: task-queue
  namespace: task-queue
spec:
  selector:
    app: task-queue
  type: LoadBalancer
  ports:
  - port: 80
    targetPort: 8080
```

### Deploy to Kubernetes
```bash
kubectl apply -f redis-deployment.yaml
kubectl apply -f task-queue-deployment.yaml

# Check status
kubectl get pods -n task-queue
kubectl get svc -n task-queue
```

## Monitoring & Alerting

### Prometheus Configuration

Create `prometheus.yml`:
```yaml
global:
  scrape_interval: 15s

scrape_configs:
- job_name: 'task-queue'
  static_configs:
  - targets: ['localhost:8080']
  metrics_path: '/metrics'
```

### Grafana Dashboard

Create dashboard with metrics:
- Pending tasks
- Processing tasks
- Completed tasks
- Failed tasks
- Queue depth
- Task execution time

## Backup & Recovery

### Redis Backup

```bash
# Manual backup
redis-cli BGSAVE

# Automated backup (cron job)
0 2 * * * redis-cli BGSAVE

# Restore
redis-cli --rdb /backup/dump.rdb
```

### Database Persistence

Enable Redis AOF (Append-Only File):
```bash
redis-cli CONFIG SET appendonly yes
redis-cli CONFIG REWRITE
```

## Scaling

### Horizontal Scaling

Increase replicas in Kubernetes:
```bash
kubectl scale deployment task-queue --replicas=5 -n task-queue
```

### Vertical Scaling

Update resource limits in deployment:
```yaml
resources:
  limits:
    memory: "1Gi"
    cpu: "2000m"
```

### Performance Tuning

For high throughput:
```env
WORKER_COUNT=16
POLL_INTERVAL_MS=50
RETRY_BACKOFF_MS=500
```

For reliability:
```env
WORKER_COUNT=4
POLL_INTERVAL_MS=200
RETRY_BACKOFF_MS=3000
```

## Monitoring Commands

### Check Application Health
```bash
curl https://api.example.com/health
```

### Monitor Queue Metrics
```bash
curl https://api.example.com/metrics | jq .
```

### View Logs
```bash
# Docker
docker-compose logs task-queue

# Kubernetes
kubectl logs -f deployment/task-queue -n task-queue
```

### Check Redis Status
```bash
redis-cli info stats
redis-cli LLEN task:queue
redis-cli LLEN task:deadletter
```

## Troubleshooting Production Issues

### High Memory Usage
1. Check queue depth: `redis-cli LLEN task:queue`
2. Review failed tasks in DLQ: `redis-cli LLEN task:deadletter`
3. Increase `POLL_INTERVAL_MS` to reduce polling frequency

### Slow Processing
1. Check worker utilization: `GET /metrics`
2. Increase `WORKER_COUNT`
3. Verify Redis connection latency
4. Profile CPU usage

### Tasks Stuck in Processing
1. Check worker logs for errors
2. Verify task execution timeout: `TASK_TIMEOUT_SEC`
3. Restart workers: `docker restart task-queue-app`

### Redis Connection Issues
1. Verify Redis is running: `redis-cli ping`
2. Check network connectivity
3. Review Redis logs: `docker logs redis`
4. Check authentication credentials

## Security Checklist

- [ ] Redis authentication enabled
- [ ] Redis runs on private network
- [ ] API behind firewall/load balancer
- [ ] TLS/HTTPS enabled
- [ ] Rate limiting configured
- [ ] Input validation on all endpoints
- [ ] Logs encrypted and retained
- [ ] Regular security updates
- [ ] Container scanning enabled
- [ ] Network policies implemented

## Cost Optimization

- Monitor Redis memory usage
- Use spot instances for non-critical deployments
- Implement task batching
- Clean up old completed tasks
- Use Redis compression for large payloads
- Right-size worker instances

## Disaster Recovery

### Backup Strategy
- Daily Redis backups to external storage
- Cross-region replication for critical deployments
- Document recovery procedures
- Regular DR drills

### Recovery Time Objectives (RTO)
- 15 minutes for infrastructure restoration
- 5 minutes for application restart
- 1 hour for data recovery

### Recovery Point Objectives (RPO)
- 1 hour maximum data loss acceptable
- Implement continuous replication if lower RPO needed

## Support & Maintenance

### Regular Maintenance
- Weekly: Check logs for errors
- Monthly: Review performance metrics
- Quarterly: Security audit
- Annually: Disaster recovery drill

### Support Contacts
- On-call: [phone/email]
- Escalation: [manager contact]

---

## Ready to Deploy?

Run this checklist:
```bash
# Test everything
make test
make docker-build
make docker-up
./test-api.sh

# Verify health
curl http://localhost:8080/health
curl http://localhost:8080/metrics

# Clean up
make docker-down
```

Deployment complete! 🚀
