# Grafana Dashboard Setup Guide

## Quick Setup Steps

### 1. Access Grafana

- Open http://localhost:3000 in your browser
- Login with:
  - Username: `admin`
  - Password: `admin123`

### 2. Verify Prometheus Datasource

1. Go to **Configuration** → **Data Sources** (or http://localhost:3000/connections/datasources)
2. You should see "Prometheus" datasource already configured
3. Click on "Prometheus" to verify:
   - **URL**: `http://prometheus:9090`
   - **Access**: Server (default)
4. Click **Save & Test** - it should show "Data source is working"

### 3. Import Dashboard

#### Option A: Auto-Provisioned Dashboard (Recommended)

The dashboard should be automatically loaded. To check:

1. Go to **Dashboards** → **Browse** (or http://localhost:3000/dashboards)
2. Look for "Task Manager - Comprehensive Monitoring"
3. If you see it, click to open it

#### Option B: Manual Import

If the dashboard doesn't appear automatically:

1. Go to **Dashboards** → **Import** (or http://localhost:3000/dashboard/import)
2. Click **Upload JSON file**
3. Select: `docker/grafana/dashboards/task-manager-comprehensive.json`
4. Click **Load**
5. Select "Prometheus" as the data source
6. Click **Import**

### 4. Verify Metrics are Available

1. In Grafana, go to **Explore** (or http://localhost:3000/explore)
2. Select "Prometheus" as the data source
3. Try these queries:

```promql
# Check if service is up
up{job="task-manager"}

# View HTTP request count
http_requests_total

# View request rate
rate(http_requests_total[5m])

# View request duration
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

4. If you see data, the setup is working!

### 5. Generate Test Data

If you don't see any metrics, generate some traffic:

```bash
# Generate some API requests
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/tasks \
    -H "Content-Type: application/json" \
    -d "{\"title\":\"Test Task $i\",\"description\":\"Testing\"}"
  curl http://localhost:8080/api/v1/tasks
  curl http://localhost:8080/health
done
```

Wait 15-30 seconds for Prometheus to scrape, then refresh your dashboard.

## Troubleshooting

### Dashboard Shows "No Data"

1. **Check Prometheus is scraping:**

   ```bash
   curl http://localhost:9090/api/v1/targets
   ```

   Look for `task-manager` target with `"health": "up"`

2. **Check metrics are being collected:**

   ```bash
   curl 'http://localhost:9090/api/v1/query?query=http_requests_total'
   ```

3. **Check application metrics endpoint:**

   ```bash
   curl http://localhost:8080/metrics | grep http_requests_total
   ```

4. **Verify time range in Grafana:**
   - Check the time picker (top right)
   - Set it to "Last 1 hour" or "Last 5 minutes"

### Datasource Connection Failed

1. **Check Prometheus is running:**

   ```bash
   docker-compose ps prometheus
   ```

2. **Check network connectivity:**

   ```bash
   docker-compose exec grafana ping prometheus
   ```

3. **Restart services:**
   ```bash
   docker-compose restart grafana prometheus
   ```

### Dashboard Not Appearing

1. **Check dashboard file exists:**

   ```bash
   ls -la docker/grafana/dashboards/
   ```

2. **Check Grafana logs:**

   ```bash
   docker-compose logs grafana | grep -i dashboard
   ```

3. **Manually import the dashboard** (see Option B above)

## Quick Test Queries

Once in Grafana Explore, try these to verify everything works:

1. **Service Health:**

   ```
   up{job="task-manager"}
   ```

   Should return `1` if service is up

2. **Total Requests:**

   ```
   sum(http_requests_total)
   ```

   Should show total number of requests

3. **Request Rate:**

   ```
   sum(rate(http_requests_total[5m]))
   ```

   Should show requests per second

4. **Error Rate:**
   ```
   (sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
   ```
   Should show error percentage

## Creating a Simple Test Dashboard

If you want to create a quick test dashboard:

1. Go to **Dashboards** → **New** → **New Dashboard**
2. Click **Add visualization**
3. Select "Prometheus" as data source
4. Enter query: `up{job="task-manager"}`
5. Click **Run query**
6. If you see data, everything is working!

## Next Steps

Once your dashboard is working:

- Customize panels as needed
- Set up alerts (see MONITORING.md)
- Configure Slack/PagerDuty integration
- Explore other metrics available
