# Go Task Manager API

A comprehensive Go application demonstrating backend development best practices, including goroutines, channels, error handling, testing, and production-ready API design.

## Features

This application demonstrates:

### Go Fundamentals

- **Goroutines & Channels**: Background task processing with worker patterns
- **Error Handling**: Proper error wrapping and propagation using `fmt.Errorf`
- **Go Idioms**: Interface design, dependency injection, and clean architecture
- **Concurrency**: Safe concurrent operations with mutexes and channels

### Production-Ready API

- **RESTful Design**: Clean API endpoints with proper HTTP status codes
- **Middleware**: CORS, request ID tracking, logging, and recovery
- **Database Integration**: PostgreSQL with connection pooling and migrations
- **Structured Logging**: Using Zap for production-grade logging
- **Configuration Management**: Environment-based configuration

### Comprehensive Testing

- **Unit Tests**: Complete test coverage with mocks and table-driven tests
- **Integration Tests**: Full API testing with test database
- **Test Coverage**: Detailed coverage reporting
- **Benchmarking**: Performance testing capabilities

### Development Environment

- **Debugging Support**: Structured logging and error tracking
- **Development Tools**: Makefile automation, linting, formatting
- **Database Migrations**: Version-controlled schema changes
- **Docker Support**: Ready for containerization
- **Distributed Tracing**: Jaeger integration for request tracing

## Architecture

```
cmd/server/          # Application entry point
internal/
├── api/            # HTTP handlers and middleware
├── config/         # Configuration management
├── database/       # Database connection and migrations
├── logger/         # Structured logging
├── models/         # Data models and validation
├── repository/     # Data access layer
├── service/        # Business logic layer
└── tracing/        # Distributed tracing setup
tests/integration/  # Integration tests
migrations/         # Database migrations
docs/               # Documentation
```

## API Endpoints

### Tasks

- `POST /api/v1/tasks` - Create a new task
- `GET /api/v1/tasks` - List tasks (with pagination)
- `GET /api/v1/tasks/:id` - Get a specific task
- `PUT /api/v1/tasks/:id` - Update a task
- `DELETE /api/v1/tasks/:id` - Delete a task
- `GET /api/v1/tasks/stats` - Get task statistics

### Health

- `GET /health` - Health check endpoint

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 12+
- GNU Make

### Setup

1. **Clone and setup the project:**

   ```bash
   git clone <repo-url>
   cd task-manager
   make dev-setup
   ```

2. **Configure environment:**

   ```bash
   cp env.example .env
   # Edit .env with your database credentials
   ```

3. **Start the application:**
   ```bash
   make run
   ```

The API will be available at `http://localhost:8080`

### Docker Setup (Recommended)

To run the complete stack including Jaeger tracing:

```bash
# Start all services (app, database, jaeger)
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop services
docker-compose down
```

**Services:**

- API: http://localhost:8080
- Jaeger UI: http://localhost:16686
- Grafana: http://localhost:3000 (admin/admin123)
- Prometheus: http://localhost:9090
- Alertmanager: http://localhost:9093
- PgAdmin: http://localhost:8081 (profile: admin)

## Development

### Running Tests

```bash
# Run unit tests
make test

# Run tests with coverage
make test-cover

# Run integration tests
make test-integration

# Run all tests
make test-all
```

### Database Operations

```bash
# Create databases
make db-create

# Run migrations
make db-migrate-up

# Reset database
make db-reset
```

### Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Run go vet
make vet
```

### Building

```bash
# Build for development
make build

# Build with race detection
make build-race
```

## API Usage Examples

### Create a Task

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Master Go programming language"
  }'
```

### Get Tasks

```bash
curl "http://localhost:8080/api/v1/tasks?page=1&page_size=10"
```

### Update a Task

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed"
  }'
