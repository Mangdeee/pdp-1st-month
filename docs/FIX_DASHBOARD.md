# Fix Grafana Dashboard "No Data" Issue

## Step-by-Step Fix

### Step 1: Verify Datasource in Grafana UI

1. Open http://localhost:3000
2. Login: `admin` / `admin123`
3. Go to **Configuration** → **Data Sources** (or http://localhost:3000/connections/datasources)
4. Click on **Prometheus**
5. **VERIFY** these settings:
   - **Name**: Prometheus
   - **URL**: `http://prometheus:9090`
   - **Access**: Server (default)
6. Click **Save & Test** button
7. **IMPORTANT**: You should see "Data source is working" in green
8. If you see an error, note what it says

### Step 2: Test Query in Explore

1. Go to **Explore** (or http://localhost:3000/explore)
2. At the top, select **Prometheus** as data source
3. In the query box, paste:
   ```
   up{job="task-manager"}
   ```
4. Click **Run query** (or press Shift+Enter)
5. **You should see a line with value "1"**
6. If this works, datasource is fine - the issue is the dashboard queries

### Step 3: Generate Some Data

If you don't see data, generate some:

```bash
# Run this in terminal
for i in {1..20}; do
  curl -X POST http://localhost:8080/api/v1/tasks \
    -H "Content-Type: application/json" \
    -d "{\"title\":\"Task $i\",\"description\":\"Test\"}"
  curl http://localhost:8080/api/v1/tasks
  curl http://localhost:8080/health
done
```

Wait 30 seconds, then go back to Explore and try:

```
sum(http_requests_total{job="task-manager"})
```

### Step 4: Fix the Dashboard

#### Option A: Edit Existing Dashboard

1. Open your dashboard
2. Click the **gear icon** (Settings) at top
3. Click **Variables** tab (if any exist)
4. Go back to dashboard view
5. Click on a panel → Click **Edit** (pencil icon)
6. In the query editor:
   - Make sure datasource is **Prometheus**
   - Update the query to include `{job="task-manager"}`:
     - Change: `sum(rate(http_requests_total[5m]))`
     - To: `sum(rate(http_requests_total{job="task-manager"}[5m]))`
7. Click **Apply** or **Save**
8. Change time range to **Last 15 minutes** (top right)

#### Option B: Import Test Dashboard

1. Go to **Dashboards** → **Import** (http://localhost:3000/dashboard/import)
2. Click **Upload JSON file**
3. Select: `docker/grafana/dashboards/test-simple.json`
4. Click **Load**
5. Select **Prometheus** as data source
6. Click **Import**
7. Change time range to **Last 15 minutes**

### Step 5: Check Time Range

**CRITICAL**: Make sure the time range includes when data was collected:

1. Top right corner, click the time range selector
2. Select **Last 15 minutes** or **Last 1 hour**
3. Click **Apply**

### Step 6: Verify Prometheus Has Data

Run this in terminal to confirm:

```bash
# Check if Prometheus sees the service
curl 'http://localhost:9090/api/v1/query?query=up{job="task-manager"}'

# Check if there are HTTP metrics
curl 'http://localhost:9090/api/v1/query?query=http_requests_total{job="task-manager"}'
```

Both should return `"status":"success"` with data.

## Common Issues

### Issue: "Data source not found"

**Fix**: Go to Data Sources, make sure "Prometheus" exists and is working

### Issue: "No data" but Explore shows data

**Fix**:

1. Check time range in dashboard (top right)
2. Make sure queries include `{job="task-manager"}`
3. Try refreshing the dashboard

### Issue: Datasource test fails

**Fix**:

```bash
# Check if Prometheus is running
docker-compose ps prometheus

# Check network connectivity
docker-compose exec grafana ping prometheus

# Restart both
docker-compose restart prometheus grafana
```

### Issue: Queries return "No data"

**Fix**:

1. Generate more traffic (see Step 3)
2. Wait 30 seconds for Prometheus to scrape
3. Check time range includes recent data
4. Try simpler query first: `up{job="task-manager"}`

## Quick Test Commands

```bash
# 1. Check Prometheus is scraping
curl http://localhost:9090/api/v1/targets | grep task-manager

# 2. Check metrics endpoint
curl http://localhost:8080/metrics | grep http_requests_total | head -5

# 3. Generate test data
for i in {1..10}; do curl -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" -d "{\"title\":\"Test $i\"}"; done

# 4. Check Prometheus has the data
curl 'http://localhost:9090/api/v1/query?query=sum(http_requests_total{job="task-manager"})'
```

## Still Not Working?

1. **Check Grafana logs**:

   ```bash
   docker-compose logs grafana | tail -50
   ```

2. **Check Prometheus logs**:

   ```bash
   docker-compose logs prometheus | tail -50
   ```

3. **Verify all services are running**:

   ```bash
   docker-compose ps
   ```

4. **Try manual datasource setup**:
   - In Grafana UI, go to Data Sources
   - Add new → Prometheus
   - URL: `http://prometheus:9090`
   - Access: Server
   - Save & Test
