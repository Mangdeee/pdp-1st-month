#!/bin/bash

# Script to verify and fix Grafana data source configuration

echo "🔍 Checking Grafana data source configuration..."
echo ""

# Check if Grafana is accessible
if ! curl -s http://localhost:3000/api/health > /dev/null; then
    echo "❌ Grafana is not accessible at http://localhost:3000"
    echo "   Start it with: docker-compose up -d grafana"
    exit 1
fi

echo "✅ Grafana is running"
echo ""

# Check Prometheus is accessible
if ! curl -s http://localhost:9090/api/v1/status/config > /dev/null; then
    echo "❌ Prometheus is not accessible at http://localhost:9090"
    echo "   Start it with: docker-compose up -d prometheus"
    exit 1
fi

echo "✅ Prometheus is running"
echo ""

# Check if Prometheus has data
echo "📊 Checking Prometheus for metrics..."
HAS_DATA=$(curl -s "http://localhost:9090/api/v1/query?query=http_requests_total" | grep -o '"result":\[' | wc -l)

if [ "$HAS_DATA" -gt 0 ]; then
    echo "✅ Prometheus has metrics data"
else
    echo "⚠️  Prometheus has no metrics yet"
    echo "   Generate traffic: ./scripts/generate-metrics-traffic.sh 300"
fi

echo ""
echo "📝 Manual Steps Required:"
echo ""
echo "1. Open Grafana: http://localhost:3000"
echo "   Login: admin / admin123"
echo ""
echo "2. Go to Configuration (⚙️) → Data Sources"
echo ""
echo "3. Click 'Prometheus' or 'Add data source'"
echo ""
echo "4. Verify/Set:"
echo "   - URL: http://prometheus:9090"
echo "   - Access: Server (default)"
echo "   - Scrape interval: 15s"
echo ""
echo "5. Click 'Save & Test'"
echo "   Should show: ✅ 'Data source is working'"
echo ""
echo "6. Go to Dashboards → Browse"
echo "   Select: 'Task Manager - Simple Monitoring'"
echo ""
echo "7. Set time range to 'Last 15 minutes'"
echo ""
echo "8. Click refresh button"
echo ""
echo "✅ If data source test fails, check:"
echo "   - docker-compose exec grafana ping prometheus"
echo "   - docker network ls | grep task-manager"
echo ""
