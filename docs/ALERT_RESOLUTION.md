# Alert Resolution Messages

## ✅ Yes, You Will Get Resolution Alerts!

When an alert recovers (e.g., service comes back online), you will receive a **resolution message** in Google Chat.

## How It Works

### Grafana Alert Rules

When you create an alert rule in Grafana:
- **Alert fires** → Message sent to Google Chat
- **Alert resolves** → Resolution message sent to Google Chat

The resolution message is **automatically enabled** by default in Grafana.

### Alertmanager (Prometheus Alerts)

In `alertmanager.yml`, we have:
```yaml
send_resolved: true
```

This means:
- ✅ Alert fires → Google Chat message
- ✅ Alert resolves → Google Chat resolution message

## Example Resolution Message

When service recovers, you'll see something like:

```
✅ Alert Resolved: ServiceDown

Service task-manager is back online
Resolved at: 2024-01-15 10:30:00
```

## Test Resolution Messages

### Test 1: Service Down → Recovery

```bash
# 1. Stop the service
docker-compose stop app

# 2. Wait 2+ minutes (alert fires)
sleep 130

# 3. Check Google Chat - you should see alert message

# 4. Restart the service
docker-compose start app

# 5. Wait ~30 seconds
sleep 30

# 6. Check Google Chat - you should see RESOLUTION message!
```

### Test 2: Using Test Script

```bash
./scripts/test-service-down.sh
```

This script:
1. Stops the app
2. Waits for alert to fire
3. Restarts the app
4. Shows you when resolution message should arrive

## Verify Resolution is Enabled

### In Grafana Alert Rule

1. Go to: http://localhost:3000/alerting/list
2. Click on your alert rule
3. Scroll to **Notifications** section
4. Make sure **Send on all alerts** is checked (default)
5. Resolution messages are sent automatically

### In Alertmanager

Check `docker/prometheus/alertmanager.yml`:
```yaml
receivers:
  - name: "google-chat"
    webhook_configs:
      - url: "YOUR_WEBHOOK_URL"
        send_resolved: true  # ← This enables resolution messages
```

## Troubleshooting

### Not Getting Resolution Messages?

1. **Check Grafana Alert Rule:**
   - Go to alert rule settings
   - Ensure notifications are enabled
   - Check contact point is Google Chat

2. **Check Alertmanager:**
   ```bash
   docker-compose logs alertmanager | grep -i resolved
   ```

3. **Verify Alert Actually Resolved:**
   - Go to: http://localhost:3000/alerting/list
   - Check if alert shows as "OK" (green)
   - If still "Firing" (red), it hasn't resolved yet

4. **Test Webhook Directly:**
   - Go to: http://localhost:3000/alerting/notifications/contact-points
   - Click on Google Chat
   - Click "Test" button
   - You should receive a test message

## Summary

✅ **Alert fires** → Google Chat message  
✅ **Alert resolves** → Google Chat resolution message  
✅ **Both are automatic** → No extra configuration needed

Just make sure:
- Alert rule has Google Chat as contact point
- `send_resolved: true` in Alertmanager (already configured)

