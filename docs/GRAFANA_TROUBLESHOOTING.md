# Grafana Dashboard Troubleshooting Guide

## Issue: "No Data" in Grafana Dashboard

If you're seeing "No data" in all Grafana panels, follow these steps:

---

## ✅ Quick Fix Steps

### Step 1: Generate Traffic

The dashboard needs HTTP requests to show data. Run this script to generate continuous traffic:

```bash
# Generate traffic for 5 minutes (default)
./scripts/generate-metrics-traffic.sh

# Or specify duration (in seconds)
./scripts/generate-metrics-traffic.sh 600  # 10 minutes

# Or run in background
./scripts/generate-metrics-traffic.sh 300 &
```

**Manual Traffic Generation:**
```bash
# Quick test - generate 50 requests
for i in {1..50}; do
  curl -s http://localhost:8080/api/v1/tasks > /dev/null
  curl -s http://localhost:8080/health > /dev/null
  sleep 1
done
```

### Step 2: Adjust Time Range in Grafana

1. **Open Grafana** → http://localhost:3000
2. **Click the time picker** (top-right, shows "Last 15 minutes")
3. **Select a wider range**:
   - "Last 5 minutes" (if you just generated traffic)
   - "Last 15 minutes" (recommended for testing)
   - "Last 1 hour" (if you want to see historical data)
4. **Click "Apply"**

### Step 3: Refresh the Dashboard

1. Click the **refresh button** (circular arrow icon, top-right)
2. Or set **auto-refresh**:
   - Click refresh dropdown → Select "10s" or "30s"
   - Dashboard will auto-update

### Step 4: Verify Prometheus Has Data

1. **Open Prometheus** → http://localhost:9090
2. **Go to Graph tab**
3. **Test queries**:

```promql
# Check if metrics exist
http_requests_total

# Check request rate (should show value > 0)
sum(rate(http_requests_total[5m]))

# Check latency
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))
```

If these queries return data, Prometheus is working correctly.

---

## 🔍 Detailed Troubleshooting

### Check 1: Verify Services Are Running

```bash
docker-compose ps
```

**Expected Output:**
- `task-manager-app`: Up
- `task-manager-prometheus`: Up
- `task-manager-grafana`: Up

**If services are down:**
```bash
docker-compose up -d
```

### Check 2: Verify Metrics Endpoint

```bash
# Check if app exposes metrics
curl http://localhost:8080/metrics | grep http_requests_total

# Should show output like:
# http_requests_total{endpoint="/api/v1/tasks",method="GET",status="OK"} 10
```

**If no output:**
- App might not be running
- Check logs: `docker-compose logs app`

### Check 3: Verify Prometheus Scraping

```bash
# Check Prometheus targets
curl http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | select(.labels.job=="task-manager")'
```

**Or in browser:**
1. Go to http://localhost:9090/targets
2. Find `task-manager` job
3. Should show **State: UP** (green)
4. **Last Scrape** should be recent (< 1 minute ago)

**If target is DOWN:**
- Check app is accessible: `curl http://localhost:8080/health`
- Check Prometheus config: `docker-compose exec prometheus cat /etc/prometheus/prometheus.yml`
- Restart Prometheus: `docker-compose restart prometheus`

### Check 4: Verify Grafana Data Source

1. **Open Grafana** → http://localhost:3000
2. **Go to**: Configuration (gear icon) → Data Sources
3. **Click**: Prometheus
4. **Verify**:
   - URL: `http://prometheus:9090`
   - Access: Server (default)
5. **Click**: "Save & Test"
   - Should show: "Data source is working"

**If data source fails:**
- Check Prometheus is accessible from Grafana container
- Verify network: `docker network ls | grep task-manager`

### Check 5: Verify Dashboard Queries

The dashboard uses these queries. Test them in Prometheus:

**Request Rate:**
```promql
sum(rate(http_requests_total[5m]))
```

**P99 Latency:**
```promql
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) * 1000
```

**Error Rate:**
```promql
(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
```

**If queries return "No data":**
- Generate more traffic (see Step 1)
- Wait 1-2 minutes for Prometheus to scrape
- Check time range covers when traffic was generated

---

## 🎯 Common Issues and Solutions

### Issue: "No data" even after generating traffic

**Solution:**
1. **Wait 30-60 seconds** - Prometheus scrapes every 15s, needs time to aggregate
2. **Check time range** - Make sure it includes when you generated traffic
3. **Verify metrics exist**:
   ```bash
   curl http://localhost:8080/metrics | grep http_requests_total
   ```

