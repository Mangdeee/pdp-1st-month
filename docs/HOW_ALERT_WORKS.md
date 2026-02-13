# How the P99 Latency Alert Works - Code Walkthrough

This document explains how the HighP99Latency alert works by tracing through the actual code.

## Overview: The Complete Flow

```
HTTP Request → Metrics Middleware → Prometheus Scraping → Alert Evaluation → Alertmanager → Google Chat
```

---

## Step 1: Metrics Collection (Application Code)

### Location: `internal/metrics/metrics.go`

### 1.1 Define the Histogram Metric

```23:30:internal/metrics/metrics.go
	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)
```

**What this does:**
- Creates a **Histogram** metric called `http_request_duration_seconds`
- Histograms are perfect for measuring latency because they automatically create "buckets" (ranges) of values
- Labels: `method` (GET, POST, etc.) and `endpoint` (the URL path)
- Uses default buckets: `[0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]` seconds

**Why Histogram?**
- Histograms automatically count how many requests fall into each time bucket
- Example: 10 requests in `le="0.5"` bucket means 10 requests took ≤500ms
- This allows calculating percentiles (P50, P95, P99) later

### 1.2 Middleware Records Request Duration

```79:96:internal/metrics/metrics.go
// MetricsMiddleware records HTTP request metrics
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		c.Next()

		duration := time.Since(start).Seconds()
		status := c.Writer.Status()
		method := c.Request.Method

		httpRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}
```

**Step-by-step execution:**

1. **Before request** (`start := time.Now()`):
   - Records the start time when request enters middleware

2. **During request** (`c.Next()`):
   - Passes control to the actual handler
   - Request is processed (e.g., database query, business logic)

3. **After request** (`duration := time.Since(start).Seconds()`):
   - Calculates how long the request took in seconds
   - Example: 600ms = 0.6 seconds

4. **Record metric** (`httpRequestDuration.WithLabelValues(method, path).Observe(duration)`):
   - Adds the duration to the histogram
   - Automatically increments the appropriate bucket(s)
   - Example: 0.6s request increments buckets: `le="1"`, `le="2.5"`, `le="5"`, etc.

**Example:**
- Request to `/api/v1/test/slow?delay=600` takes 0.6 seconds
- Middleware records: `http_request_duration_seconds{method="GET", endpoint="/api/v1/test/slow"} = 0.6`
- Histogram buckets updated:
  - `http_request_duration_seconds_bucket{le="0.5"}` = 0 (0.6 > 0.5)
  - `http_request_duration_seconds_bucket{le="1"}` = 1 (0.6 ≤ 1) ✅
  - `http_request_duration_seconds_bucket{le="2.5"}` = 1 (0.6 ≤ 2.5) ✅

### 1.3 Middleware Registration

```75:75:cmd/server/main.go
	router.Use(metrics.MetricsMiddleware())
```

**What this does:**
- Registers the middleware for ALL HTTP requests
- Every request automatically gets its duration measured
- No code changes needed in handlers

---

## Step 2: Metrics Exposure (Prometheus Endpoint)

### Location: `internal/metrics/metrics.go` + `internal/api/routes.go`

```99:105:internal/metrics/metrics.go
// MetricsHandler returns the Prometheus metrics endpoint handler
func MetricsHandler() gin.HandlerFunc {
	handler := promhttp.Handler()
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}
```

```15:15:internal/api/routes.go
	router.GET("/metrics", metrics.MetricsHandler())
```

**What this does:**
- Exposes metrics at `http://localhost:8080/metrics`
- Prometheus can scrape this endpoint to collect metrics
- Returns metrics in Prometheus format (text-based)

**Example output:**
```
# HELP http_request_duration_seconds HTTP request duration in seconds
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{endpoint="/api/v1/test/slow",method="GET",le="0.5"} 0
http_request_duration_seconds_bucket{endpoint="/api/v1/test/slow",method="GET",le="1"} 62
http_request_duration_seconds_bucket{endpoint="/api/v1/test/slow",method="GET",le="2.5"} 62
http_request_duration_seconds_sum{endpoint="/api/v1/test/slow",method="GET"} 36.9
http_request_duration_seconds_count{endpoint="/api/v1/test/slow",method="GET"} 62
```

---

## Step 3: Prometheus Scraping

### Location: `docker/prometheus/prometheus.yml`

```25:32:docker/prometheus/prometheus.yml
  # Scrape the task-manager application
  - job_name: 'task-manager'
    metrics_path: '/metrics'
    static_configs:
      - targets: ['app:8080']
        labels:
          service: 'task-manager'
          environment: 'production'
```

**What this does:**
- Prometheus scrapes `http://app:8080/metrics` every 15 seconds (from `scrape_interval: 15s`)
- Collects all histogram bucket values
- Stores them in Prometheus time-series database
- Adds labels: `job="task-manager"`, `service="task-manager"`, `environment="production"`

**Timeline:**
- T+0s: Request takes 0.6s → metric recorded
- T+15s: Prometheus scrapes → metric stored
- T+30s: Prometheus scrapes again → more data points
- T+45s: Prometheus scrapes again → even more data

---

