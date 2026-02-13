# Google Chat Webhook Setup for Alertmanager

## Current Configuration

Alertmanager is now configured to send alerts to Google Chat via webhook.

## How It Works

1. **Prometheus** evaluates alert rules
2. When an alert fires, **Prometheus** sends it to **Alertmanager**
3. **Alertmanager** formats the alert and sends it to Google Chat webhook
4. You receive a message in your Google Chat space

## Test the Setup

### Quick Test

```bash
./scripts/test-google-chat-alert.sh
```

This will:

- Stop your app
- Wait for alert to fire
- Send message to Google Chat
- Restart app
- Send resolution message

### Manual Test

```bash
# Stop app
docker-compose stop app

# Wait 2+ minutes
sleep 130

# Check Google Chat - you should see a message
# Then restart
docker-compose start app
```

## Message Format

Alertmanager sends alerts in JSON format. Google Chat will display:

- Alert name
- Alert description
- Severity
- Timestamp

## Troubleshooting

### No Messages in Google Chat

1. **Check Alertmanager logs:**

   ```bash
   docker-compose logs alertmanager | grep -i webhook
   ```

2. **Verify webhook URL is correct:**

   - Check the URL in `docker/prometheus/alertmanager.yml`
   - Make sure it's the full webhook URL from Google Chat

3. **Test webhook manually:**

   ```bash
   curl -X POST "https://chat.googleapis.com/v1/spaces/AAQAt3dXcjQ/messages?key=AIzaSyDdI0hCZtE6vySjMm-WEfRq3CPzqKqqsHI&token=nIRlvCIpM6r0Pvd0njbyVaJuq1-VTs6AopbRvrYnJOE" \
     -H "Content-Type: application/json" \
     -d '{"text": "Test message from Alertmanager"}'
   ```

4. **Check if alerts are firing:**
   ```bash
   ./scripts/check-alerts.sh
   ```

### Webhook Returns Error

- Check webhook URL is still valid
- Google Chat webhooks can expire - regenerate if needed
- Check Alertmanager logs for specific error messages

## Alternative: Use Grafana Alerting

If Alertmanager webhooks don't work well, you can use Grafana's built-in alerting which has better Google Chat integration:

1. Go to http://localhost:3000/alerting/list
2. Create alert rules
3. Set contact point to "Google Chat" (already configured)

This is often easier and more reliable.

## Current Status

✅ Alertmanager configured with Google Chat webhook
✅ All alerts route to Google Chat
✅ Critical and warning alerts go to same webhook (can be separated if needed)

## Next Steps

1. Test with: `./scripts/test-google-chat-alert.sh`
2. Check Google Chat for messages
3. If messages don't appear, check Alertmanager logs
4. Consider using Grafana alerting as alternative