### Issue: Only some panels show data

**Solution:**
- Some metrics need more data points (e.g., rate() needs at least 2 scrapes)
- Generate more traffic: `./scripts/generate-metrics-traffic.sh 600`
- Wait 2-3 minutes for data to accumulate

### Issue: Dashboard shows old data

**Solution:**
1. Click **refresh** button
2. Adjust **time range** to include current time
3. Check **auto-refresh** is enabled (10s or 30s)

### Issue: Prometheus shows data but Grafana doesn't

**Solution:**
1. **Verify data source** (Check 4 above)
2. **Check dashboard time range** matches Prometheus query time
3. **Reload dashboard**: Click refresh or reload page
4. **Check panel queries** match Prometheus queries exactly

### Issue: "No data" for specific metrics (e.g., error rate)

**Solution:**
- Error rate needs errors to show data
- Generate errors:
  ```bash
  # Generate 404 errors
  for i in {1..20}; do
    curl http://localhost:8080/api/v1/tasks/999999
    sleep 1
  done
  ```

---

## 📊 Testing Queries Directly

### In Prometheus UI (http://localhost:9090)

**1. Request Rate:**
```promql
sum(rate(http_requests_total[5m]))
```

**2. Request Rate by Endpoint:**
```promql
sum(rate(http_requests_total[5m])) by (endpoint)
```

**3. P50 Latency:**
```promql
histogram_quantile(0.50, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) * 1000
```

**4. P95 Latency:**
```promql
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) * 1000
```

**5. P99 Latency:**
```promql
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) * 1000
```

**6. Error Rate:**
```promql
(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
```

**7. Error Rate by Endpoint:**
```promql
sum(rate(http_request_errors_total[5m])) by (endpoint)
```

**8. Total Requests:**
```promql
sum(http_requests_total)
```

---

## 🚀 Quick Start Checklist

- [ ] Services running: `docker-compose ps`
- [ ] Metrics endpoint working: `curl http://localhost:8080/metrics | grep http_requests`
- [ ] Prometheus scraping: http://localhost:9090/targets (task-manager = UP)
- [ ] Generate traffic: `./scripts/generate-metrics-traffic.sh 300`
- [ ] Wait 1-2 minutes
- [ ] Open Grafana: http://localhost:3000
- [ ] Set time range: "Last 15 minutes"
- [ ] Click refresh
- [ ] Data should appear!

---

## 📝 Manual Panel Testing

If dashboard still shows "No data", test individual panels:

### Test Request Rate Panel

1. **Edit dashboard** → Click "Edit" button
2. **Click on "Request Rate" panel**
3. **Check query**:
   ```promql
   sum(rate(http_requests_total[5m]))
   ```
4. **Click "Run query"** (should show data)
5. **Check time range** in panel matches dashboard time range

### Test Latency Panel

1. **Edit "Request Duration Percentiles" panel**
2. **Check queries**:
   ```promql
   histogram_quantile(0.50, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint)) * 1000
   histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint)) * 1000
   histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint)) * 1000
   ```
3. **Click "Run query"**

---

## 🆘 Still Not Working?

1. **Check logs**:
   ```bash
   docker-compose logs app | tail -50
   docker-compose logs prometheus | tail -50
   docker-compose logs grafana | tail -50
   ```

2. **Restart services**:
   ```bash
   docker-compose restart app prometheus grafana
   ```

3. **Verify network**:
   ```bash
   docker-compose exec grafana ping prometheus
   docker-compose exec prometheus ping app
   ```

4. **Check dashboard file**:
   ```bash
   ls -la docker/grafana/dashboards/task-manager-enhanced.json
   ```

5. **Re-import dashboard**:
   - Grafana → Dashboards → Import
   - Upload `docker/grafana/dashboards/task-manager-enhanced.json`

---

## ✅ Success Indicators

You'll know it's working when:

1. **Service Health panel** shows "UP" (green)
2. **Request Rate** shows a number > 0
3. **Latency panels** show lines on the graph
4. **Error Rate** shows a percentage (even if 0%)
5. **Time series graphs** show data points

---

**Need more help?** Check the main documentation:
- [OBSERVABILITY.md](OBSERVABILITY.md) - Complete observability guide
- [QUICK_START_OBSERVABILITY_SECURITY.md](QUICK_START_OBSERVABILITY_SECURITY.md) - Quick start guide
