# Testing P95/P99 Latency Alert

This guide shows you how to test the HighP99Latency alert that fires when P99 latency exceeds 500ms for 5 minutes.

## Quick Test (Automated Script)

The easiest way to test the latency alert:

```bash
./scripts/test-latency.sh
```

This script will:

1. Generate baseline fast requests
2. Create slow requests (>500ms) for ~5 minutes
3. Check if the alert fires
4. Show you the current P99/P95 latency values

## Manual Testing Methods

### Method 1: Using the Test Script

```bash
# Make sure services are running
docker-compose up -d

# Run the test script
./scripts/test-latency.sh
```

The script will:

- Generate traffic with varying latencies
- Create slow requests to trigger the alert
- Show you metrics and alert status
- Provide links to view in Prometheus and Grafana

### Method 2: Manual Load Generation

Generate slow requests manually:

```bash
# Generate slow requests (600ms delay each)
for i in {1..100}; do
    # Create a task (this will be slow)
    curl -X POST http://localhost:8080/api/v1/tasks \
        -H "Content-Type: application/json" \
        -d "{\"title\": \"Slow Task $i\", \"description\": \"Testing\"}" &

    # Add artificial delay
    sleep 0.6  # 600ms > 500ms threshold

    # Also make some fast requests
    curl -s http://localhost:8080/health > /dev/null &

    sleep 1
done
```

### Method 3: Using Apache Bench (ab) with Delays

If you have `ab` installed:

```bash
# Install if needed (macOS)
brew install httpd

# Generate slow requests
ab -n 200 -c 10 -p /dev/null -T application/json \
   http://localhost:8080/api/v1/tasks
```

### Method 4: Simulate Database Slowdown

To create realistic slow requests, you can temporarily slow down the database:

```bash
# Connect to PostgreSQL
docker-compose exec postgres psql -U user -d taskdb

# Add a delay to queries (for testing only!)
-- This will make all queries slower
ALTER SYSTEM SET statement_timeout = '600ms';
SELECT pg_reload_conf();
```

**⚠️ Remember to reset after testing:**

```sql
ALTER SYSTEM RESET statement_timeout;
SELECT pg_reload_conf();
```

## Verify the Alert

### 1. Check Prometheus Alerts

Open: http://localhost:9090/alerts

Look for:

- **HighP99Latency** alert
- Status should be **FIRING** (red) if P99 > 500ms for 5 minutes
- Status will be **PENDING** (yellow) if condition is met but duration not reached

### 2. Check Alertmanager

Open: http://localhost:9093

You should see:

- Alert notifications sent to Google Chat (if configured)
- Alert details and status

### 3. Check Grafana Dashboard

Open: http://localhost:3000

Navigate to: **Task Manager - Comprehensive Monitoring** dashboard

Look for:

- **HTTP Request Duration - P50, P95, P99** panel
- P99 line should show values > 500ms
- **Error Rate** panel (if latency causes timeouts)

### 4. Check Google Chat

If you've configured Google Chat:

- You should receive a message when the alert fires
- Message will show: "High P99 latency in task-manager"
- Includes current P99 latency value

## Query Metrics Directly

### Check Current P99 Latency

```bash
curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'
```

Expected response:

```json
{
  "status": "success",
  "data": {
    "resultType": "vector",
    "result": [
      {
        "metric": { "job": "task-manager" },
        "value": [1234567890, "0.6"] // 0.6 seconds = 600ms
      }
    ]
  }
}
```

### Check P95 Latency

```bash
curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.95,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'
```

### Check Latency by Endpoint

```bash
curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,endpoint))'
```

This shows which endpoints are slowest.

### Check Alert Status via API

```bash
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -m json.tool | grep -A 10 "P99Latency"
```

## Understanding the Alert

### Alert Configuration

From `docker/prometheus/alerts.yml`:

```yaml
- alert: HighP99Latency
  expr: |
    histogram_quantile(0.99, 
      sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job)
    ) > 0.5
  for: 5m
  labels:
    severity: warning
    service: task-manager
```

**What this means:**

- **Condition**: P99 latency > 0.5 seconds (500ms)
- **Duration**: Must be true for 5 minutes continuously
- **Severity**: Warning (not critical)

### Why 5 Minutes?

The alert requires 5 minutes to:

- Avoid false positives from temporary spikes
- Ensure the issue is persistent
- Give you time to investigate before it becomes critical

## Troubleshooting

### Alert Not Firing

1. **Check if condition is met:**

   ```bash
   # Query P99 latency
   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'
   ```

   If value < 0.5, the condition isn't met.

2. **Check alert evaluation:**

   - Go to http://localhost:9090/alerts
   - Find "HighP99Latency"
   - Check if status is "PENDING" (condition met, waiting for duration)

3. **Check Prometheus is scraping:**

   ```bash
   curl http://localhost:9090/api/v1/targets
   ```

   Should show `task-manager` as "up"

4. **Check metrics are being collected:**
   ```bash
   curl http://localhost:8080/metrics | grep http_request_duration_seconds
   ```

### Alert Firing But No Notification

1. **Check Alertmanager:**

   - Go to http://localhost:9093
   - Check if alerts are being received

2. **Check Google Chat webhook:**

   - Verify webhook URL in `docker/prometheus/alertmanager.yml`
   - Test webhook manually:
     ```bash
     curl -X POST "YOUR_WEBHOOK_URL" \
       -H "Content-Type: application/json" \
       -d '{"text": "Test message"}'
     ```

3. **Check Alertmanager logs:**
   ```bash
   docker-compose logs alertmanager | grep -i error
   ```

### Metrics Not Showing

1. **Check application is running:**

   ```bash
   curl http://localhost:8080/health
   ```

2. **Check metrics endpoint:**

   ```bash
   curl http://localhost:8080/metrics
   ```

   Should show `http_request_duration_seconds_bucket` metrics

3. **Check Prometheus configuration:**
   - Verify `docker/prometheus/prometheus.yml` has correct scrape config
   - Check Prometheus targets: http://localhost:9090/targets

## Quick Test Checklist

- [ ] Services running (`docker-compose ps`)
- [ ] Application accessible (`curl http://localhost:8080/health`)
- [ ] Prometheus scraping (`curl http://localhost:9090/api/v1/targets`)
- [ ] Metrics endpoint working (`curl http://localhost:8080/metrics`)
- [ ] Run test script (`./scripts/test-latency.sh`)
- [ ] Check Prometheus alerts (http://localhost:9090/alerts)
- [ ] Check Alertmanager (http://localhost:9093)
- [ ] Verify Google Chat notification (if configured)
- [ ] Check Grafana dashboard (http://localhost:3000)

## Expected Results

When the alert fires, you should see:

1. **Prometheus:**

   - HighP99Latency alert status: **FIRING**
   - Alert value showing P99 latency in seconds

2. **Alertmanager:**

   - Alert received and routed
   - Notification sent to Google Chat

3. **Google Chat:**

   - Message: "High P99 latency in task-manager"
   - Description with current latency value
   - Timestamp

4. **Grafana Dashboard:**
   - P99 latency line above 500ms threshold
   - Visual indication in the graph

## Clean Up After Testing

After testing, you may want to:

1. **Stop generating slow requests**
2. **Wait for alert to resolve** (when P99 < 500ms for 5 minutes)
3. **Check resolution notification** in Google Chat (if `send_resolved: true`)

The alert will automatically resolve when conditions return to normal.
