#!/bin/bash

# Script to test HighErrorRate alert
# Generates enough errors to trigger the >5% error rate alert

echo "🚨 Testing High Error Rate Alert"
echo "=================================="
echo ""
echo "This will generate errors to trigger the HighErrorRate alert"
echo "Alert fires when error rate > 5% for 5 minutes"
echo ""

read -p "Press Enter to start generating errors..."

echo "⚠️  Generating errors (this will take ~5 minutes)..."
echo "   Target: Error rate > 5%"
echo ""

# Counters
total_requests=0
error_requests=0

# Generate traffic with errors
for i in {1..300}; do
    # Normal request (success)
    curl -s http://localhost:8080/health > /dev/null 2>&1
    total_requests=$((total_requests + 1))
    
    # Every 10th request, generate an error
    if [ $((i % 10)) -eq 0 ]; then
        # Try invalid endpoints to generate 404/500 errors
        curl -s http://localhost:8080/api/v1/tasks/999999999 > /dev/null 2>&1
        curl -s -X POST http://localhost:8080/api/v1/tasks \
            -H "Content-Type: application/json" \
            -d '{"invalid": "data", "missing": "required fields"}' > /dev/null 2>&1
        error_requests=$((error_requests + 2))
        total_requests=$((total_requests + 2))
    fi
    
    # Show progress every 50 requests
    if [ $((i % 50)) -eq 0 ]; then
        error_rate=$(echo "scale=2; $error_requests * 100 / $total_requests" | bc)
        echo "   Progress: $i requests, Error rate: ${error_rate}%"
    fi
    
    sleep 1
done

echo ""
echo "✅ Generated $total_requests total requests with $error_requests errors"
error_rate=$(echo "scale=2; $error_requests * 100 / $total_requests" | bc)
echo "   Error rate: ${error_rate}%"
echo ""

echo "⏳ Waiting 30 seconds for Prometheus to scrape and evaluate..."
sleep 30

echo ""
echo "📊 Checking alert status..."
echo ""

# Check for HighErrorRate alert
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
alerts = data.get('data', {}).get('alerts', [])
firing = [a for a in alerts if a.get('state') == 'firing' and 'ErrorRate' in a.get('labels', {}).get('alertname', '')]
if firing:
    print('  ✅ HighErrorRate alert is FIRING!')
    for alert in firing:
        print(f\"    Description: {alert.get('annotations', {}).get('description', 'No description')}\")
        print(f\"    Value: {alert.get('value', 'N/A')}\")
else:
    print('  ℹ️  HighErrorRate alert not firing yet')
    print('  (May need more errors or more time)')
"

echo ""
echo "🔗 View in browser:"
echo "   - Prometheus Alerts: http://localhost:9090/alerts"
echo "   - Alertmanager: http://localhost:9093"
echo ""
echo "💡 Tip: Check the error rate metric:"
echo "   curl 'http://localhost:9090/api/v1/query?query=(sum(rate(http_requests_total{job=\"task-manager\",status=~\"5..\"}[5m]))/sum(rate(http_requests_total{job=\"task-manager\"}[5m])))*100'"

