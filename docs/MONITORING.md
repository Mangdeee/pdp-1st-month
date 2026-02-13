# Monitoring Runbook

## Overview

This document provides a comprehensive guide for monitoring the Task Manager application using Prometheus and Grafana. It includes alert definitions, troubleshooting procedures, and on-call response guidelines.

## Architecture

### Monitoring Stack Components

1. **Prometheus** (Port 9090)
   - Metrics collection and storage
   - Alert rule evaluation
   - Time-series database

2. **Grafana** (Port 3000)
   - Metrics visualization
   - Custom dashboards
   - Alert visualization

3. **Alertmanager** (Port 9093)
   - Alert routing and deduplication
   - Integration with Slack/PagerDuty
   - Alert grouping and inhibition

4. **Application Metrics Endpoint** (`/metrics`)
   - Exposes Prometheus-compatible metrics
   - HTTP request metrics
   - Business metrics (task operations)

## Access URLs

- **Grafana Dashboard**: http://localhost:3000
  - Username: `admin`
  - Password: `admin123`

- **Prometheus UI**: http://localhost:9090

- **Alertmanager UI**: http://localhost:9093

- **Application Health**: http://localhost:8080/health

- **Application Metrics**: http://localhost:8080/metrics

## Key Metrics

### HTTP Metrics

- `http_requests_total`: Total number of HTTP requests (labeled by method, endpoint, status)
- `http_request_duration_seconds`: HTTP request duration histogram (labeled by method, endpoint)

### Business Metrics

- `tasks_created_total`: Total number of tasks created
- `tasks_updated_total`: Total number of tasks updated
- `tasks_deleted_total`: Total number of tasks deleted
- `tasks_total`: Current total number of tasks

### Service Health

- `up{job="task-manager"}`: Service availability (1 = up, 0 = down)

## Alert Definitions

### Critical Alerts

#### HighErrorRate
- **Condition**: Error rate > 5% for 5 minutes
- **Severity**: Critical
- **Action**: 
  1. Check application logs: `docker-compose logs -f app`
  2. Review recent deployments
  3. Check database connectivity
  4. Verify external dependencies
  5. Escalate if unresolved after 15 minutes

#### LowAvailability
- **Condition**: Availability < 99% for 10 minutes
- **Severity**: Critical
- **Action**:
  1. Check service health endpoint
  2. Verify container status: `docker-compose ps`
  3. Check resource utilization
  4. Review error logs
  5. Consider scaling if load is high

#### ServiceDown
- **Condition**: Service unavailable for 2 minutes
- **Severity**: Critical
- **Action**:
  1. **Immediate**: Check container status
  2. Restart service if needed: `docker-compose restart app`
  3. Check logs for crash reasons
  4. Verify database connectivity
  5. Check resource limits (CPU, memory)
  6. Escalate immediately if service cannot be restored

### Warning Alerts

#### HighP99Latency
- **Condition**: P99 latency > 500ms for 5 minutes
- **Severity**: Warning
- **Action**:
  1. Identify slow endpoints in Grafana dashboard
  2. Check database query performance
  3. Review recent code changes
  4. Check for resource constraints
  5. Consider database indexing optimization

#### HighRequestRate
- **Condition**: Request rate > 1000 req/s for 5 minutes
- **Severity**: Warning
- **Action**:
  1. Verify if traffic spike is legitimate
  2. Check for potential DDoS or bot traffic
  3. Consider rate limiting
  4. Scale resources if needed
  5. Monitor for performance degradation

## Dashboard Overview

### Task Manager - Comprehensive Monitoring Dashboard

The main dashboard includes:

1. **HTTP Request Rate**: Request rate by method and endpoint
2. **Request Duration**: P50, P95, P99 latencies
3. **Status Code Distribution**: HTTP status codes over time
4. **Error Rate**: Percentage of 5xx errors
5. **Service Availability**: Current availability percentage
6. **Service Health**: Up/down status
7. **Task Metrics**: Total tasks and operation rates
8. **Task Operations**: Create/update/delete rates over time
9. **Endpoint Performance**: P95/P99 latency by endpoint

## Troubleshooting Procedures

### Service Not Responding

1. **Check Container Status**
   ```bash
   docker-compose ps
   docker-compose logs app --tail=100
   ```

2. **Check Health Endpoint**
   ```bash
   curl http://localhost:8080/health
   ```

