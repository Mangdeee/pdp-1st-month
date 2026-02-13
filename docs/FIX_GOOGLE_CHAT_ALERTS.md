# Fix: Google Chat Alerts Not Working

## Problem
Alert is firing in Prometheus but notifications are not being sent to Google Chat.

## Root Cause
1. ✅ **Fixed**: Alertmanager was crashing due to invalid YAML configuration (`method` field in wrong place)
2. ⚠️ **Issue**: Alertmanager needs to receive alerts from Prometheus and format them for Google Chat

## Solution Applied

### 1. Fixed Alertmanager Configuration
**File**: `docker/prometheus/alertmanager.yml`

**Removed invalid `method` field** from `http_config`:
```yaml
# BEFORE (broken):
http_config:
  method: POST  # ❌ Invalid field

# AFTER (fixed):
# http_config removed - webhook uses POST by default
```

### 2. Verified Components
- ✅ Alertmanager is running
- ✅ Prometheus is connected to Alertmanager
- ✅ Google Chat webhook URL is valid (tested successfully)
- ✅ Configuration loads without errors

## How to Test

### Step 1: Trigger the Alert Again
Since Alertmanager was down when the alert first fired, you need to trigger it again:

```bash
# Option 1: Run the latency test script
./scripts/test-latency.sh

# Option 2: Manually trigger slow requests
for i in {1..30}; do
    curl -s "http://localhost:8080/api/v1/test/slow?delay=600" > /dev/null
    sleep 0.5
done
```

### Step 2: Wait for Alert to Fire
- Alert duration: 1 minute (for testing)
- Wait ~1-2 minutes after generating slow requests

### Step 3: Check Alert Status
```bash
# Check Prometheus alerts
curl -s 'http://localhost:9090/api/v1/alerts' | \
  python3 -c "import sys, json; \
  data=json.load(sys.stdin); \
  alerts=[a for a in data.get('data',{}).get('alerts',[]) if a.get('state')=='firing']; \
  print(f'Firing alerts: {len(alerts)}'); \
  [print(f\"  {a.get('labels',{}).get('alertname')}\") for a in alerts]"

# Check Alertmanager
curl -s 'http://localhost:9093/api/v2/alerts' | python3 -m json.tool | head -30
```

### Step 4: Check Alertmanager Logs
```bash
docker-compose logs alertmanager | grep -i "notification\|webhook\|firing" | tail -20
```

### Step 5: Verify Google Chat
Check your Google Chat space for the notification message.

## Expected Google Chat Message Format

When the alert fires, you should receive a message like:

```
🚨 Alert Firing

HighP99Latency

High P99 latency in task-manager
P99 latency is 0.835s (threshold: 500ms) for the last 1 minute

Labels:
• severity: warning
• service: task-manager
• job: task-manager

Time: 2025-12-10 08:45:00 UTC
```

## Troubleshooting

### Alertmanager Not Receiving Alerts

1. **Check Prometheus → Alertmanager connection**:
   ```bash
   curl -s 'http://localhost:9090/api/v1/alertmanagers'
   ```
   Should show: `http://alertmanager:9093/api/v2/alerts`

2. **Check Alertmanager is running**:
   ```bash
   docker-compose ps alertmanager
   ```
   Status should be "Up"

3. **Check Alertmanager logs for errors**:
   ```bash
   docker-compose logs alertmanager | tail -30
   ```

### Webhook Not Sending

1. **Test webhook manually**:
   ```bash
   curl -X POST "https://chat.googleapis.com/v1/spaces/AAQAt3dXcjQ/messages?key=AIzaSyDdI0hCZtE6vySjMm-WEfRq3CPzqKqqsHI&token=nIRlvCIpM6r0Pvd0njbyVaJuq1-VTs6AopbRvrYnJOE" \
     -H "Content-Type: application/json" \
     -d '{"text": "Test from Alertmanager"}'
   ```

2. **Check Alertmanager webhook logs**:
   ```bash
   docker-compose logs alertmanager | grep -i "webhook\|error" | tail -20
   ```

### Alert Fires But No Notification

1. **Check routing**:
   - Alert has `severity: warning`
   - Route matches `severity: warning` → `google-chat-warning` receiver
   - Verify in: http://localhost:9093/#/status

2. **Check if alert is in Alertmanager**:
   ```bash
   curl -s 'http://localhost:9093/api/v2/alerts' | python3 -m json.tool
   ```

3. **Check notification status**:
   - Go to: http://localhost:9093/#/status
   - Look for notification attempts and errors

## Current Configuration

**Alert Route**:
- `severity: warning` → `google-chat-warning` receiver
- `severity: critical` → `google-chat-critical` receiver
- Default → `google-chat` receiver

**HighP99Latency Alert**:
- Severity: `warning`
- Should route to: `google-chat-warning`
- Webhook URL: Configured ✅

## Next Steps

1. **Trigger the alert again** (Alertmanager was down when it first fired)
2. **Wait 1-2 minutes** for alert to fire
3. **Check Google Chat** for notification
4. **If still not working**, check Alertmanager logs for webhook errors

## Verification Checklist

- [ ] Alertmanager is running (not restarting)
- [ ] Alertmanager config loads without errors
- [ ] Prometheus is connected to Alertmanager
- [ ] Alert is firing in Prometheus
- [ ] Alert appears in Alertmanager
- [ ] Webhook URL is valid (tested manually)
- [ ] Google Chat receives notification

---

**Last Updated**: 2025-12-10
**Status**: Alertmanager fixed, ready to test

