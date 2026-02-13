# Distributed Tracing with Jaeger

This document explains how to use the Jaeger tracing setup in the Task Manager application.

## Overview

The application includes comprehensive distributed tracing using Jaeger and OpenTelemetry. This allows you to track requests as they flow through different components of the system, helping with debugging, performance monitoring, and understanding system behavior.

## Features

- **HTTP Request Tracing**: All HTTP endpoints are automatically traced
- **Custom Spans**: Detailed instrumentation for business logic operations
- **Error Tracking**: Automatic error recording and span status updates
- **Rich Attributes**: Request parameters, response data, and operation metadata
- **Jaeger UI**: Web interface for viewing and analyzing traces

## Configuration

### Environment Variables

Configure tracing using the following environment variables:

```bash
# Enable/disable tracing (default: true)
JAEGER_ENABLED=true

# Service name in Jaeger (default: task-manager)
JAEGER_SERVICE_NAME=task-manager

# Jaeger collector endpoint (default: http://localhost:14268/api/traces)
JAEGER_ENDPOINT=http://localhost:14268/api/traces
```

### Docker Compose Setup

The `docker-compose.yml` includes a Jaeger all-in-one container:

```yaml
jaeger:
  image: jaegertracing/all-in-one:1.50
  ports:
    - "16686:16686" # Jaeger UI
    - "14268:14268" # Jaeger collector HTTP
```

## Starting the Services

### Development Mode (Local)

1. Start Jaeger:

```bash
docker run -d --name jaeger \
  -p 16686:16686 \
  -p 14268:14268 \
  jaegertracing/all-in-one:1.50
```

2. Set environment variables:

```bash
export JAEGER_ENABLED=true
export JAEGER_SERVICE_NAME=task-manager
export JAEGER_ENDPOINT=http://localhost:14268/api/traces
```

3. Start the application:

```bash
go run cmd/server/main.go
```

### Docker Compose

Start all services including Jaeger:

```bash
docker-compose up -d
```

## Accessing Jaeger UI

Once the services are running, access the Jaeger UI at:

**http://localhost:16686**

### Quick Demo

Run the tracing demo script to generate sample traces:

```bash
./examples/tracing-demo.sh
```

This script will:

- Create sample tasks
- Perform various API operations
- Generate traces for all instrumented endpoints
- Show you exactly what to look for in Jaeger UI

## Instrumented Endpoints

The following endpoints include detailed tracing:

### 1. Create Task (POST /api/v1/tasks)

- **Span Name**: `CreateTask`
- **Attributes**:
  - `task.title`
  - `task.description`
  - `task.priority`
  - `task.id` (on success)
  - `task.status` (on success)

### 2. Get Task (GET /api/v1/tasks/:id)

- **Span Name**: `GetTask`
- **Attributes**:
  - `task.id_param`
  - `task.id`
  - `task.title` (on success)
  - `task.status` (on success)

### 3. Get Tasks (GET /api/v1/tasks)

- **Span Name**: `GetTasks`
- **Attributes**:
  - `pagination.page_param`
  - `pagination.page_size_param`
  - `pagination.page`
  - `pagination.page_size`
  - `pagination.offset`
  - `result.total_tasks`
  - `result.total_pages`
  - `result.returned_count`

### 4. Update Task (PUT /api/v1/tasks/:id)

- **Span Name**: `UpdateTask`
- **Attributes**:
  - `task.id_param`
  - `task.id`
  - `update.title` (if provided)
  - `update.description` (if provided)
  - `update.status` (if provided)
  - `result.title` (on success)
  - `result.status` (on success)

### 5. Delete Task (DELETE /api/v1/tasks/:id)

- **Span Name**: `DeleteTask`
- **Attributes**:
  - `task.id_param`
  - `task.id`

### 6. Get Task Stats (GET /api/v1/tasks/stats)

- **Span Name**: `GetTaskStats`
- **Attributes**:
  - `stats.total`
  - `stats.pending`
  - `stats.in_progress`
  - `stats.completed`

## Error Handling

When errors occur, spans automatically:

- Record the error using `span.RecordError(err)`
- Set error status using `span.SetStatus(codes.Error, message)`
- Add error type attributes like `error.type: "validation_error"`

## Using Jaeger UI

### Viewing Traces

1. Open http://localhost:16686
2. Select "task-manager" from the Service dropdown
3. Click "Find Traces" to see recent traces
4. Click on any trace to view detailed span information

### Trace Analysis

Each trace shows:

- **Service Map**: Visual representation of service interactions
- **Timeline**: Chronological view of span execution
- **Span Details**: Attributes, events, and error information
- **Duration**: Performance metrics for each operation

### Filtering Traces

Filter traces by:

- **Service**: task-manager
- **Operation**: CreateTask, GetTask, etc.
- **Tags**: error=true, http.status_code=500
- **Duration**: Find slow requests
- **Time Range**: Specific time periods

## Performance Monitoring

Use Jaeger to:

- **Identify Bottlenecks**: Find slow database queries or external calls
- **Track Error Rates**: Monitor failed requests and error patterns
- **Analyze Dependencies**: Understand service interactions
- **Debug Issues**: Trace request flow through the system

## Best Practices

1. **Meaningful Span Names**: Use descriptive operation names
2. **Rich Attributes**: Include relevant request/response data
3. **Error Recording**: Always record errors and set appropriate status
4. **Sampling**: Configure sampling rates for production environments
5. **Security**: Don't include sensitive data in span attributes

## Advanced Configuration

### Custom Sampling

For production environments, configure sampling to reduce overhead:

```go
// In tracing/tracing.go
tp := trace.NewTracerProvider(
    trace.WithBatcher(exporter),
    trace.WithResource(res),
    trace.WithSampler(trace.TraceIDRatioBased(0.1)), // 10% sampling
)
```

### Additional Instrumentations

Add more instrumentation for:

- Database queries (SQL tracing)
- HTTP client requests
- Background jobs
- Cache operations

## Troubleshooting

### Common Issues

1. **No traces appearing**:

   - Check Jaeger is running on port 16686
   - Verify JAEGER_ENABLED=true
   - Check application logs for tracing errors

2. **Missing spans**:

   - Ensure context is properly propagated
   - Check span.End() is called
   - Verify middleware is registered

3. **High overhead**:
   - Reduce sampling rate
   - Limit span attributes
   - Use async exporters

### Debugging

Enable debug logging to troubleshoot tracing issues:

```bash
export OTEL_LOG_LEVEL=debug
```

## Integration with Logging

Trace IDs are automatically added to structured logs, enabling correlation between traces and log entries. Look for `trace_id` fields in log output.
