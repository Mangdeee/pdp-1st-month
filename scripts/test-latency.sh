#!/bin/bash

# Script to test HighP99Latency alert
# Generates requests with artificial delays to trigger the >500ms P99 latency alert

echo "⏱️  Testing P95/P99 Latency Metrics and Alert"
echo "=============================================="
echo ""
echo "This script will:"
echo "  1. Generate requests with varying latencies"
echo "  2. Trigger some slow requests (>500ms) to test P99 alert"
echo "  3. Show you how to verify metrics in Prometheus and Grafana"
echo ""
echo "Alert fires when P99 latency > 500ms for 1 minute (reduced for testing)"
echo ""

# Check if services are running
if ! curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "❌ Error: Application is not running on http://localhost:8080"
    echo "   Please start the application first: docker-compose up -d"
    exit 1
fi

echo "✅ Application is running"
echo ""

read -p "Press Enter to start latency testing..."

echo ""
echo "📊 Phase 1: Generating baseline traffic (normal latencies)"
echo "   This will create a baseline of fast requests..."
echo ""

# Generate baseline fast requests
for i in {1..50}; do
    curl -s http://localhost:8080/health > /dev/null 2>&1
    curl -s http://localhost:8080/api/v1/tasks > /dev/null 2>&1
    if [ $((i % 10)) -eq 0 ]; then
        echo "   Generated $i baseline requests..."
    fi
    sleep 0.1
done

echo ""
echo "📊 Phase 2: Generating slow requests to trigger P99 alert"
echo "   This will take ~1-2 minutes to meet the alert duration requirement"
echo "   Generating requests with artificial delays..."
echo ""

# Counters
total_requests=0
slow_requests=0

# Generate traffic with some slow requests
# We'll use a test endpoint that has a configurable delay to make requests actually slow

echo "   Using /api/v1/test/slow endpoint with 600ms delay to create slow requests"
echo ""

# Generate requests for ~2 minutes to ensure alert fires
# 120 requests * 0.5s sleep = ~60 seconds, plus request time = ~2 minutes total
for i in {1..120}; do
    # Most requests are fast
    if [ $((i % 5)) -ne 0 ]; then
        curl -s http://localhost:8080/health > /dev/null 2>&1
        total_requests=$((total_requests + 1))
    else
        # Every 5th request, use the slow endpoint with 600ms delay
        # This makes the HTTP request itself take >500ms, which will be measured by metrics
        start_time=$(date +%s%N)
        
        # Call the slow endpoint with 600ms delay (exceeds 500ms threshold)
        curl -s "http://localhost:8080/api/v1/test/slow?delay=600" > /dev/null 2>&1
        
        end_time=$(date +%s%N)
        duration=$(( (end_time - start_time) / 1000000 ))  # Convert to milliseconds
        
        total_requests=$((total_requests + 1))
        if [ $duration -gt 500 ]; then
            slow_requests=$((slow_requests + 1))
        fi
        
        if [ $((i % 20)) -eq 0 ]; then
            echo "   Progress: $i requests, $slow_requests slow requests (>500ms), last duration: ${duration}ms"
        fi
    fi
    
    # Small delay between requests
    sleep 0.5
done

echo ""
echo "✅ Generated $total_requests total requests"
echo "   Slow requests (>500ms): $slow_requests"
echo ""

echo "⏳ Waiting 30 seconds for Prometheus to scrape and evaluate alerts..."
sleep 30

echo ""
echo "📊 Checking P99 latency metrics..."
echo ""

# Query P99 latency
P99_QUERY='histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job))'
P99_RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=$P99_QUERY" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    result = data.get('data', {}).get('result', [])
    if result:
        value = float(result[0].get('value', [None, '0'])[1])
        print(f'{value:.3f}')
    else:
        print('0.000')
except:
    print('0.000')
")

if [ -n "$P99_RESULT" ]; then
    P99_MS=$(echo "$P99_RESULT * 1000" | bc | xargs printf "%.0f")
    echo "   Current P99 Latency: ${P99_MS}ms"
    
    if (( $(echo "$P99_MS > 500" | bc -l) )); then
        echo "   ⚠️  P99 latency exceeds 500ms threshold!"
    else
        echo "   ✅ P99 latency is below 500ms threshold"
    fi
else
    echo "   ⚠️  Could not retrieve P99 latency"
fi

# Query P95 latency
P95_QUERY='histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job))'
P95_RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=$P95_QUERY" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    result = data.get('data', {}).get('result', [])
    if result:
        value = float(result[0].get('value', [None, '0'])[1])
        print(f'{value:.3f}')
    else:
        print('0.000')
except:
    print('0.000')
")

if [ -n "$P95_RESULT" ]; then
    P95_MS=$(echo "$P95_RESULT * 1000" | bc | xargs printf "%.0f")
    echo "   Current P95 Latency: ${P95_MS}ms"
fi

echo ""
echo "📊 Checking alert status..."
echo ""

# Check for HighP99Latency alert
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
alerts = data.get('data', {}).get('alerts', [])
firing = [a for a in alerts if a.get('state') == 'firing' and 'P99Latency' in a.get('labels', {}).get('alertname', '')]
if firing:
    print('  ✅ HighP99Latency alert is FIRING!')
    for alert in firing:
        print(f\"    Description: {alert.get('annotations', {}).get('description', 'No description')}\")
        value = alert.get('value', 'N/A')
        if value != 'N/A':
            try:
                value_ms = float(value) * 1000
                print(f\"    P99 Latency: {value_ms:.0f}ms\")
            except:
                print(f\"    Value: {value}\")
else:
    print('  ℹ️  HighP99Latency alert not firing yet')
    print('  (May need more slow requests or more time - alert requires 1 minute)')
"

echo ""
echo "🔗 View in browser:"
echo "   - Prometheus Alerts: http://localhost:9090/alerts"
echo "   - Prometheus Graph: http://localhost:9090/graph?g0.expr=$P99_QUERY"
echo "   - Grafana Dashboard: http://localhost:3000 (Task Manager - Comprehensive Monitoring)"
echo "   - Alertmanager: http://localhost:9093"
echo ""
echo "💡 Useful Prometheus queries:"
echo ""
echo "   P99 Latency:"
echo "   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'"
echo ""
echo "   P95 Latency:"
echo "   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.95,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'"
echo ""
echo "   P50 Latency (Median):"
echo "   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.50,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'"
echo ""
echo "   Latency by endpoint:"
echo "   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,endpoint))'"
echo ""

