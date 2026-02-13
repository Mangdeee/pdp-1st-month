#!/bin/bash

echo "🔧 Complete Grafana Dashboard Fix"
echo "=================================="
echo ""

# Step 1: Check Prometheus has data
echo "1️⃣  Checking Prometheus data..."
RATE=$(curl -s "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total%5B5m%5D))" | python3 -c "import sys, json; d=json.load(sys.stdin); r=d.get('data',{}).get('result',[]); print(r[0]['value'][1] if r else '0')" 2>/dev/null)

if [ "$RATE" != "0" ] && [ -n "$RATE" ]; then
    echo "   ✅ Prometheus has data (rate: $RATE req/s)"
else
    echo "   ⚠️  Prometheus has no rate data yet"
    echo "   Run: ./scripts/generate-metrics-traffic.sh 300"
    echo ""
fi

# Step 2: Restart Grafana to reload config
echo ""
echo "2️⃣  Restarting Grafana..."
docker-compose restart grafana > /dev/null 2>&1
echo "   ✅ Grafana restarted"
sleep 5

# Step 3: Instructions
echo ""
echo "3️⃣  Manual Steps in Grafana:"
echo ""
echo "   a) Open Grafana: http://localhost:3000"
echo "      Login: admin / admin123"
echo ""
echo "   b) Go to: Configuration (⚙️) → Data Sources"
echo ""
echo "   c) You should see 'Prometheus' data source"
echo "      - If not, click 'Add data source' → Select 'Prometheus'"
echo "      - URL: http://prometheus:9090"
echo "      - Click 'Save & Test'"
echo ""
echo "   d) Go to: Dashboards → Browse"
echo "      Select: 'Task Manager - Working Dashboard'"
echo "      (or 'Task Manager - Simple Monitoring')"
echo ""
echo "   e) Set time range: 'Last 15 minutes'"
echo ""
echo "   f) Click refresh button (top-right)"
echo ""
echo "   g) Enable auto-refresh: Click refresh dropdown → '10s'"
echo ""

# Step 4: Alternative - Test in Prometheus first
echo "4️⃣  Test queries in Prometheus first:"
echo ""
echo "   Open: http://localhost:9090/graph"
echo ""
echo "   Test these queries:"
echo "   - sum(rate(http_requests_total[5m]))"
echo "   - histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))"
echo "   - up{job=\"task-manager\"}"
echo ""
echo "   If these work in Prometheus but not Grafana,"
echo "   the issue is the Grafana data source connection."
echo ""

# Step 5: Generate traffic if needed
echo "5️⃣  Generate traffic (if needed):"
echo ""
echo "   ./scripts/generate-metrics-traffic.sh 300"
echo ""

echo "✅ Setup complete!"
echo ""
echo "📊 Expected result:"
echo "   - HTTP Request Rate: Shows req/s > 0"
echo "   - Request Duration: Shows latency lines"
echo "   - Service Health: Shows '1' or 'UP'"
echo ""
