# Adding P95/P99 Latency Panel to Dashboard

Since the P95/P99 panel is missing, here's how to add it manually:

## Steps:

1. **Open your dashboard** in Grafana

2. **Click "Add" button** (top-right) → **"Visualization"**

3. **Configure the panel**:

   **Data source**: Prometheus

   **Query A - P95**:
   ```
   histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))
   ```
   Legend: `P95 {{endpoint}}`

   **Add Query B - P99**:
   Click "+ Query" button
   ```
   histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))
   ```
   Legend: `P99 {{endpoint}}`

4. **Panel settings** (right sidebar):
   - Title: `Request Duration (P95/P99)`
   - Visualization type: **Time series**
   - Unit: **seconds (s)** or **milliseconds (ms)**

5. **Click "Apply"** (top-right)

6. **Save dashboard** (top-right) → Click save icon

## Expected Result:
You should see two lines:
- Green line: P95 latency (~60-80ms)
- Blue line: P99 latency (~80-100ms)

## Alternative: Import Complete Dashboard

If manual adding is difficult, use the pre-configured dashboard:

1. Click **Dashboards** → **Browse**
2. Try these dashboards:
   - "Task Manager - Enhanced Observability Dashboard"
   - "Task Manager - Comprehensive"
   - "Task Manager - Simple Monitoring"

3. Each has P95/P99 panels pre-configured
