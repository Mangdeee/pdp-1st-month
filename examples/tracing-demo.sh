#!/bin/bash

# Jaeger Tracing Demo Script
# This script demonstrates the tracing functionality by making API calls
# and shows how to view traces in Jaeger UI

set -e

echo "🚀 Jaeger Tracing Demo for Task Manager API"
echo "==========================================="
echo

# Check if the API is running
if ! curl -s http://localhost:8080/health > /dev/null; then
    echo "❌ API is not running at http://localhost:8080"
    echo "Please start the application first:"
    echo "  docker-compose up -d"
    echo "  OR"
    echo "  go run cmd/server/main.go"
    exit 1
fi

echo "✅ API is running at http://localhost:8080"

# Check if Jaeger is running
if ! curl -s http://localhost:16686 > /dev/null; then
    echo "❌ Jaeger UI is not accessible at http://localhost:16686"
    echo "Please ensure Jaeger is running:"
    echo "  docker-compose up -d jaeger"
    exit 1
fi

echo "✅ Jaeger UI is accessible at http://localhost:16686"
echo

echo "🔍 Performing API operations to generate traces..."
echo

# Create some tasks to generate traces
echo "1. Creating tasks..."
TASK1_ID=$(curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Jaeger Tracing",
    "description": "Master distributed tracing with Jaeger and OpenTelemetry"
  }' | jq -r '.id')

TASK2_ID=$(curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Implement Error Handling", 
    "description": "Add comprehensive error handling to the application"
  }' | jq -r '.id')

echo "   Created task $TASK1_ID: Learn Jaeger Tracing"
echo "   Created task $TASK2_ID: Implement Error Handling"

# Get tasks to generate read traces
echo
echo "2. Retrieving tasks..."
curl -s "http://localhost:8080/api/v1/tasks?page=1&page_size=10" > /dev/null
echo "   Retrieved task list"

curl -s "http://localhost:8080/api/v1/tasks/$TASK1_ID" > /dev/null
echo "   Retrieved task $TASK1_ID"

# Update a task
echo
echo "3. Updating task..."
curl -s -X PUT "http://localhost:8080/api/v1/tasks/$TASK1_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }' > /dev/null
echo "   Updated task $TASK1_ID status to in_progress"

# Get statistics
echo
echo "4. Getting task statistics..."
curl -s "http://localhost:8080/api/v1/tasks/stats" > /dev/null
echo "   Retrieved task statistics"

# Demonstrate error tracing
echo
echo "5. Demonstrating error tracing..."
curl -s "http://localhost:8080/api/v1/tasks/9999" > /dev/null
echo "   Attempted to get non-existent task (generates error trace)"

echo
echo "🎉 Demo completed! Traces have been generated."
echo
echo "📊 View traces in Jaeger UI:"
echo "   1. Open http://localhost:16686 in your browser"
echo "   2. Select 'task-manager' from the Service dropdown"
echo "   3. Click 'Find Traces' to see the generated traces"
echo "   4. Click on any trace to see detailed span information"
echo
echo "🔍 Look for these operations in the traces:"
echo "   - CreateTask (2 traces)"
echo "   - GetTasks (1 trace)"  
echo "   - GetTask (2 traces - 1 success, 1 error)"
echo "   - UpdateTask (1 trace)"
echo "   - GetTaskStats (1 trace)"
echo
echo "💡 Pro tip: Filter traces by:"
echo "   - Operation: CreateTask, GetTask, etc."
echo "   - Tags: error=true (to see error traces)"
echo "   - Duration: >100ms (to find slow operations)"
echo

# Clean up created tasks
echo "🧹 Cleaning up created tasks..."
curl -s -X DELETE "http://localhost:8080/api/v1/tasks/$TASK1_ID" > /dev/null
curl -s -X DELETE "http://localhost:8080/api/v1/tasks/$TASK2_ID" > /dev/null
echo "   Deleted test tasks"

echo
echo "✨ Jaeger tracing demo completed successfully!"
echo "   Visit http://localhost:16686 to explore the traces"
