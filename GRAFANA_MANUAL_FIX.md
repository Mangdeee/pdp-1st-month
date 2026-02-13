# Manual Grafana Data Source Fix

## The Problem
The dashboard panels are configured with a data source UID (`"uid": "prometheus"`) that doesn't match the actual Prometheus data source in Grafana.

## Quick Fix (2 minutes):

### Step 1: Check Data Source
1. In Grafana, click **⚙️ Configuration** (gear icon) → **Data Sources**
2. You should see **"Prometheus"** listed
3. Click on it
4. **Note the UID** at the bottom or in the URL
5. Click **"Save & Test"** → Should show ✅ "Data source is working"

### Step 2: Fix Each Panel
For EACH panel showing "No data":

1. **Click the panel title** (e.g., "HTTP Request Rate")
2. Click **"Edit"** from the dropdown menu
3. At the top of the query editor, find the **"Data source"** dropdown
4. Click it and **select "Prometheus"** from the list
5. The query should immediately show data
6. Click **"Apply"** (top-right)
7. Repeat for all panels

### Step 3: Save Dashboard
1. Click **💾 Save dashboard** (top-right)
2. Add a note: "Fixed data source"
3. Click **"Save"**

## Alternative: Use Working Dashboard

Instead of fixing manually, try a dashboard that definitely works:

### Option A: Simple Test Dashboard
1. Click **➕** (plus icon, left sidebar) → **Dashboard**
2. Click **"Add visualization"**
3. Select **"Prometheus"** as data source
4. Enter query: `up{job="task-manager"}`
5. Click **"Apply"**
6. If this shows "1", Prometheus is working!

### Option B: Import Enhanced Dashboard
1. Go to **Dashboards** → **Browse**
2. Look for **"Task Manager - Enhanced Observability Dashboard"**
3. If you see it, open it
4. Set time range to "Last 15 minutes"

## Expected Data

Once fixed, you should see:
- **HTTP Request Rate**: ~0.5-1.0 req/s
- **Request Duration**: Lines showing 60-100ms
- **Service Health**: "1" (green)
- **Total Requests**: ~200-500
- **HTTP Status Codes**: Lines for different status codes

## If Still Not Working

Run this diagnostic:
```bash
./scripts/diagnose-grafana.sh
```

Or check Prometheus directly:
1. Open: http://localhost:9090/graph
2. Query: `sum(rate(http_requests_total[5m]))`
3. Click "Execute"
4. You should see a graph with data

If Prometheus shows data but Grafana doesn't, it's definitely a data source configuration issue.