```

### Get Task Statistics

```bash
curl http://localhost:8080/api/v1/tasks/stats
```

## Key Go Concepts Demonstrated

### 1. Goroutines and Channels

- Background task processing (`service/task_service.go`)
- Worker pool patterns for concurrent operations
- Channel-based communication between goroutines

### 2. Error Handling

- Proper error wrapping with `fmt.Errorf`
- Custom error types and handling
- Graceful error propagation through layers

### 3. Interfaces and Dependency Injection

- Repository pattern with interfaces
- Service layer abstraction
- Testable code with dependency injection

### 4. Concurrency Safety

- Mutex protection for shared state
- Atomic operations for statistics
- Context-based cancellation

### 5. Testing Patterns

- Table-driven tests
- Mock implementations
- Integration testing with test databases
- Test helpers and utilities

## Performance Features

- **Connection Pooling**: Optimized database connections
- **Background Processing**: Non-blocking task operations
- **Caching**: In-memory statistics caching
- **Graceful Shutdown**: Proper resource cleanup

## Monitoring and Observability

- **Structured Logging**: JSON-formatted logs with correlation IDs
- **Request Tracing**: Unique request ID tracking
- **Distributed Tracing**: Jaeger integration for end-to-end request tracing
- **Health Checks**: Application health monitoring
- **Metrics**: Prometheus metrics for HTTP requests, latency, error rates, and business metrics
- **Dashboards**: Grafana dashboards for comprehensive monitoring
- **Alerting**: Prometheus alerting with Alertmanager integration (Slack/PagerDuty ready)

### Prometheus Metrics

The application exposes Prometheus-compatible metrics at `/metrics`:

- **HTTP Metrics**: Request rate, duration (P50/P95/P99), status codes
- **Error Rate**: Percentage of 5xx errors
- **Business Metrics**: Task creation, update, deletion rates
- **Health Metrics**: Health check frequency and duration

Access Prometheus UI at http://localhost:9090

### Grafana Dashboards

Comprehensive monitoring dashboards are available in Grafana:

- **Request Rate**: Requests per second by method and endpoint
- **Latency Metrics**: P50, P95, P99 latencies
- **Error Rate**: Percentage of errors over time
- **Service Availability**: Uptime percentage
- **Task Operations**: Create/update/delete rates
- **Endpoint Performance**: Latency breakdown by endpoint

Access Grafana at http://localhost:3000 (admin/admin123)

See [MONITORING.md](docs/MONITORING.md) for detailed monitoring runbook and troubleshooting guide.

### Alerting

Prometheus alerting rules are configured for:

- **High Error Rate**: > 5% for 5 minutes (Critical)
- **High P99 Latency**: > 500ms for 5 minutes (Warning)
- **Low Availability**: < 99% for 10 minutes (Critical)
- **Service Down**: Unavailable for 2 minutes (Critical)

Alertmanager is configured for Slack/PagerDuty integration. See `docker/prometheus/alertmanager.yml` for configuration.

### Jaeger Tracing

The application includes comprehensive distributed tracing with Jaeger:

- **Automatic HTTP Tracing**: All API endpoints are automatically traced
- **Custom Spans**: Detailed business logic instrumentation
- **Error Tracking**: Automatic error recording and span status updates
- **Rich Attributes**: Request parameters, response data, and operation metadata

**Access Jaeger UI**: http://localhost:16686

For detailed tracing documentation, see [docs/TRACING.md](docs/TRACING.md).

## Production Considerations

- **Configuration**: Environment-based configuration
- **Security**: Input validation and sanitization
- **Database**: Migration support and connection pooling
- **Logging**: Structured logging for monitoring
- **Error Handling**: Comprehensive error management
- **Testing**: Full test coverage for reliability

## CI/CD with Newman

This project includes comprehensive CI/CD integration using Newman (Postman CLI) for automated API testing.

### GitHub Actions Workflows

- **CI Pipeline** (`.github/workflows/ci.yml`): Complete testing pipeline including unit tests, Newman API tests, Docker testing, and security scans
- **Deployment Pipeline** (`.github/workflows/deploy.yml`): Automated deployment to staging and production with Newman validation
- **PR Validation** (`.github/workflows/pr-validation.yml`): Automated Newman tests on pull requests
- **Standalone Newman Tests** (`.github/workflows/newman-standalone.yml`): Manual Newman test execution

### Local Newman Testing

```bash
# Install Newman
npm install -g newman newman-reporter-html

# Run tests using the provided script
./scripts/run-newman.sh

# Run tests on specific environment
./scripts/run-newman.sh staging

# Run specific collection
./scripts/run-newman.sh production Task_Manager_API
```

### Postman Collections

The project includes comprehensive Postman collections:

- **Task Manager API**: Complete API testing with CRUD operations, pagination, validation, and error handling
- **Environment Files**: Separate configurations for development, staging, and production

### Newman Features

- **Automated Testing**: Full API test suite execution
- **Multiple Reporters**: CLI, HTML, and JSON output formats
- **Environment Management**: Dynamic environment configuration
- **CI/CD Integration**: Seamless GitHub Actions integration
- **PR Comments**: Automatic test result reporting in pull requests

For detailed Newman CI/CD documentation, see [docs/NEWMAN_CI_CD.md](docs/NEWMAN_CI_CD.md).

## Contributing

1. Fork the repository
2. Create a feature branch
3. Write tests for your changes
4. Ensure all tests pass (including Newman API tests)
5. Submit a pull request

The CI/CD pipeline will automatically run Newman tests on your pull request and provide detailed feedback.

## License

This project is licensed under the MIT License.
# pdp-1st-month
