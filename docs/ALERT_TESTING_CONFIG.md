# Alert Testing Configuration

## Changes Made for Easier Testing

### Alert Duration Reduced
**File**: `docker/prometheus/alerts.yml`

**Changed**:
- **Before**: `for: 5m` (5 minutes)
- **After**: `for: 1m` (1 minute) ⚠️ **For testing only**

**Why?**
- 5 minutes is too long for quick testing
- 1 minute allows faster feedback during development
- **Remember to change back to 5m for production!**

### Test Script Optimized
**File**: `scripts/test-latency.sh`

**Changed**:
- Reduced loop iterations from 300 to 120
- Updated messages to reflect 1-minute requirement
- Test now completes in ~2 minutes instead of ~5 minutes

---

## How to Test Now

### Quick Test (1-2 minutes)

```bash
./scripts/test-latency.sh
```

The script will:
1. Generate baseline requests (~10 seconds)
2. Generate slow requests for ~2 minutes
3. Alert should fire after 1 minute of slow requests ✅

### What to Expect

**Timeline**:
- 0:00 - Start generating slow requests
- 1:00 - Alert condition met (P99 > 500ms)
- 1:00 - Alert status changes to **FIRING** ✅
- 1:00+ - Alert notification sent (if configured)

**Alert Status**:
- **PENDING**: Condition met, waiting for duration
- **FIRING**: Condition met for full duration ✅

---

## Production Configuration

### Before Deploying to Production

**Change back to 5 minutes**:

```yaml
# docker/prometheus/alerts.yml
- alert: HighP99Latency
  expr: |
    histogram_quantile(0.99, 
      sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job)
    ) > 0.5
  for: 5m  # <-- Change back to 5m for production
  labels:
    severity: warning
    service: task-manager
  annotations:
    summary: "High P99 latency in {{ $labels.job }}"
    description: "P99 latency is {{ $value | humanize }}s (threshold: 500ms) for the last 5 minutes"
```

**Why 5 minutes for production?**
- Reduces false positives from temporary spikes
- Ensures the issue is persistent
- Gives time for auto-recovery

---

## Alternative: Keep 5 Minutes, Extend Test

If you prefer to keep the 5-minute duration, extend the test script:

### Option 1: Increase Loop Iterations

```bash
# In scripts/test-latency.sh
# Change: for i in {1..120}
# To:     for i in {1..600}  # 600 requests * 0.5s = 5+ minutes
```

### Option 2: Reduce Sleep Time

```bash
# In scripts/test-latency.sh
# Change: sleep 0.5
# To:     sleep 0.1  # Faster requests, more in same time
```

### Option 3: Continuous Slow Requests

```bash
# Run this in a separate terminal
while true; do
    curl -s "http://localhost:8080/api/v1/test/slow?delay=600" > /dev/null
    sleep 0.5
done
```

---

## Testing Checklist

- [ ] Prometheus restarted (to load new alert config)
- [ ] Alert duration is 1m (for testing)
- [ ] Run test script: `./scripts/test-latency.sh`
- [ ] Wait 1-2 minutes
- [ ] Check alert status: http://localhost:9090/alerts
- [ ] Verify alert fires (status: FIRING)
- [ ] Check Alertmanager: http://localhost:9093
- [ ] Verify notification sent (Google Chat, if configured)
- [ ] **Change back to 5m before production!**

---

## Current Configuration Summary

| Setting | Testing Value | Production Value |
|---------|--------------|------------------|
| Alert Duration | 1 minute | 5 minutes |
| Test Duration | ~2 minutes | ~5+ minutes |
| Loop Iterations | 120 | 300-600 |
| Sleep Between Requests | 0.5s | 0.5s |

---

## Quick Commands

### Check Alert Configuration
```bash
curl -s 'http://localhost:9090/api/v1/rules' | \
  python3 -c "import sys, json; \
  data=json.load(sys.stdin); \
  rules=[r for g in data.get('data',{}).get('groups',[]) for r in g.get('rules',[]) if r.get('name')=='HighP99Latency']; \
  print(f\"Duration: {rules[0].get('duration', 'N/A')}s\") if rules else print('Not found')"
```

### Check Current P99
```bash
curl -s 'http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket[5m]))by(le,job))' | \
  python3 -c "import sys, json; \
  data=json.load(sys.stdin); \
  result=data.get('data',{}).get('result',[{}])[0]; \
  print(f\"P99: {float(result.get('value',[None,'0'])[1])*1000:.0f}ms\")"
```

### Check Alert Status
```bash
curl -s 'http://localhost:9090/api/v1/alerts' | \
  python3 -c "import sys, json; \
  data=json.load(sys.stdin); \
  alerts=[a for a in data.get('data',{}).get('alerts',[]) if 'P99' in a.get('labels',{}).get('alertname','')]; \
  [print(f\"{a.get('labels',{}).get('alertname')}: {a.get('state')}\") for a in alerts]"
```

---

**Last Updated**: 2025-12-10

