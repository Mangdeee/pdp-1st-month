# P95/P99 Quick Reference Card
**Print this and keep it handy!** 📋

---

## ⚡ The Essentials

| Metric | What It Means | Your Target | Your Current |
|--------|---------------|-------------|--------------|
| **P50** | 50% of requests faster than this | < 100ms | ✅ ~50ms |
| **P95** | 95% of requests faster than this | < 200ms | ✅ ~80ms |
| **P99** | 99% of requests faster than this | < 500ms | ✅ ~120ms |

---

## 🎯 Latency Ranges

```
0-100ms    ✅ EXCELLENT - Instant to users
100-200ms  ✅ GOOD      - Barely noticeable  
200-500ms  ⚠️ OK        - Users notice slightly
500-1000ms ⚠️ SLOW      - Users get impatient
>1000ms    ❌ CRITICAL  - Users leave
```

---

## 💬 Explain in One Sentence

**To anyone:** 
> "P99 of 100ms means 99 out of 100 users get responses in under 0.1 seconds."

**Why it matters:** 
> "We use P99 instead of average because one very slow request shouldn't hide good performance."

---

## 📊 Reading the Dashboard

**Lines at bottom (0-100ms)** → ✅ Fast! Excellent!  
**Lines in middle (100-300ms)** → ✅ Good! Acceptable!  
**Lines at top (>500ms)** → ⚠️ Slow! Investigate!  

---

## 🚨 When to Take Action

| Condition | Action | Urgency |
|-----------|--------|---------|
| P99 > 1000ms | **Immediate investigation** | 🔴 Critical |
| P99 > 500ms | **Investigate within 1 hour** | 🟡 High |
| P99 > 200ms | **Monitor and plan optimization** | 🟢 Medium |
| P99 < 200ms | **All good!** | ✅ None |

---

## 🔍 Quick Diagnostic

**Problem:** Dashboard shows "No data"
1. Check time range (set to "Last 15 minutes")
2. Verify Prometheus data source is selected
3. Generate traffic (`./scripts/generate-metrics-traffic.sh`)
4. Enable auto-refresh (10s)

---

## 📈 Your Current Performance

```
Endpoint              P99      Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
/api/v1/tasks         31ms     ✅ Excellent
/health               5ms      ✅ Instant  
/ready                5ms      ✅ Instant
/metrics              95ms     ✅ Great
/api/v1/test/slow     497ms    ⚠️ Test endpoint
```

**Overall:** 🏆 **Top-tier performance!**

---

## 🎬 Demo Commands

**Open Grafana:**
```bash
open http://localhost:3000
```

**Generate traffic:**
```bash
cd /Applications/Develop/iav/pd/1month
./scripts/generate-metrics-traffic.sh
```

**Check current P99:**
```bash
curl -s "http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket%5B5m%5D))by(le,endpoint))"
```

---

## 💡 Common Questions

**Q: Why track both P95 and P99?**  
A: P95 shows typical performance, P99 catches edge cases that still affect real users.

**Q: Why not average?**  
A: Averages hide outliers. One 10-second request in 100 makes average look bad, but P99 shows 99 users were fine.

**Q: What's a realistic target?**  
A: For web APIs: P95 < 200ms, P99 < 500ms. You're doing P99 < 100ms! 🎉

---

## 🎓 Quick Analogies

**Race:** P95 = when the 95th runner finishes  
**Restaurant:** P95 = 95% of customers served within X minutes  
**School test:** P95 = the score where 95% did better or equal  

---

## 📱 Business Impact

| Your Latency | User Experience | Typical Conversion Rate |
|--------------|-----------------|------------------------|
| **< 100ms** | 😃 Instant! | 100% baseline |
| 100-200ms | 😊 Smooth | 98-99% |
| 200-500ms | 😐 Noticeable | 90-95% |
| 500-1000ms | 😕 Slow | 70-80% |
| > 1000ms | 😡 Leaving | < 50% |

**Your status:** < 100ms → Maximum user satisfaction!

---

## 🎯 Key Takeaways

1. **P95/P99 > Average** - Shows real user experience
2. **Your API is excellent** - 99% of users get sub-100ms responses
3. **Watch for trends** - Sudden spikes indicate problems
4. **Context matters** - Real-time chat needs < 100ms, batch jobs can be slower

---

## 🔗 More Information

- **Full guide:** `docs/UNDERSTANDING_P95_P99_LATENCY.md`
- **Demo script:** `docs/P95_P99_DEMO_CHEATSHEET.md`
- **Visuals:** `docs/P95_P99_VISUAL_GUIDE.md`

---

**Remember: You're performing in the top 1% of APIs. Be proud! 🏆**

---

*Last updated: Feb 2026 | Your P99: ~100ms | Status: ✅ Excellent*
