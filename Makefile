# Go Task Manager - Makefile

# Variables
BINARY_NAME=task-manager
MAIN_PATH=./cmd/server
DATABASE_URL ?= postgres://user:password@localhost:5432/taskdb?sslmode=disable
TEST_DATABASE_URL ?= postgres://user:password@localhost:5432/testdb?sslmode=disable

# Build commands
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

.PHONY: build-race
build-race:
	@echo "Building $(BINARY_NAME) with race detection..."
	go build -race -o bin/$(BINARY_NAME) $(MAIN_PATH)

# Run commands
.PHONY: run
run:
	@echo "Running $(BINARY_NAME)..."
	go run $(MAIN_PATH)

.PHONY: run-dev
run-dev:
	@echo "Running $(BINARY_NAME) in development mode..."
	ENVIRONMENT=development go run $(MAIN_PATH)

# Test commands
.PHONY: test
test:
	@echo "Running unit tests..."
	go test -v -race -timeout 30s ./internal/...

.PHONY: test-cover
test-cover:
	@echo "Running tests with coverage..."
	go test -v -race -timeout 30s -coverprofile=coverage.out ./internal/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: test-integration
test-integration:
	@echo "Running integration tests..."
	TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -v -timeout 60s ./tests/integration/...

.PHONY: test-all
test-all: test test-integration

# Database commands
.PHONY: db-migrate-up
db-migrate-up:
	@echo "Running database migrations..."
	migrate -path migrations -database "$(DATABASE_URL)" up

.PHONY: db-migrate-down
db-migrate-down:
	@echo "Rolling back database migrations..."
	migrate -path migrations -database "$(DATABASE_URL)" down

.PHONY: db-create
db-create:
	@echo "Creating database..."
	createdb taskdb || true
	createdb testdb || true

.PHONY: db-drop
db-drop:
	@echo "Dropping database..."
	dropdb taskdb || true
	dropdb testdb || true

.PHONY: db-reset
db-reset: db-drop db-create db-migrate-up

# Development commands
.PHONY: dev-setup
dev-setup:
	@echo "Setting up development environment..."
	go mod download
	go mod tidy
	cp env.example .env
	make db-create
	make db-migrate-up

.PHONY: lint
lint:
	@echo "Running linter..."
	golangci-lint run

.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

.PHONY: vet
vet:
	@echo "Running go vet..."
	go vet ./...

.PHONY: gosec
gosec:
	@echo "Running gosec security scanner..."
	@GOPATH=$$(go env GOPATH); \
	GOSEC_BIN=$$GOPATH/bin/gosec; \
	if [ ! -f "$$GOSEC_BIN" ]; then \
		echo "Installing gosec..."; \
		GOTOOLCHAIN=auto go install github.com/securego/gosec/v2/cmd/gosec@latest; \
	fi; \
	$$GOSEC_BIN ./...

.PHONY: gosec-json
gosec-json:
	@echo "Running gosec security scanner (JSON output)..."
	@GOPATH=$$(go env GOPATH); \
	GOSEC_BIN=$$GOPATH/bin/gosec; \
	if [ ! -f "$$GOSEC_BIN" ]; then \
		echo "Installing gosec..."; \
		GOTOOLCHAIN=auto go install github.com/securego/gosec/v2/cmd/gosec@latest; \
	fi; \
	$$GOSEC_BIN -no-fail -fmt json -out gosec-report.json ./...

.PHONY: security
security: vet gosec
	@echo "Security checks completed"

.PHONY: mod-tidy
mod-tidy:
	@echo "Tidying modules..."
	go mod tidy

# Clean commands
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html gosec-report.json

# Docker commands
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):latest .

.PHONY: docker-run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(BINARY_NAME):latest

.PHONY: docker-up
docker-up:
	@echo "Starting all services with Docker Compose..."
	docker-compose up -d

.PHONY: docker-up-build
docker-up-build:
	@echo "Building and starting all services..."
	docker-compose up -d --build

.PHONY: docker-down
docker-down:
	@echo "Stopping all services..."
	docker-compose down

