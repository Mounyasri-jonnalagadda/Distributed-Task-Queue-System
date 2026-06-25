#!/bin/bash

# Example: How to use the Task Queue in a CI/CD environment
# This demonstrates creating tasks and waiting for their completion

set -e

TASK_QUEUE_URL="${TASK_QUEUE_URL:-http://localhost:8080}"
MAX_WAIT_TIME=600  # 10 minutes
POLL_INTERVAL=2    # 2 seconds

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}Task Queue CI/CD Integration Example${NC}"
echo "======================================"
echo ""

# Function to create a task
create_task() {
    local task_type="$1"
    local payload="$2"
    
    echo -e "${YELLOW}Creating task: $task_type${NC}"
    
    RESPONSE=$(curl -s -X POST "$TASK_QUEUE_URL/tasks" \
        -H "Content-Type: application/json" \
        -d "{\"type\": \"$task_type\", \"payload\": $payload}")
    
    TASK_ID=$(echo "$RESPONSE" | jq -r '.id')
    echo -e "${GREEN}Task created with ID: $TASK_ID${NC}"
    echo "$TASK_ID"
}

# Function to wait for task completion
wait_for_task() {
    local task_id="$1"
    local timeout="${2:-$MAX_WAIT_TIME}"
    
    echo -e "${YELLOW}Waiting for task $task_id to complete (timeout: ${timeout}s)...${NC}"
    
    local elapsed=0
    while [ $elapsed -lt $timeout ]; do
        RESPONSE=$(curl -s -X GET "$TASK_QUEUE_URL/tasks/$task_id")
        STATUS=$(echo "$RESPONSE" | jq -r '.status')
        
        case "$STATUS" in
            "pending")
                echo -n "."
                ;;
            "processing")
                echo -n "+"
                ;;
            "completed")
                echo ""
                echo -e "${GREEN}✓ Task completed successfully${NC}"
                echo "$RESPONSE" | jq .
                return 0
                ;;
            "failed")
                echo ""
                echo -e "${RED}✗ Task failed${NC}"
                echo "$RESPONSE" | jq .
                return 1
                ;;
        esac
        
        sleep $POLL_INTERVAL
        elapsed=$((elapsed + POLL_INTERVAL))
    done
    
    echo ""
    echo -e "${RED}✗ Task timed out${NC}"
    return 1
}

# Example 1: Create and wait for echo task
echo -e "${YELLOW}=== Example 1: Echo Task ===${NC}"
TASK_ID=$(create_task "echo" '{"message": "Hello from CI/CD"}')
wait_for_task "$TASK_ID" 30
echo ""

# Example 2: Create and wait for sleep task
echo -e "${YELLOW}=== Example 2: Long Running Task ===${NC}"
TASK_ID=$(create_task "sleep" '5')
wait_for_task "$TASK_ID" 30
echo ""

# Example 3: Create multiple tasks and wait for all
echo -e "${YELLOW}=== Example 3: Multiple Tasks ===${NC}"
TASK_IDS=()
for i in {1..3}; do
    TASK_ID=$(create_task "echo" "{\"iteration\": $i}")
    TASK_IDS+=("$TASK_ID")
done

# Wait for all tasks
ALL_COMPLETED=true
for task_id in "${TASK_IDS[@]}"; do
    if ! wait_for_task "$task_id" 30; then
        ALL_COMPLETED=false
    fi
done

if [ "$ALL_COMPLETED" = true ]; then
    echo -e "${GREEN}All tasks completed successfully${NC}"
else
    echo -e "${RED}Some tasks failed${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}CI/CD Integration Example Complete!${NC}"