3. **Check Metrics Endpoint**
   ```bash
   curl http://localhost:8080/metrics
   ```

4. **Restart Service**
   ```bash
   docker-compose restart app
   ```

### High Error Rate

1. **Identify Error Types**
   - Check Grafana dashboard for status code distribution
   - Review application logs for error patterns

2. **Common Causes**
   - Database connection issues
   - Invalid request payloads
   - Resource exhaustion
   - External dependency failures

3. **Resolution Steps**
   - Check database connectivity
   - Review recent deployments
   - Check resource utilization
   - Verify external service health

### High Latency

1. **Identify Slow Endpoints**
   - Use Grafana dashboard "Request Duration by Endpoint"
   - Check P95/P99 latencies

2. **Investigation Steps**
   - Check database query performance
   - Review application logs for slow operations
   - Check resource utilization (CPU, memory)
   - Review database indexes

3. **Optimization**
   - Add database indexes
   - Optimize slow queries
   - Consider caching
   - Scale resources if needed

### Database Issues

1. **Check Database Status**
   ```bash
   docker-compose ps postgres
   docker-compose logs postgres --tail=100
   ```

2. **Test Connection**
   ```bash
   docker-compose exec postgres psql -U user -d taskdb -c "SELECT 1;"
   ```

3. **Check Database Metrics** (if postgres_exporter is configured)
   - Connection pool usage
   - Query performance
   - Lock contention

## On-Call Response Guide

### Alert Response Workflow

1. **Acknowledge Alert**
   - Acknowledge in Alertmanager UI
   - Notify team in Slack

2. **Assess Severity**
   - Critical: Immediate response required
   - Warning: Investigate within 30 minutes

3. **Investigate**
   - Check Grafana dashboards
   - Review application logs
   - Check system resources

4. **Resolve**
   - Apply fix
   - Verify resolution in dashboards
   - Document incident

5. **Post-Incident**
   - Update runbook if needed
   - Document root cause
   - Implement preventive measures

### Escalation Path

1. **Level 1**: On-call engineer (initial response)
2. **Level 2**: Team lead (if unresolved after 15 minutes)
3. **Level 3**: Engineering manager (if unresolved after 1 hour)

## Alert Configuration

### Slack Integration

To enable Slack alerts, update `docker/prometheus/alertmanager.yml`:

```yaml
slack_configs:
  - channel: '#alerts-critical'
    api_url: 'YOUR_SLACK_WEBHOOK_URL'
    title: '🚨 Critical Alert: {{ .GroupLabels.alertname }}'
    text: '{{ range .Alerts }}{{ .Annotations.description }}{{ end }}'
```

### PagerDuty Integration

To enable PagerDuty alerts, update `docker/prometheus/alertmanager.yml`:

```yaml
pagerduty_configs:
  - service_key: 'YOUR_PAGERDUTY_SERVICE_KEY'
    description: '{{ .GroupLabels.alertname }}: {{ .CommonAnnotations.summary }}'
```

## Maintenance Tasks

### Regular Checks

- **Daily**: Review dashboards for anomalies
- **Weekly**: Review alert history and false positives
- **Monthly**: Update alert thresholds based on trends
- **Quarterly**: Review and optimize dashboards

### Backup and Recovery

- Prometheus data is stored in Docker volume `prometheus_data`
- Grafana dashboards are stored in `docker/grafana/dashboards/`
- Alert rules are stored in `docker/prometheus/alerts.yml`

### Updating Alert Rules

1. Edit `docker/prometheus/alerts.yml`
2. Reload Prometheus configuration:
   ```bash
   curl -X POST http://localhost:9090/-/reload
   ```
3. Or restart Prometheus:
   ```bash
   docker-compose restart prometheus
   ```

## Useful PromQL Queries

### Error Rate
```promql
(sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
```

### P99 Latency
```promql
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))
```

### Request Rate
```promql
sum(rate(http_requests_total[5m])) by (method, endpoint)
```

### Availability
```promql
(sum(rate(http_requests_total{status!~"5.."}[5m])) / sum(rate(http_requests_total[5m]))) * 100
```

## Contact Information

- **On-Call Rotation**: Check team calendar
- **Slack Channel**: #task-manager-alerts
- **Escalation**: Contact team lead via PagerDuty

## Additional Resources

- [Prometheus Documentation](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [Alertmanager Documentation](https://prometheus.io/docs/alerting/latest/alertmanager/)
- Application Logs: `docker-compose logs -f app`