## Step 4: Alert Rule Evaluation

### Location: `docker/prometheus/alerts.yml`

```21:33:docker/prometheus/alerts.yml
      # High P99 Latency Alert
      - alert: HighP99Latency
        expr: |
          histogram_quantile(0.99, 
            sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job)
          ) > 0.5
        for: 1m  # Reduced to 1 minute for easier testing (change back to 5m for production)
        labels:
          severity: warning
          service: task-manager
        annotations:
          summary: "High P99 latency in {{ $labels.job }}"
          description: "P99 latency is {{ $value | humanize }}s (threshold: 500ms) for the last 1 minute"
```

### 4.1 Breaking Down the Alert Expression

**Query:**
```promql
histogram_quantile(0.99, 
  sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job)
) > 0.5
```

**Step-by-step evaluation:**

1. **`http_request_duration_seconds_bucket[5m]`**:
   - Gets all histogram bucket values from the last 5 minutes
   - Example data:
     ```
     {le="0.5", job="task-manager"} = 10
     {le="1", job="task-manager"} = 50
     {le="2.5", job="task-manager"} = 50
     ```

2. **`rate(...[5m])`**:
   - Calculates the **rate of change** per second
   - Converts cumulative counts to "requests per second in each bucket"
   - Example: 50 requests in 5 minutes = 0.167 req/s

3. **`sum(...) by (le, job)`**:
   - Sums up rates across all endpoints/methods
   - Groups by `le` (bucket) and `job` (task-manager)
   - Result: One rate per bucket per job

4. **`histogram_quantile(0.99, ...)`**:
   - Calculates the **99th percentile** from the histogram
   - Finds the value where 99% of requests are faster
   - Example: If P99 = 0.835, then 99% of requests take ≤835ms

5. **`> 0.5`**:
   - Checks if P99 latency > 0.5 seconds (500ms)
   - If TRUE → alert condition met

### 4.2 Alert State Machine

**States:**
- **INACTIVE**: Condition is FALSE (P99 ≤ 500ms)
- **PENDING**: Condition is TRUE, but duration not met yet
- **FIRING**: Condition is TRUE for full duration (1 minute)

**Timeline Example:**
```
T+0:00 - P99 = 400ms → INACTIVE
T+0:30 - P99 = 600ms → PENDING (condition TRUE, but only 30s)
T+1:00 - P99 = 600ms → FIRING ✅ (condition TRUE for 1 minute)
```

### 4.3 Alert Labels and Annotations

**Labels** (added to alert):
- `severity: warning`
- `service: task-manager`
- `alertname: HighP99Latency`
- `job: task-manager` (from Prometheus)

**Annotations** (used in notifications):
- `summary: "High P99 latency in task-manager"`
- `description: "P99 latency is 0.835s (threshold: 500ms) for the last 1 minute"`

---

## Step 5: Prometheus → Alertmanager

### Location: `docker/prometheus/prometheus.yml`

```8:13:docker/prometheus/prometheus.yml
# Alertmanager configuration
alerting:
  alertmanagers:
    - static_configs:
        - targets:
            - 'alertmanager:9093'
```

**What this does:**
- When alert state changes to **FIRING**, Prometheus sends it to Alertmanager
- Uses HTTP POST to `http://alertmanager:9093/api/v2/alerts`
- Sends alert with all labels and annotations

**Alert payload example:**
```json
{
  "labels": {
    "alertname": "HighP99Latency",
    "severity": "warning",
    "service": "task-manager",
    "job": "task-manager"
  },
  "annotations": {
    "summary": "High P99 latency in task-manager",
    "description": "P99 latency is 0.835s (threshold: 500ms) for the last 1 minute"
  },
  "startsAt": "2025-12-10T08:45:00Z",
  "status": {
    "state": "firing"
  }
}
```

---

## Step 6: Alertmanager Routing

### Location: `docker/prometheus/alertmanager.yml`

```7:21:docker/prometheus/alertmanager.yml
# Route tree for alerts
route:
  group_by: ["alertname", "cluster", "service"]
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 12h
  receiver: "google-chat"
  routes:
    - match:
        severity: critical
      receiver: "google-chat-critical"
      continue: true
    - match:
        severity: warning
      receiver: "google-chat-warning"
```

**Routing logic:**

