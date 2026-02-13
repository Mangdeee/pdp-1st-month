# Observability and Monitoring Guide

## Overview

This document describes the observability and monitoring setup for the Task Manager application, including metrics, health checks, dashboards, and alerting.

## Table of Contents

1. [Architecture](#architecture)
2. [Metrics](#metrics)
3. [Health Checks](#health-checks)
4. [Dashboards](#dashboards)
5. [Alerting](#alerting)
6. [Distributed Tracing](#distributed-tracing)
7. [Logging](#logging)
8. [Troubleshooting](#troubleshooting)

---

## Architecture

Our observability stack consists of:

- **Prometheus**: Metrics collection and storage
- **Grafana**: Metrics visualization and dashboards
- **Alertmanager**: Alert routing and notification
- **Jaeger**: Distributed tracing
- **Structured Logging**: Application logs with context

```
┌─────────────┐
│   Go API    │
│  (Metrics)  │
└──────┬──────┘
       │
       ├─────► Prometheus ──► Alertmanager ──► Notifications
       │                │
       │                └────► Grafana (Dashboards)
       │
       └─────► Jaeger (Traces)
```

---

## Metrics

### Instrumentation

The application exposes Prometheus metrics at `/metrics` endpoint.

### HTTP Metrics

#### Request Count
```promql
http_requests_total{method, endpoint, status}
```
- **Type**: Counter
- **Labels**: 
  - `method`: HTTP method (GET, POST, PUT, DELETE)
  - `endpoint`: API endpoint path
  - `status`: HTTP status text (OK, Not Found, etc.)
- **Usage**: Track request volume and status distribution

**Example Queries**:
```promql
# Total request rate
sum(rate(http_requests_total[5m]))

# Request rate by endpoint
sum(rate(http_requests_total[5m])) by (endpoint)

# Success rate
sum(rate(http_requests_total{status=~"OK|Created"}[5m]))
```

#### Request Duration
```promql
http_request_duration_seconds{method, endpoint}
```
- **Type**: Histogram
- **Labels**: 
  - `method`: HTTP method
  - `endpoint`: API endpoint path
- **Buckets**: 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0 seconds
- **Usage**: Track request latency and performance

**Example Queries**:
```promql
# P50 latency
histogram_quantile(0.50, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))

# P95 latency
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))

# P99 latency
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))

# Average latency
rate(http_request_duration_seconds_sum[5m]) / rate(http_request_duration_seconds_count[5m])
```

#### Error Rate
```promql
http_request_errors_total{method, endpoint, status_code}
```
- **Type**: Counter
- **Labels**: 
  - `method`: HTTP method
  - `endpoint`: API endpoint path
  - `status_code`: HTTP status text for errors (4xx, 5xx)
- **Usage**: Track error rates by endpoint

**Example Queries**:
```promql
# Overall error rate
(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100

# Error rate by endpoint
sum(rate(http_request_errors_total[5m])) by (endpoint)

# 4xx vs 5xx errors
sum(rate(http_requests_total{status=~"4.."}[5m])) by (status)
sum(rate(http_requests_total{status=~"5.."}[5m])) by (status)
```

### Business Metrics

#### Task Operations
```promql
tasks_created_total
tasks_updated_total
tasks_deleted_total
```
- **Type**: Counter
- **Usage**: Track business operations

**Example Queries**:
```promql
# Task creation rate
rate(tasks_created_total[5m])

# Total operations per minute
sum(rate(tasks_created_total[1m]) + rate(tasks_updated_total[1m]) + rate(tasks_deleted_total[1m]))
```

#### Task Count
```promql
tasks_total
```
- **Type**: Gauge
- **Usage**: Current total number of tasks in the system

**Example Queries**:
```promql
# Current task count
tasks_total

# Task growth rate
deriv(tasks_total[1h])
```

### Health Check Metrics

```promql
health_check_total{status}
health_check_duration_seconds
```
- **Type**: Counter and Histogram
- **Labels**: 
  - `status`: Health check status (healthy, not_ready)
- **Usage**: Monitor health check frequency and duration

**Example Queries**:
```promql
# Health check rate
rate(health_check_total[5m])

# Health check failures
rate(health_check_total{status="not_ready"}[5m])

# Health check duration
histogram_quantile(0.99, rate(health_check_duration_seconds_bucket[5m]))
```

---

## Health Checks

The application provides two health check endpoints:

### Liveness Probe: `/health`

**Purpose**: Indicates if the application is running

**Response**:
```json
{
  "status": "healthy",
  "timestamp": 1707840000
}
```

**HTTP Status Codes**:
- `200 OK`: Application is alive

**Use Case**: Kubernetes liveness probe to restart unhealthy pods

**Example**:
```bash
curl http://localhost:8080/health
```

### Readiness Probe: `/ready`

**Purpose**: Indicates if the application is ready to serve traffic

**Response (Healthy)**:
```json
{
  "status": "ready",
  "timestamp": 1707840000,
  "checks": {
    "database": {
      "status": "healthy"
    }
  }
}
```

**Response (Unhealthy)**:
```json
{
  "status": "not_ready",
  "timestamp": 1707840000,
  "checks": {
    "database": {
      "status": "unhealthy",
      "error": "connection refused"
    }
  }
}
```

**HTTP Status Codes**:
- `200 OK`: Application is ready
- `503 Service Unavailable`: Application is not ready

**Checks Performed**:
1. Database connectivity (PostgreSQL ping)
2. (Future) External service dependencies

**Use Case**: Kubernetes readiness probe to control traffic routing

**Example**:
```bash
curl http://localhost:8080/ready
```

### Kubernetes Configuration

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: task-manager
spec:
  containers:
  - name: app
    image: task-manager:latest
    livenessProbe:
      httpGet:
        path: /health
        port: 8080
      initialDelaySeconds: 30
      periodSeconds: 10
      timeoutSeconds: 5
      failureThreshold: 3
    readinessProbe:
      httpGet:
        path: /ready
        port: 8080
      initialDelaySeconds: 10
      periodSeconds: 5
      timeoutSeconds: 3
      failureThreshold: 3
```

---

## Dashboards

### Available Dashboards

1. **task-manager-enhanced.json** (Recommended)
   - Comprehensive observability dashboard
   - Real-time metrics and alerts
   - Business metrics tracking

2. **task-manager-comprehensive.json**
   - Detailed monitoring dashboard
   - Resource utilization
   - Performance metrics

### Dashboard Panels

#### Service Health Overview
- **Type**: Stat panel
- **Metric**: `up{job="task-manager"}`
- **Description**: Shows if service is up or down
- **Threshold**: Red (0), Green (1)

#### Request Rate
- **Type**: Stat panel
- **Metric**: `sum(rate(http_requests_total[5m]))`
- **Description**: Current request rate in req/s
- **Thresholds**: 
  - Green: 0-500 req/s
  - Yellow: 500-1000 req/s
  - Red: >1000 req/s

#### Error Rate
- **Type**: Stat panel
- **Metric**: `(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100`
- **Description**: Percentage of 5xx errors
- **Thresholds**: 
  - Green: 0-1%
  - Yellow: 1-5%
  - Red: >5%

#### P99 Latency
- **Type**: Stat panel
- **Metric**: `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) * 1000`
- **Description**: 99th percentile latency in milliseconds
- **Thresholds**: 
  - Green: 0-200ms
  - Yellow: 200-500ms
  - Red: >500ms

#### Request Duration Percentiles
- **Type**: Graph
- **Metrics**: P50, P95, P99 latency by endpoint
- **Description**: Latency distribution over time
- **Alert**: Triggers when P99 > 500ms for 5 minutes

#### Error Rate by Endpoint
- **Type**: Graph
- **Metric**: `sum(rate(http_request_errors_total[5m])) by (method, endpoint, status_code)`
- **Description**: Error rate breakdown by endpoint

#### Service Availability
- **Type**: Graph
- **Metric**: `(sum(rate(http_requests_total{status!~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100`
- **Description**: Percentage of successful requests
- **Alert**: Triggers when availability < 99% for 10 minutes

#### Business Metrics
- **Type**: Graph
- **Metrics**: Task creation, update, and deletion rates
- **Description**: Business operation tracking

### Accessing Dashboards

1. **Start the stack**:
   ```bash
   docker-compose up -d
   ```

2. **Access Grafana**:
   - URL: http://localhost:3000
   - Username: `admin`
   - Password: `admin123`

3. **Navigate to Dashboards**:
   - Click "Dashboards" → "Browse"
   - Select "Task Manager - Enhanced Observability Dashboard"

---

## Alerting

### Alert Rules

Alerts are defined in `docker/prometheus/alerts.yml`:

#### 1. High Error Rate
```yaml
alert: HighErrorRate
expr: (sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100 > 5
for: 5m
severity: critical
```
- **Threshold**: Error rate > 5%
- **Duration**: 5 minutes
- **Action**: Investigate application logs and recent deployments

#### 2. High P99 Latency
```yaml
alert: HighP99Latency
expr: histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job)) > 0.5
for: 1m
severity: warning
```
- **Threshold**: P99 latency > 500ms
- **Duration**: 1 minute
- **Action**: Check database performance, review slow queries

#### 3. Low Availability
```yaml
alert: LowAvailability
expr: (sum(rate(http_requests_total{status!~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100 < 99
for: 10m
severity: critical
```
- **Threshold**: Availability < 99%
- **Duration**: 10 minutes
- **Action**: Check service health, review error logs

#### 4. Service Down
```yaml
alert: ServiceDown
expr: up{job="task-manager"} == 0
for: 2m
severity: critical
```
- **Threshold**: Service is down
- **Duration**: 2 minutes
- **Action**: Check container/pod status, review logs

### Alert Notification Channels

Configure Alertmanager in `docker/prometheus/alertmanager.yml`:

#### Email Notifications
```yaml
receivers:
  - name: 'email'
    email_configs:
      - to: 'team@example.com'
        from: 'alerts@example.com'
        smarthost: 'smtp.gmail.com:587'
        auth_username: 'alerts@example.com'
        auth_password: 'your-app-password'
```

#### Slack Notifications
```yaml
receivers:
  - name: 'slack'
    slack_configs:
      - api_url: 'https://hooks.slack.com/services/YOUR/WEBHOOK/URL'
        channel: '#alerts'
        title: 'Alert: {{ .GroupLabels.alertname }}'
        text: '{{ range .Alerts }}{{ .Annotations.description }}{{ end }}'
```

#### PagerDuty
```yaml
receivers:
  - name: 'pagerduty'
    pagerduty_configs:
      - service_key: 'your-pagerduty-service-key'
```

### Testing Alerts

#### Test High Latency Alert
```bash
# Trigger slow endpoint
for i in {1..100}; do
  curl "http://localhost:8080/api/v1/test/slow?delay=600"
done
```

#### Test Error Rate Alert
```bash
# Trigger errors by requesting non-existent resources
for i in {1..100}; do
  curl http://localhost:8080/api/v1/tasks/999999
done
```

#### Verify Alert in Prometheus
1. Open http://localhost:9090/alerts
2. Check alert status (Pending → Firing)

#### Verify Alert in Alertmanager
1. Open http://localhost:9093
2. View active alerts

---

## Distributed Tracing

### Jaeger Integration

The application uses OpenTelemetry with Jaeger for distributed tracing.

**Access Jaeger UI**:
- URL: http://localhost:16686

**Features**:
- Request flow visualization
- Span duration analysis
- Error tracking
- Service dependency graph

**Trace Information**:
- Request ID
- Span duration
- Error details
- Custom attributes (task ID, status, etc.)

### Viewing Traces

1. Open Jaeger UI
2. Select service: `task-manager`
3. Choose operation (e.g., `CreateTask`, `GetTasks`)
4. Click "Find Traces"
5. Select a trace to view details

### Trace Attributes

Custom attributes added to spans:
- `task.id`: Task identifier
- `task.title`: Task title
- `task.status`: Task status
- `error.type`: Error classification
- `pagination.page`: Page number
- `pagination.page_size`: Page size

---

## Logging

### Structured Logging

The application uses structured logging with the following fields:

```json
{
  "level": "info",
  "timestamp": "2024-02-13T10:30:00Z",
  "message": "Task created successfully",
  "task_id": 123,
  "user_id": "user-456",
  "request_id": "req-789"
}
```

### Log Levels

- **DEBUG**: Detailed debugging information
- **INFO**: General informational messages
- **WARN**: Warning messages (non-critical issues)
- **ERROR**: Error messages (critical issues)
- **FATAL**: Fatal errors (application crash)

### Viewing Logs

```bash
# View application logs
docker-compose logs -f app

# View logs with timestamps
docker-compose logs -f --timestamps app

# View last 100 lines
docker-compose logs --tail=100 app

# Filter by log level
docker-compose logs app | grep ERROR
```

---

## Troubleshooting

### High Error Rate

**Symptoms**: Error rate > 5%

**Investigation Steps**:
1. Check error logs:
   ```bash
   docker-compose logs app | grep ERROR
   ```

2. Identify failing endpoints:
   ```promql
   topk(5, sum(rate(http_request_errors_total[5m])) by (endpoint))
   ```

3. Check database connectivity:
   ```bash
   curl http://localhost:8080/ready
   ```

4. Review recent deployments

### High Latency

**Symptoms**: P99 latency > 500ms

**Investigation Steps**:
1. Identify slow endpoints:
   ```promql
   topk(5, histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint)))
   ```

2. Check database performance:
   ```sql
   SELECT * FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10;
   ```

3. Review Jaeger traces for slow operations

4. Check resource utilization (CPU, memory)

### Service Down

**Symptoms**: Service is not responding

**Investigation Steps**:
1. Check container status:
   ```bash
   docker-compose ps
   ```

2. View container logs:
   ```bash
   docker-compose logs app
   ```

3. Check health endpoints:
   ```bash
   curl http://localhost:8080/health
   curl http://localhost:8080/ready
   ```

4. Restart service:
   ```bash
   docker-compose restart app
   ```

### Database Connection Issues

**Symptoms**: Readiness check failing

**Investigation Steps**:
1. Check database status:
   ```bash
   docker-compose ps postgres
   ```

2. Test database connectivity:
   ```bash
   docker-compose exec postgres pg_isready -U user
   ```

3. Check database logs:
   ```bash
   docker-compose logs postgres
   ```

4. Verify connection string in environment variables

---

## Best Practices

### Monitoring

1. **Set up alerts** for critical metrics (error rate, latency, availability)
2. **Review dashboards regularly** to identify trends
3. **Establish baselines** for normal operation
4. **Document runbooks** for common issues
5. **Test alerts** to ensure they fire correctly

### Performance

1. **Monitor P95/P99 latency** instead of average
2. **Track error rates by endpoint** to identify problem areas
3. **Use distributed tracing** to identify bottlenecks
4. **Set SLOs** (Service Level Objectives) and track SLIs (Service Level Indicators)

### Capacity Planning

1. **Monitor resource utilization** (CPU, memory, disk)
2. **Track request rate trends** to predict capacity needs
3. **Load test** before major releases
4. **Plan for peak traffic** (2-3x normal load)

---

## SLOs and SLIs

### Service Level Objectives

| Metric | Target | Measurement Window |
|--------|--------|-------------------|
| Availability | 99.9% | 30 days |
| P99 Latency | < 500ms | 5 minutes |
| Error Rate | < 1% | 5 minutes |

### Service Level Indicators

```promql
# Availability SLI
(sum(rate(http_requests_total{status!~"5.."}[30d])) / sum(rate(http_requests_total[30d]))) * 100

# Latency SLI
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))

# Error Rate SLI
(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
```

---

## Additional Resources

- [Prometheus Documentation](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [OpenTelemetry Go](https://opentelemetry.io/docs/instrumentation/go/)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [The Four Golden Signals](https://sre.google/sre-book/monitoring-distributed-systems/)
- [RED Method](https://www.weave.works/blog/the-red-method-key-metrics-for-microservices-architecture/)

---

## Support

For questions or issues with observability:
1. Check this documentation
2. Review Grafana dashboards
3. Check Prometheus alerts
4. Review application logs
5. Contact the DevOps team
