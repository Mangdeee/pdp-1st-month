# Fix "No Data" in Grafana Dashboard

## 🔍 Root Cause

The `rate()` function in Prometheus requires **at least 2 data points** within the time window to calculate a rate. Since:
- Prometheus scrapes every **15 seconds**
- The dashboard uses `rate(http_requests_total[5m])` 
- You need **continuous traffic** for at least **1-2 minutes** before data appears

## ✅ Solution Steps

### Step 1: Generate Continuous Traffic

**Option A: Use the traffic generator script (Recommended)**
```bash
# Generate traffic for 5 minutes
./scripts/generate-metrics-traffic.sh 300

# Or run in background
./scripts/generate-metrics-traffic.sh 600 &
```

**Option B: Manual continuous traffic**
```bash
# Run this in a separate terminal - it will run for 5 minutes
for i in {1..150}; do
  curl -s http://localhost:8080/api/v1/tasks > /dev/null
  curl -s http://localhost:8080/health > /dev/null
  sleep 2
done
```

**Option C: Quick test (30 seconds)**
```bash
# Quick burst of traffic
for i in {1..30}; do
  curl -s http://localhost:8080/api/v1/tasks > /dev/null &
  curl -s http://localhost:8080/health > /dev/null &
done
wait
```

### Step 2: Wait for Prometheus to Aggregate

**Important**: After generating traffic, wait **1-2 minutes** for:
- Prometheus to scrape multiple times (every 15s)
- Rate calculations to have enough data points
- Time series to be established

### Step 3: Verify in Prometheus First

Before checking Grafana, verify Prometheus has the data:

1. **Open Prometheus**: http://localhost:9090
2. **Go to Graph tab**
3. **Test this query**:
   ```promql
   sum(rate(http_requests_total[5m]))
   ```
4. **Click "Execute"**
5. **Check the graph** - you should see a line with values > 0

**If Prometheus shows data but Grafana doesn't**, see Step 4.

### Step 4: Fix Grafana Data Source

1. **Open Grafana**: http://localhost:3000
2. **Login**: admin / admin123
3. **Go to**: Configuration (⚙️ icon) → Data Sources
4. **Click**: "Prometheus" (or "Add data source" if it doesn't exist)
5. **Verify/Set**:
   - **URL**: `http://prometheus:9090`
   - **Access**: Server (default)
   - **Scrape interval**: 15s
6. **Click**: "Save & Test"
   - Should show: ✅ "Data source is working"
7. **If test fails**, check network:
   ```bash
   docker-compose exec grafana ping prometheus
   ```

### Step 5: Fix Dashboard Time Range

1. **Open your dashboard** in Grafana
2. **Click the time picker** (top-right, shows "Last 1 hour")
3. **Select**: "Last 15 minutes" or "Last 5 minutes"
4. **Click**: "Apply"
5. **Click**: Refresh button (circular arrow)
6. **Enable auto-refresh**: Click refresh dropdown → Select "10s"

### Step 6: Test Individual Queries

If still no data, test queries directly in Grafana:

1. **Click "Edit"** on the dashboard
2. **Click on a panel** (e.g., "HTTP Request Rate")
3. **Check the query** - should be:
   ```promql
   sum(rate(http_requests_total[5m])) by (method, endpoint)
   ```
4. **Click "Run query"** button
5. **Check if data appears** in the query result panel

## 🔧 Alternative: Use Simpler Queries (Temporary Fix)

If `rate()` still doesn't work, you can temporarily use simpler queries:

### Instead of:
```promql
sum(rate(http_requests_total[5m]))
```

### Use:
```promql
# Total requests (no rate calculation needed)
sum(http_requests_total)

# Or use increase() which is more forgiving
sum(increase(http_requests_total[5m]))
```

**To update dashboard queries:**
1. Edit dashboard → Click panel → Edit query
2. Replace `rate()` with `increase()` or use `sum(http_requests_total)`
3. Save dashboard

## 🎯 Quick Verification Checklist

Run this to verify everything:

```bash
# 1. Check services are running
docker-compose ps | grep -E "app|prometheus|grafana"

# 2. Check metrics are being generated
curl http://localhost:8080/metrics | grep http_requests_total | head -3

# 3. Check Prometheus has data
curl "http://localhost:9090/api/v1/query?query=http_requests_total" | grep -o '"result":\[' | wc -l

# 4. Generate traffic
./scripts/generate-metrics-traffic.sh 300

# 5. Wait 2 minutes, then check rate query
curl "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total[5m]))"
```

## 🐛 Common Issues

### Issue: "No data" even after 5 minutes

**Solution:**
1. Check Prometheus targets: http://localhost:9090/targets
   - `task-manager` should be **UP** (green)
   - **Last Scrape** should be recent (< 1 minute ago)

2. Check if app is generating metrics:
   ```bash
   curl http://localhost:8080/metrics | grep http_requests_total
   ```

3. Restart Prometheus:
   ```bash
   docker-compose restart prometheus
   ```

### Issue: Prometheus has data but Grafana doesn't

**Solution:**
1. Verify data source URL: `http://prometheus:9090` (not `http://localhost:9090`)
2. Test data source: Configuration → Data Sources → Prometheus → "Save & Test"
3. Check time range includes when data was generated
4. Reload dashboard (refresh page)

### Issue: Rate queries return "No data"

**Solution:**
- `rate()` needs at least 2 scrapes = 30+ seconds of continuous data
- Generate traffic for longer: `./scripts/generate-metrics-traffic.sh 600`
- Wait 2-3 minutes after traffic starts
- Use shorter time window: `rate(http_requests_total[1m])` instead of `[5m]`

## 📊 Expected Results

After following these steps, you should see:

1. **HTTP Request Rate panel**: Shows number > 0 (e.g., "0.5 req/s")
2. **Request Duration panel**: Shows lines on graph
3. **Service Health panel**: Shows "1" or "UP" (green)
4. **HTTP Status Codes panel**: Shows lines for different status codes

## 🚀 Quick Start Command

**One command to fix everything:**

```bash
# Generate traffic, wait, then open Grafana
./scripts/generate-metrics-traffic.sh 300 & \
sleep 120 && \
echo "✅ Traffic generated! Open Grafana: http://localhost:3000" && \
echo "   Set time range to 'Last 15 minutes' and click refresh"
```

## 📝 Still Not Working?

1. **Run diagnostic**: `./scripts/diagnose-grafana.sh`
2. **Check logs**:
   ```bash
   docker-compose logs prometheus | tail -50
   docker-compose logs grafana | tail -50
   ```
3. **Restart everything**:
   ```bash
   docker-compose restart app prometheus grafana
   ```
4. **Check network**:
   ```bash
   docker-compose exec grafana ping prometheus
   docker-compose exec prometheus ping app
   ```

---

**Remember**: The key is **continuous traffic** for **1-2 minutes** before data appears in Grafana!