1. **Check routes in order:**
   - First route: `severity: critical` → `google-chat-critical` ❌ (doesn't match)
   - Second route: `severity: warning` → `google-chat-warning` ✅ **MATCHES!**

2. **Grouping:**
   - Groups alerts by `alertname`, `cluster`, `service`
   - Waits 10 seconds (`group_wait`) to batch multiple alerts
   - Prevents spam if multiple alerts fire at once

3. **Receiver selection:**
   - Alert has `severity: warning`
   - Routes to `google-chat-warning` receiver

---

## Step 7: Google Chat Notification

### Location: `docker/prometheus/alertmanager.yml`

```45:51:docker/prometheus/alertmanager.yml
  - name: "google-chat-warning"
    webhook_configs:
      - url: "https://chat.googleapis.com/v1/spaces/AAQAt3dXcjQ/messages?key=AIzaSyDdI0hCZtE6vySjMm-WEfRq3CPzqKqqsHI&token=nIRlvCIpM6r0Pvd0njbyVaJuq1-VTs6AopbRvrYnJOE"
        send_resolved: true
        max_alerts: 0
        http_config:
          follow_redirects: true
```

**What this does:**

1. **HTTP POST to Google Chat webhook:**
   - Sends alert data to Google Chat API
   - Format: JSON payload with alert information

2. **Message format:**
   ```json
   {
     "text": "🚨 Alert Firing\n\nHighP99Latency\n\nHigh P99 latency in task-manager\nP99 latency is 0.835s (threshold: 500ms) for the last 1 minute\n\nLabels:\n• severity: warning\n• service: task-manager\n• job: task-manager\n\nTime: 2025-12-10 08:45:00 UTC"
   }
   ```

3. **`send_resolved: true`:**
   - When alert resolves (P99 < 500ms), sends a resolution message
   - Example: "✅ Alert Resolved: HighP99Latency"

---

## Complete Flow Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│ 1. HTTP Request Arrives                                         │
│    GET /api/v1/test/slow?delay=600                              │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 2. MetricsMiddleware (internal/metrics/metrics.go:80)            │
│    start := time.Now()                                           │
│    c.Next()  // Process request (takes 600ms)                    │
│    duration := time.Since(start).Seconds()  // 0.6 seconds      │
│    httpRequestDuration.Observe(0.6)  // Record in histogram     │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 3. Metrics Exposed at /metrics                                  │
│    http_request_duration_seconds_bucket{le="1"} = 1            │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 4. Prometheus Scrapes (every 15s)                               │
│    GET http://app:8080/metrics                                  │
│    Stores: http_request_duration_seconds_bucket{job="task-...}  │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 5. Alert Rule Evaluates (every 15s)                             │
│    histogram_quantile(0.99, ...) > 0.5                          │
│    Result: 0.835 > 0.5 → TRUE                                   │
│    State: PENDING → FIRING (after 1 minute)                      │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 6. Prometheus Sends to Alertmanager                             │
│    POST http://alertmanager:9093/api/v2/alerts                 │
│    Payload: {labels: {severity: warning}, ...}                  │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 7. Alertmanager Routes                                          │
│    Match: severity=warning → google-chat-warning receiver       │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 8. Alertmanager Sends to Google Chat                           │
│    POST https://chat.googleapis.com/v1/spaces/.../messages      │
│    Message: "🚨 Alert Firing: HighP99Latency..."                │
└────────────────────┬────────────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│ 9. You Receive Notification in Google Chat! ✅                   │
└─────────────────────────────────────────────────────────────────┘
```

---

## Key Concepts Explained

### Why Histogram?

Histograms automatically create buckets:
- `le="0.5"`: Requests ≤ 500ms
- `le="1"`: Requests ≤ 1000ms
- `le="2.5"`: Requests ≤ 2500ms

This allows calculating percentiles without storing every single request time.

### Why P99?

- **P50 (Median)**: Half of requests are faster
- **P95**: 95% of requests are faster
- **P99**: 99% of requests are faster (catches worst 1%)

P99 shows the "worst case" for most users, which is important for SLOs.

### Why `rate()`?

`rate()` converts cumulative counts to per-second rates:
- Without `rate()`: "50 requests total" (doesn't account for time)
- With `rate()`: "0.167 requests/second" (normalized)

This makes the metric independent of time window.

### Why `histogram_quantile()`?

Takes histogram buckets and calculates the percentile:
- Input: Bucket counts `[le="0.5": 10, le="1": 50, le="2.5": 50]`
- Output: P99 = 0.835 seconds

Uses linear interpolation between buckets.

---

## Code Locations Summary

| Component | File | Key Function/Config |
|-----------|------|---------------------|
| Metrics Collection | `internal/metrics/metrics.go` | `MetricsMiddleware()` |
| Metrics Registration | `cmd/server/main.go` | `router.Use(metrics.MetricsMiddleware())` |
| Metrics Endpoint | `internal/api/routes.go` | `router.GET("/metrics", ...)` |
| Prometheus Config | `docker/prometheus/prometheus.yml` | Scrape config + Alertmanager target |
| Alert Rule | `docker/prometheus/alerts.yml` | `HighP99Latency` alert definition |
| Alertmanager Config | `docker/prometheus/alertmanager.yml` | Routing + Google Chat webhook |

---

## Testing the Flow

1. **Generate slow request:**
   ```bash
   curl "http://localhost:8080/api/v1/test/slow?delay=600"
   ```

2. **Check metrics:**
   ```bash
   curl http://localhost:8080/metrics | grep http_request_duration_seconds
   ```

3. **Check Prometheus:**
   ```bash
   curl 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))'
   ```

4. **Check alert:**
   ```bash
   curl http://localhost:9090/api/v1/alerts | grep HighP99Latency
   ```

5. **Check Alertmanager:**
   ```bash
   curl http://localhost:9093/api/v2/alerts
   ```

6. **Check Google Chat:**
   - Look for notification message!

---

**Last Updated**: 2025-12-10

