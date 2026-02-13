# Google Chat Alerts Setup

## Option 1: Using Grafana Alerting (Recommended)

Since you've already set up Google Chat in Grafana's contact points, you can use Grafana's built-in alerting system.

### Step 1: Create Alert Rules in Grafana

1. Go to **Alerting** → **Alert rules** (http://localhost:3000/alerting/list)
2. Click **New alert rule**
3. Configure:
   - **Name**: ServiceDown Alert
   - **Folder**: General (or create new)
   - **Evaluation group**: Default
   - **Condition**:
     - Query A: `up{job="task-manager"}`
     - IS BELOW: `1`
     - FOR: `2m`
4. Click **Add annotation**:
   - **Summary**: `Service {{ $labels.job }} is down`
   - **Description**: `Service has been down for more than 2 minutes`
5. Click **Save and exit**

### Step 2: Configure Notification Policy

1. Go to **Alerting** → **Notification policies** (http://localhost:3000/alerting/notifications)
2. Click **New notification policy**
3. Configure:
   - **Contact point**: Select "Google Chat"
   - **Matching labels**:
     - Add label: `severity` = `critical`
4. Click **Save**

### Step 3: Test the Alert

```bash
# Stop the app to trigger alert
docker-compose stop app
sleep 130  # Wait 2+ minutes
# Check Google Chat for the alert
docker-compose start app
```

## Option 2: Using Alertmanager with Google Chat

If you prefer to use Prometheus Alertmanager with Google Chat webhook:

### Step 1: Get Google Chat Webhook URL

1. Go to your Google Chat space
2. Click the space name → **Apps and integrations**
3. Search for "Incoming Webhook"
4. Click **Configure** → **Add**
5. Copy the webhook URL

### Step 2: Update Alertmanager Config

Edit `docker/prometheus/alertmanager.yml`:

```yaml
receivers:
  - name: "google-chat-critical"
    webhook_configs:
      - url: "YOUR_GOOGLE_CHAT_WEBHOOK_URL"
        http_config:
          bearer_token: "" # If needed
        send_resolved: true
```

### Step 3: Update Route

```yaml
route:
  receiver: "google-chat-critical"
  routes:
    - match:
        severity: critical
      receiver: "google-chat-critical"
    - match:
        severity: warning
      receiver: "google-chat-critical"
```

## Quick Setup Guide

### For Grafana Alerting (Easiest)

1. **Create Alert Rule:**

   - Go to: http://localhost:3000/alerting/list
   - Click "New alert rule"
   - Use query: `up{job="task-manager"} < 1`
   - Set duration: 2m

2. **Link to Google Chat:**

   - In the alert rule, set **Contact point** to "Google Chat"
   - Or configure in Notification policies

3. **Test:**
   ```bash
   ./scripts/test-service-down.sh
   ```

## Testing

After setup, test with:

```bash
./scripts/test-service-down.sh
```

You should receive a message in your Google Chat space when the alert fires.
