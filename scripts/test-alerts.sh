#!/bin/bash

# Script to test Prometheus alerts
# This script will trigger various alert conditions

echo "🚨 Alert Testing Script"
echo "========================"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to check alert status
check_alerts() {
    echo -e "${YELLOW}Checking alert status...${NC}"
    curl -s 'http://localhost:9090/api/v1/alerts' | python3 -m json.tool | grep -A 10 "firing" || echo "No firing alerts"
    echo ""
}

# Function to check Alertmanager
check_alertmanager() {
    echo -e "${YELLOW}Checking Alertmanager...${NC}"
    curl -s 'http://localhost:9093/api/v2/alerts' | python3 -m json.tool | head -30
    echo ""
}

echo "1️⃣  Testing ServiceDown Alert"
echo "   This will stop the app to trigger 'ServiceDown' alert"
echo ""
read -p "Press Enter to stop the app (will restart after 3 minutes)..."
docker-compose stop app
echo -e "${RED}App stopped! Waiting 2 minutes for alert to fire...${NC}"
sleep 120
check_alerts
check_alertmanager
echo -e "${GREEN}Restarting app...${NC}"
docker-compose start app
sleep 10
echo -e "${GREEN}App restarted!${NC}"
echo ""

echo "2️⃣  Testing High Error Rate Alert"
echo "   This will generate many 5xx errors"
echo ""
read -p "Press Enter to generate errors..."
echo -e "${YELLOW}Generating errors (this will take 5 minutes)...${NC}"
for i in {1..100}; do
    # Try to access a non-existent endpoint that might return 404/500
    curl -s http://localhost:8080/api/v1/tasks/invalid-endpoint-that-does-not-exist > /dev/null 2>&1
    curl -s -X POST http://localhost:8080/api/v1/tasks \
        -H "Content-Type: application/json" \
        -d '{"invalid": "data"}' > /dev/null 2>&1
    sleep 2
done
echo "Waiting for Prometheus to evaluate alerts..."
sleep 30
check_alerts
check_alertmanager
echo ""

echo "3️⃣  Testing High Request Rate Alert"
echo "   This will generate a high volume of requests"
echo ""
read -p "Press Enter to generate high traffic..."
echo -e "${YELLOW}Generating high traffic (1000+ requests)...${NC}"
for i in {1..200}; do
    curl -s http://localhost:8080/api/v1/tasks > /dev/null 2>&1 &
    curl -s http://localhost:8080/health > /dev/null 2>&1 &
    curl -s http://localhost:8080/metrics > /dev/null 2>&1 &
done
wait
echo "Waiting for Prometheus to evaluate..."
sleep 30
check_alerts
check_alertmanager
echo ""

echo "✅ Alert testing complete!"
echo ""
echo "View alerts in:"
echo "  - Prometheus: http://localhost:9090/alerts"
echo "  - Alertmanager: http://localhost:9093"

