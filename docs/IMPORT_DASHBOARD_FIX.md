# Fix: No Datasource Option When Importing Dashboard

## Problem

When importing a dashboard, there's no option to select a datasource.

## Solution 1: Add Datasource First (Recommended)

**Before importing the dashboard, add the Prometheus datasource:**

1. Go to **Configuration** → **Data Sources** (http://localhost:3000/connections/datasources)
2. Click **Add data source**
3. Select **Prometheus**
4. Configure:
   - **Name**: `Prometheus`
   - **URL**: `http://prometheus:9090`
   - **Access**: Server (default)
5. Click **Save & Test** - should show "Data source is working"
6. **Now go back and import the dashboard** - the datasource option should appear

## Solution 2: Import via Grafana UI (Paste JSON)

1. Go to **Dashboards** → **Import** (http://localhost:3000/dashboard/import)
2. Instead of "Upload JSON file", use **"Import via panel json"** or **"Paste JSON"**
3. Open the file: `docker/grafana/dashboards/working-dashboard.json`
4. Copy the entire JSON content
5. Paste it into Grafana
6. Click **Load**
7. Now you should see the datasource dropdown - select **Prometheus**
8. Click **Import**

## Solution 3: Create Dashboard Manually (Easiest)

If import still doesn't work, create it manually:

1. Go to **Dashboards** → **New** → **New Dashboard**
2. Click **Add visualization**
3. Select **Prometheus** as datasource (if not visible, add it first using Solution 1)
4. Enter this query:
   ```
   up{job="task-manager"}
   ```
5. Click **Run query** - you should see data
6. Click **Apply** to save the panel
7. Add more panels:
   - Click **Add** → **Visualization**
   - Try: `sum(http_requests_total{job="task-manager"})`
   - Try: `sum(rate(http_requests_total{job="task-manager"}[5m]))`

## Solution 4: Use Grafana API

If UI import doesn't work, use the API:

```bash
# First, get your API key or use basic auth
# Then import via API:
curl -X POST http://localhost:3000/api/dashboards/db \
  -H "Content-Type: application/json" \
  -u admin:admin123 \
  -d @docker/grafana/dashboards/working-dashboard.json
```

## Verify Datasource is Working

Before importing, verify the datasource works:

1. Go to **Explore** (http://localhost:3000/explore)
2. Select **Prometheus** from datasource dropdown
3. Enter query: `up{job="task-manager"}`
4. Click **Run query**
5. If you see `1`, datasource is working!

## Quick Checklist

- [ ] Prometheus datasource exists in Configuration → Data Sources
- [ ] Datasource test shows "Data source is working"
- [ ] Can query data in Explore
- [ ] Dashboard JSON file is valid
- [ ] Time range is set to "Last 15 minutes" or recent

## Still Having Issues?

1. **Check Grafana logs:**

   ```bash
   docker-compose logs grafana | tail -50
   ```

2. **Restart Grafana:**

   ```bash
   docker-compose restart grafana
   ```

3. **Verify Prometheus is accessible:**

   ```bash
   docker-compose exec grafana wget -qO- http://prometheus:9090/api/v1/query?query=up
   ```

4. **Try creating a simple dashboard first** to verify everything works, then import the full one.
