#!/bin/bash

# Script to generate continuous traffic for testing Grafana dashboards
# Usage: ./scripts/generate-metrics-traffic.sh [duration_seconds] [interval_seconds]

DURATION=${1:-300}  # Default 5 minutes
INTERVAL=${2:-2}    # Default 2 seconds between requests

echo "🚀 Generating traffic for $DURATION seconds (interval: ${INTERVAL}s)"
echo "📊 This will create metrics visible in Grafana"
echo ""

START_TIME=$(date +%s)
END_TIME=$((START_TIME + DURATION))
REQUEST_COUNT=0

# Function to make a request
make_request() {
    local endpoint=$1
    local method=${2:-GET}
    
    if [ "$method" == "GET" ]; then
        curl -s -o /dev/null -w "%{http_code}" "http://localhost:8080${endpoint}" > /dev/null 2>&1
    elif [ "$method" == "POST" ]; then
        curl -s -o /dev/null -w "%{http_code}" -X POST \
            -H "Content-Type: application/json" \
            -d '{"title":"Test Task","description":"Generated for metrics"}' \
            "http://localhost:8080${endpoint}" > /dev/null 2>&1
    fi
    
    REQUEST_COUNT=$((REQUEST_COUNT + 1))
}

# Trap Ctrl+C
trap 'echo ""; echo "✅ Stopped. Generated $REQUEST_COUNT requests"; exit 0' INT

echo "Starting at $(date)"
echo "Press Ctrl+C to stop early"
echo ""

while [ $(date +%s) -lt $END_TIME ]; do
    # Mix of different endpoints and methods
    make_request "/api/v1/tasks" "GET"
    sleep 0.5
    
    make_request "/health" "GET"
    sleep 0.5
    
    make_request "/api/v1/tasks" "POST"
    sleep 0.5
    
    # Occasionally trigger slow endpoint for latency metrics
    if [ $((REQUEST_COUNT % 10)) -eq 0 ]; then
        curl -s "http://localhost:8080/api/v1/test/slow?delay=300" > /dev/null 2>&1
        REQUEST_COUNT=$((REQUEST_COUNT + 1))
    fi
    
    # Occasionally trigger 404 for error metrics
    if [ $((REQUEST_COUNT % 15)) -eq 0 ]; then
        curl -s "http://localhost:8080/api/v1/tasks/999999" > /dev/null 2>&1
        REQUEST_COUNT=$((REQUEST_COUNT + 1))
    fi
    
    # Progress indicator
    if [ $((REQUEST_COUNT % 20)) -eq 0 ]; then
        ELAPSED=$(($(date +%s) - START_TIME))
        REMAINING=$((DURATION - ELAPSED))
        echo "⏳ Generated $REQUEST_COUNT requests | ~$REMAINING seconds remaining"
    fi
    
    sleep $INTERVAL
done

echo ""
echo "✅ Completed! Generated $REQUEST_COUNT requests"
echo "📊 Check Grafana dashboard now - data should be visible"
echo ""
