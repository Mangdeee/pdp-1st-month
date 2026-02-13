#!/bin/bash

# Task Manager API Demo Script
# This script demonstrates the API functionality

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "🚀 Task Manager API Demo"
echo "========================"

# Check if server is running
echo "📋 Checking server health..."
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo "❌ Server is not running. Please start it with 'make run'"
    exit 1
fi
echo "✅ Server is healthy!"

echo ""
echo "📝 Creating tasks..."

# Create first task
TASK1=$(curl -s -X POST "$API_URL/tasks" \
    -H "Content-Type: application/json" \
    -d '{
        "title": "Learn Go fundamentals",
        "description": "Study goroutines, channels, and error handling"
    }')

TASK1_ID=$(echo "$TASK1" | grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "✅ Created task 1 (ID: $TASK1_ID): Learn Go fundamentals"

# Create second task
TASK2=$(curl -s -X POST "$API_URL/tasks" \
    -H "Content-Type: application/json" \
    -d '{
        "title": "Build REST API",
        "description": "Create a production-ready API with middleware"
    }')

TASK2_ID=$(echo "$TASK2" | grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "✅ Created task 2 (ID: $TASK2_ID): Build REST API"

# Create third task
TASK3=$(curl -s -X POST "$API_URL/tasks" \
    -H "Content-Type: application/json" \
    -d '{
        "title": "Write comprehensive tests",
        "description": "Unit tests, integration tests, and API testing"
    }')

TASK3_ID=$(echo "$TASK3" | grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "✅ Created task 3 (ID: $TASK3_ID): Write comprehensive tests"

echo ""
echo "📋 Listing all tasks..."
curl -s "$API_URL/tasks" | jq '.'

echo ""
echo "🔄 Updating task status..."

# Update first task to in_progress
curl -s -X PUT "$API_URL/tasks/$TASK1_ID" \
    -H "Content-Type: application/json" \
    -d '{"status": "in_progress"}' > /dev/null
echo "✅ Updated task $TASK1_ID to 'in_progress'"

# Update second task to completed
curl -s -X PUT "$API_URL/tasks/$TASK2_ID" \
    -H "Content-Type: application/json" \
    -d '{"status": "completed"}' > /dev/null
echo "✅ Updated task $TASK2_ID to 'completed'"

echo ""
echo "📊 Getting task statistics..."
curl -s "$API_URL/tasks/stats" | jq '.'

echo ""
echo "🔍 Getting specific task..."
curl -s "$API_URL/tasks/$TASK1_ID" | jq '.'

echo ""
echo "📋 Testing pagination..."
echo "Page 1 (limit 2):"
curl -s "$API_URL/tasks?page=1&page_size=2" | jq '.data | length'

echo ""
echo "🧪 Testing error handling..."
echo "Trying to get non-existent task (ID: 99999):"
ERROR_RESPONSE=$(curl -s "$API_URL/tasks/99999")
echo "$ERROR_RESPONSE" | jq '.'

echo ""
echo "🗑️ Cleaning up - deleting one task..."
curl -s -X DELETE "$API_URL/tasks/$TASK3_ID" > /dev/null
echo "✅ Deleted task $TASK3_ID"

echo ""
echo "📊 Final statistics..."
curl -s "$API_URL/tasks/stats" | jq '.'

echo ""
echo "🎉 Demo completed successfully!"
echo "💡 Try exploring the API further with different endpoints and parameters."
