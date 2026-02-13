# Activate Google Chat Contact Point

## Problem
Google Chat contact point shows as "Unused" in Grafana.

## Solution: Create Alert Rules in Grafana

You need to create alert rules that use the Google Chat contact point.

## Step-by-Step: Create Your First Alert

### Step 1: Create ServiceDown Alert

1. Go to **Alerting** → **Alert rules** (http://localhost:3000/alerting/list)
2. Click **New alert rule**
3. Fill in:

   **Rule name**: `ServiceDown`
   
   **Folder**: General (or create new folder)
   
   **Evaluation group**: Default
   
   **Data source**: `Prometheus`
   
   **Query A**:
   ```
   up{job="task-manager"}
   ```
   
   **Operation**: `Is below`
   
   **Threshold**: `1`
   
   **For**: `2m`
   
4. Scroll down to **Notifications**
   - **Contact point**: Select **Google Chat**
   
5. Click **Save and exit**

### Step 2: Create More Alerts

Repeat for other important alerts:

#### High Error Rate
- **Name**: `HighErrorRate`
- **Query**: `(sum(rate(http_requests_total{job="task-manager",status=~"5.."}[5m])) / sum(rate(http_requests_total{job="task-manager"}[5m]))) * 100`
- **Operation**: `Is above`
- **Threshold**: `5`
- **For**: `5m`
- **Contact point**: Google Chat

#### High P99 Latency
- **Name**: `HighP99Latency`
- **Query**: `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket{job="task-manager"}[5m])) by (le))`
- **Operation**: `Is above`
- **Threshold**: `0.5`
- **For**: `5m`
- **Contact point**: Google Chat

## Alternative: Use Notification Policies

Instead of setting contact point per rule:

1. Go to **Alerting** → **Notification policies** (http://localhost:3000/alerting/notifications)
2. Click **New notification policy** (or edit default)
3. Set:
   - **Contact point**: `Google Chat`
   - **Matching labels**: Leave empty (for all alerts)
4. Click **Save**

Now ALL alert rules will use Google Chat automatically!

## Quick Test

After creating an alert rule:

```bash
# Stop app to trigger ServiceDown alert
docker-compose stop app
sleep 130  # Wait 2+ minutes
# Check Google Chat - you should see message!
docker-compose start app
```

## Verify It's Working

1. Go to **Alerting** → **Contact points** (http://localhost:3000/alerting/notifications/contact-points)
2. Click on **Google Chat**
3. Should show: **"Used by X notification policies"** or **"Used by X alert rules"**

## Troubleshooting

### Still Shows "Unused"

1. **Check if you created alert rules:**
   - Go to http://localhost:3000/alerting/list
   - You should see your alert rules

2. **Check notification policies:**
   - Go to http://localhost:3000/alerting/notifications
   - Make sure Google Chat is selected

3. **Verify contact point is configured:**
   - Go to http://localhost:3000/alerting/notifications/contact-points
   - Click "Google Chat" → "Test" to verify it works

