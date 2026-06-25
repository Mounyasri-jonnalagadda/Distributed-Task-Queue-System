# Quick Examples of API Usage

## 1. Health Check
```bash
curl http://localhost:8080/health
```

## 2. Create a Simple Echo Task
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "echo",
    "payload": {"message": "Hello, World!"}
  }'
```

## 3. Create a Long-Running Task
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sleep",
    "payload": 10
  }'
```

## 4. Get Task Status
Replace `TASK_ID` with actual task ID from create response:
```bash
curl http://localhost:8080/tasks/TASK_ID
```

## 5. Get Queue Metrics
```bash
curl http://localhost:8080/metrics
```

## 6. Create a Task That Will Fail (Tests Retry)
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "fail"
  }'
```

## 7. Monitor Queue in Real-time
```bash
while true; do
  clear
  echo "=== Task Queue Metrics ==="
  curl -s http://localhost:8080/metrics | jq .
  sleep 2
done
```

## 8. Load Test - Create 10 Tasks
```bash
for i in {1..10}; do
  curl -s -X POST http://localhost:8080/tasks \
    -H "Content-Type: application/json" \
    -d "{
      \"type\": \"echo\",
      \"payload\": {\"iteration\": $i}
    }" | jq '.id'
done
```

## 9. Create Task Using JQ to Pretty Print
```bash
curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "echo",
    "payload": {"data": "test"}
  }' | jq .
```

## 10. Check Task Status with Auto-Refresh
```bash
TASK_ID="your-task-id-here"
watch -n 1 "curl -s http://localhost:8080/tasks/$TASK_ID | jq '.status, .retries'"
```
