#!/bin/bash

echo "🔍 Grafana Dashboard Diagnostic Tool"
echo "======================================"
echo ""

# Check services
echo "1️⃣  Checking Services..."
docker-compose ps | grep -E "app|prometheus|grafana" | grep -E "Up|healthy" || echo "⚠️  Some services may not be running"
echo ""

# Check metrics endpoint
echo "2️⃣  Checking Metrics Endpoint..."
METRICS_COUNT=$(curl -s http://localhost:8080/metrics | grep -c "^http_requests_total")
if [ "$METRICS_COUNT" -gt 0 ]; then
    echo "✅ Metrics endpoint has $METRICS_COUNT http_requests_total metrics"
    curl -s http://localhost:8080/metrics | grep "^http_requests_total" | head -3
else
    echo "❌ No http_requests_total metrics found"
fi
echo ""

# Check Prometheus targets
echo "3️⃣  Checking Prometheus Targets..."
TARGET_STATUS=$(curl -s http://localhost:9090/api/v1/targets | grep -o '"health":"up"' | wc -l)
if [ "$TARGET_STATUS" -gt 0 ]; then
    echo "✅ Prometheus has $TARGET_STATUS UP target(s)"
else
    echo "⚠️  No UP targets found in Prometheus"
fi
echo ""

# Test Prometheus queries
echo "4️⃣  Testing Prometheus Queries..."
echo ""

echo "   a) Testing: http_requests_total"
RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=http_requests_total" | grep -o '"result":\[' | wc -l)
if [ "$RESULT" -gt 0 ]; then
    echo "   ✅ Query returns data"
    curl -s "http://localhost:9090/api/v1/query?query=http_requests_total" | python3 -c "import sys, json; d=json.load(sys.stdin); print(f\"      Found {len(d.get('data', {}).get('result', []))} metric series\")" 2>/dev/null || echo "      (Could not parse count)"
else
    echo "   ❌ Query returns no data"
fi
echo ""

echo "   b) Testing: sum(rate(http_requests_total[5m]))"
RATE_RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total[5m]))" | grep -o '"value":\[.*\]' | head -1)
if [ -n "$RATE_RESULT" ]; then
    echo "   ✅ Rate query returns data"
    echo "   $RATE_RESULT"
else
    echo "   ⚠️  Rate query returns no data (need at least 2 scrapes = 30+ seconds of data)"
fi
echo ""

echo "   c) Testing: histogram_quantile(0.99, ...)"
HIST_RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le))" | grep -o '"value":\[.*\]' | head -1)
if [ -n "$HIST_RESULT" ]; then
    echo "   ✅ Histogram query returns data"
    echo "   $HIST_RESULT"
else
    echo "   ⚠️  Histogram query returns no data (need more time for rate calculation)"
fi
echo ""

# Check Grafana data source
echo "5️⃣  Grafana Data Source Check..."
echo "   ⚠️  Manual check required:"
echo "   1. Open http://localhost:3000"
echo "   2. Go to Configuration → Data Sources"
echo "   3. Click 'Prometheus'"
echo "   4. Verify URL: http://prometheus:9090"
echo "   5. Click 'Save & Test'"
echo ""

# Recommendations
echo "📋 Recommendations:"
echo ""

# Check if we have enough data
LAST_SCRAPE=$(curl -s http://localhost:9090/api/v1/targets | grep -o '"lastScrape":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$LAST_SCRAPE" ]; then
    echo "   Last Prometheus scrape: $LAST_SCRAPE"
fi

echo ""
echo "   If 'No data' persists:"
echo "   1. Generate continuous traffic:"
echo "      ./scripts/generate-metrics-traffic.sh 300"
echo ""
echo "   2. Wait 2-3 minutes for Prometheus to aggregate data"
echo ""
echo "   3. In Grafana:"
echo "      - Set time range to 'Last 15 minutes'"
echo "      - Click refresh button"
echo "      - Enable auto-refresh (10s)"
echo ""
echo "   4. Test queries directly in Prometheus:"
echo "      http://localhost:9090/graph"
echo "      Query: sum(rate(http_requests_total[5m]))"
echo ""
