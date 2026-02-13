#!/bin/bash

# Newman Test Runner Script
# Usage: ./scripts/run-newman.sh [environment] [collection]

set -e

# Default values
ENVIRONMENT=${1:-"local"}
COLLECTION=${2:-"Task_Manager_API"}
BASE_URL=""
REPORT_DIR="./reports"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if Newman is installed
check_newman() {
    if ! command -v newman &> /dev/null; then
        print_error "Newman is not installed. Installing..."
        npm install -g newman newman-reporter-html
    else
        print_success "Newman is installed"
    fi
}

# Function to set base URL based on environment
set_base_url() {
    case "$ENVIRONMENT" in
        "local")
            BASE_URL="http://localhost:8080"
            ;;
        "staging")
            BASE_URL="${STAGING_URL:-http://staging.example.com}"
            ;;
        "production")
            BASE_URL="${PRODUCTION_URL:-http://production.example.com}"
            ;;
        *)
            print_error "Unknown environment: $ENVIRONMENT"
            print_status "Available environments: local, staging, production"
            exit 1
            ;;
    esac
    print_status "Using base URL: $BASE_URL"
}

# Function to check if server is running (for local environment)
check_server() {
    if [ "$ENVIRONMENT" = "local" ]; then
        print_status "Checking if local server is running..."
        if ! curl -f -s "$BASE_URL/health" > /dev/null; then
            print_warning "Local server is not running. Starting server..."
            # Try to start the server in background
            if [ -f "./server" ]; then
                ./server &
                SERVER_PID=$!
                echo $SERVER_PID > .server.pid
                print_status "Server started with PID: $SERVER_PID"
                
                # Wait for server to start
                print_status "Waiting for server to start..."
                for i in {1..30}; do
                    if curl -f -s "$BASE_URL/health" > /dev/null; then
                        print_success "Server is ready"
                        break
                    fi
                    echo -n "."
                    sleep 2
                done
                echo ""
            else
                print_error "Server binary not found. Please build the application first."
                exit 1
            fi
        else
            print_success "Server is running"
        fi
    fi
}

# Function to create environment file
create_environment() {
    print_status "Creating environment file for $ENVIRONMENT..."
    
    cat > "postman/${ENVIRONMENT}-environment.json" << EOF
{
  "id": "${ENVIRONMENT}-env",
  "name": "${ENVIRONMENT} Environment",
  "values": [
    {
      "key": "base_url",
      "value": "$BASE_URL",
      "type": "default",
      "enabled": true
    },
    {
      "key": "api_version",
      "value": "v1",
      "type": "default",
      "enabled": true
    },
    {
      "key": "environment",
      "value": "$ENVIRONMENT",
      "type": "default",
      "enabled": true
    },
    {
      "key": "task_id",
      "value": "",
      "type": "any",
      "enabled": true
    }
  ],
  "_postman_variable_scope": "environment"
}
EOF
    print_success "Environment file created: postman/${ENVIRONMENT}-environment.json"
}

# Function to create reports directory
create_reports_dir() {
    mkdir -p "$REPORT_DIR"
    print_status "Reports directory: $REPORT_DIR"
}

# Function to run Newman tests
run_newman() {
    print_status "Running Newman tests..."
    print_status "Collection: $COLLECTION"
    print_status "Environment: $ENVIRONMENT"
    
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_prefix="${REPORT_DIR}/${COLLECTION}_${ENVIRONMENT}_${timestamp}"
    
    newman run "postman/${COLLECTION}.postman_collection.json" \
        -e "postman/${ENVIRONMENT}-environment.json" \
        --reporters cli,html,json \
        --reporter-html-export "${report_prefix}.html" \
        --reporter-json-export "${report_prefix}.json" \
        --suppress-exit-code
    
    local exit_code=$?
    
    print_status "Test reports generated:"
    print_status "  HTML: ${report_prefix}.html"
    print_status "  JSON: ${report_prefix}.json"
    
    return $exit_code
}

# Function to cleanup
cleanup() {
    if [ -f ".server.pid" ]; then
        local pid=$(cat .server.pid)
        if kill -0 "$pid" 2>/dev/null; then
            print_status "Stopping local server (PID: $pid)..."
            kill "$pid"
            rm -f .server.pid
            print_success "Server stopped"
        fi
    fi
}

# Function to show help
show_help() {
    echo "Newman Test Runner"
    echo ""
    echo "Usage: $0 [environment] [collection]"
    echo ""
    echo "Arguments:"
    echo "  environment    Environment to test (local, staging, production) [default: local]"
    echo "  collection     Postman collection name [default: Task_Manager_API]"
    echo ""
    echo "Examples:"
    echo "  $0                                    # Run tests on local with default collection"
    echo "  $0 local Task_Manager_API            # Run specific collection on local"
    echo "  $0 staging                           # Run tests on staging environment"
    echo "  $0 production Task_Manager_API       # Run tests on production"
    echo ""
    echo "Environment Variables:"
    echo "  STAGING_URL      Base URL for staging environment"
    echo "  PRODUCTION_URL   Base URL for production environment"
}

# Main execution
main() {
    # Handle help
    if [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
        show_help
        exit 0
    fi
    
    print_status "Starting Newman test runner..."
    print_status "Environment: $ENVIRONMENT"
    print_status "Collection: $COLLECTION"
    echo ""
    
    # Set trap for cleanup
    trap cleanup EXIT
    
    # Run steps
    check_newman
    set_base_url
    check_server
    create_environment
    create_reports_dir
    run_newman
    
    local exit_code=$?
    
    if [ $exit_code -eq 0 ]; then
        print_success "All tests passed! 🎉"
    else
        print_error "Some tests failed! ❌"
    fi
    
    exit $exit_code
}

# Run main function
main "$@"
