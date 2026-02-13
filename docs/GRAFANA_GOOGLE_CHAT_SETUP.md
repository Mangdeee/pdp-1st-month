# Grafana Google Chat Alerts Setup

## Quick Setup (5 minutes)

### Step 1: Create Alert Rule in Grafana

1. Go to **Alerting** → **Alert rules** (http://localhost:3000/alerting/list)
2. Click **New alert rule**
3. Fill in:

   **Rule name**: `ServiceDown`

   **Folder**: General (or create new)

   **Evaluation group**: Default

   **Query A**:

   - Data source: `Prometheus`
   - Query: `up{job="task-manager"}`
   - Operation: `Is below`
   - Threshold: `1`
   - For: `2m`

4. Click **Add annotation**:
   - **Summary**: `Service {{ $labels.job }} is down`
   - **Description**: `Service has been down for more than 2 minutes`
5. Scroll down to **Contact point**
   - Select: **Google Chat**
6. Click **Save and exit**

### Step 2: Create More Alert Rules

Repeat for other alerts:

#### High Error Rate Alert

- **Name**: `HighErrorRate`
- **Query**: `(sum(rate(http_requests_total{job="task-manager",status=~"5.."}[5m])) / sum(rate(http_requests_total{job="task-manager"}[5m]))) * 100`
- **Condition**: `Is above` `5`
- **For**: `5m`
- **Contact point**: Google Chat

#### High P99 Latency Alert

- **Name**: `HighP99Latency`
- **Query**: `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket{job="task-manager"}[5m])) by (le))`
- **Condition**: `Is above` `0.5`
- **For**: `5m`
- **Contact point**: Google Chat

### Step 3: Test the Alert

```bash
./scripts/test-service-down.sh
```

You should receive a message in Google Chat!

## Alternative: Use Notification Policies

Instead of setting contact point per rule, use notification policies:

1. Go to **Alerting** → **Notification policies** (http://localhost:3000/alerting/notifications)
2. Click **New notification policy**
3. Configure:
   - **Contact point**: Google Chat
   - **Matching labels**:
     - `severity` = `critical` (for critical alerts)
     - Or leave empty for all alerts
4. Click **Save**

Now all alerts will go to Google Chat!

## Quick Reference

**Create Alert Rule**: http://localhost:3000/alerting/list → New alert rule

**Notification Policies**: http://localhost:3000/alerting/notifications

**Contact Points**: http://localhost:3000/alerting/notifications/contact-points
