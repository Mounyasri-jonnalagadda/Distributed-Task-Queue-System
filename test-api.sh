#!/bin/bash

# API Testing Script for Distributed Task Queue System
# This script demonstrates how to interact with the Task Queue API

BASE_URL="http://localhost:8080"
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Distributed Task Queue System - API Testing${NC}"
echo "================================================"
echo ""

# Colors for output
print_info() {
    echo -e "${YELLOW}>>> $1${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Test 1: Health Check
print_info "Test 1: Health Check"
curl -s -X GET "$BASE_URL/health" | jq .
echo ""

# Test 2: Create Echo Task
print_info "Test 2: Create Echo Task"
TASK_RESPONSE=$(curl -s -X POST "$BASE_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "echo",
    "payload": {"message": "Hello, Task Queue!"}
  }')
echo "$TASK_RESPONSE" | jq .
TASK_ID=$(echo "$TASK_RESPONSE" | jq -r '.id')
print_success "Task Created: $TASK_ID"
echo ""

# Test 3: Get Task Status (immediately after creation)
print_info "Test 3: Get Task Status (Task in Processing)"
sleep 1
curl -s -X GET "$BASE_URL/tasks/$TASK_ID" | jq .
echo ""

# Test 4: Create Multiple Tasks for Load Testing
print_info "Test 4: Create Multiple Tasks"
for i in {1..5}; do
    RESPONSE=$(curl -s -X POST "$BASE_URL/tasks" \
      -H "Content-Type: application/json" \
      -d "{
        \"type\": \"echo\",
        \"payload\": {\"message\": \"Task number $i\"}
      }")
    ID=$(echo "$RESPONSE" | jq -r '.id')
    print_success "Created task: $ID"
done
echo ""

# Test 5: Create Sleep Task (Long Running)
print_info "Test 5: Create Sleep Task (5 seconds)"
SLEEP_TASK=$(curl -s -X POST "$BASE_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sleep",
    "payload": 5
  }')
echo "$SLEEP_TASK" | jq .
SLEEP_TASK_ID=$(echo "$SLEEP_TASK" | jq -r '.id')
echo ""

# Test 6: Create Failing Task (tests retry mechanism)
print_info "Test 6: Create Failing Task (tests retry mechanism)"
FAIL_TASK=$(curl -s -X POST "$BASE_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{"type": "fail"}')
echo "$FAIL_TASK" | jq .
FAIL_TASK_ID=$(echo "$FAIL_TASK" | jq -r '.id')
echo ""

# Test 7: Check Metrics
print_info "Test 7: Queue Metrics"
sleep 2
curl -s -X GET "$BASE_URL/metrics" | jq .
echo ""

# Test 8: Check Task Status After Processing
print_info "Test 8: Check Echo Task Status After Processing"
sleep 3
curl -s -X GET "$BASE_URL/tasks/$TASK_ID" | jq .
echo ""

# Test 9: Check Sleep Task Status (may still be processing)
print_info "Test 9: Check Sleep Task Status"
curl -s -X GET "$BASE_URL/tasks/$SLEEP_TASK_ID" | jq .
echo ""

# Test 10: Check Failing Task Status (after retries)
print_info "Test 10: Check Failing Task Status (may be in DLQ)"
sleep 4
curl -s -X GET "$BASE_URL/tasks/$FAIL_TASK_ID" | jq .
echo ""

# Test 11: Final Metrics
print_info "Test 11: Final Queue Metrics"
curl -s -X GET "$BASE_URL/metrics" | jq .
echo ""

# Test 12: Error Handling - Invalid Request
print_info "Test 12: Error Handling - Missing Task Type"
curl -s -X POST "$BASE_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{"payload": "missing type"}' | jq .
echo ""

# Test 13: Error Handling - Non-existent Task
print_info "Test 13: Error Handling - Get Non-existent Task"
curl -s -X POST "$BASE_URL/tasks/invalid-id-12345" \
  -H "Content-Type: application/json" | jq .
echo ""

print_success "API Testing Complete!"