.PHONY: docker-down-volumes
docker-down-volumes:
	@echo "Stopping all services and removing volumes..."
	docker-compose down -v

.PHONY: docker-logs
docker-logs:
	@echo "Showing application logs..."
	docker-compose logs -f app

.PHONY: docker-logs-db
docker-logs-db:
	@echo "Showing database logs..."
	docker-compose logs -f postgres

.PHONY: docker-restart
docker-restart:
	@echo "Restarting application..."
	docker-compose restart app

.PHONY: docker-shell
docker-shell:
	@echo "Opening shell in application container..."
	docker-compose exec app sh

.PHONY: docker-db-shell
docker-db-shell:
	@echo "Opening database shell..."
	docker-compose exec postgres psql -U user -d taskdb

.PHONY: docker-status
docker-status:
	@echo "Checking service status..."
	docker-compose ps

.PHONY: docker-clean
docker-clean:
	@echo "Cleaning up Docker resources..."
	docker-compose down -v --remove-orphans
	docker system prune -f

.PHONY: docker-reset
docker-reset: docker-clean docker-up-build

.PHONY: docker-test
docker-test:
	@echo "Running tests in Docker..."
	docker-compose exec app go test -v ./...

.PHONY: docker-dev-up
docker-dev-up:
	@echo "Starting development environment..."
	docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

.PHONY: docker-prod-up
docker-prod-up:
	@echo "Starting production environment..."
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

.PHONY: docker-with-admin
docker-with-admin:
	@echo "Starting services with PgAdmin..."
	docker-compose --profile admin up -d

# Help
.PHONY: help
help:
	@echo "Available commands:"
	@echo ""
	@echo "📦 Build & Run:"
	@echo "  build           - Build the application"
	@echo "  build-race      - Build with race detection"
	@echo "  run             - Run the application"
	@echo "  run-dev         - Run in development mode"
	@echo ""
	@echo "🧪 Testing:"
	@echo "  test            - Run unit tests"
	@echo "  test-cover      - Run tests with coverage"
	@echo "  test-integration- Run integration tests"
	@echo "  test-all        - Run all tests"
	@echo ""
	@echo "🗄️ Database:"
	@echo "  db-migrate-up   - Run database migrations"
	@echo "  db-migrate-down - Rollback database migrations"
	@echo "  db-create       - Create databases"
	@echo "  db-drop         - Drop databases"
	@echo "  db-reset        - Reset databases"
	@echo ""
	@echo "🛠️ Development:"
	@echo "  dev-setup       - Set up development environment"
	@echo "  lint            - Run linter"
	@echo "  fmt             - Format code"
	@echo "  vet             - Run go vet"
	@echo "  gosec           - Run gosec security scanner"
	@echo "  gosec-json      - Run gosec with JSON output"
	@echo "  security        - Run all security checks (vet + gosec)"
	@echo "  mod-tidy        - Tidy modules"
	@echo "  clean           - Clean build artifacts"
	@echo ""
	@echo "🐳 Docker - Quick Start:"
	@echo "  docker-up-build - Build and start all services"
	@echo "  docker-down     - Stop all services"
	@echo "  docker-logs     - Show application logs"
	@echo "  docker-status   - Check service status"
	@echo ""
	@echo "🐳 Docker - Full Commands:"
	@echo "  docker-build         - Build Docker image"
	@echo "  docker-run          - Run single container"
	@echo "  docker-up           - Start all services"
	@echo "  docker-down-volumes - Stop and remove volumes"
	@echo "  docker-restart      - Restart application"
	@echo "  docker-logs-db      - Show database logs"
	@echo "  docker-shell        - Open app container shell"
	@echo "  docker-db-shell     - Open database shell"
	@echo "  docker-test         - Run tests in Docker"
	@echo "  docker-clean        - Clean Docker resources"
	@echo "  docker-reset        - Reset Docker environment"
	@echo "  docker-with-admin   - Start with PgAdmin"
	@echo ""
	@echo "  help            - Show this help"

.DEFAULT_GOAL := help
