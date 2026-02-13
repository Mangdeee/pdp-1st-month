#!/bin/bash

# Quick script to test ServiceDown alert
# This stops the app for 2+ minutes to trigger the alert

echo "🚨 Testing ServiceDown Alert"
echo "============================="
echo ""
echo "This will:"
echo "  1. Stop the application"
echo "  2. Wait 2+ minutes (alert fires after 2 minutes)"
echo "  3. Show you the alert status"
echo "  4. Restart the application"
echo ""

read -p "Press Enter to start the test..."

echo "⏹️  Stopping application..."
docker-compose stop app

echo ""
echo "⏳ Waiting 2 minutes for alert to fire..."
echo "   (ServiceDown alert requires 2 minutes of downtime)"
echo ""

for i in {120..1}; do
    printf "\r   Time remaining: %02d:%02d" $((i/60)) $((i%60))
    sleep 1
done
echo ""

echo ""
echo "📊 Checking alert status..."
echo ""

# Check Prometheus alerts
echo "Prometheus Alerts:"
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
alerts = data.get('data', {}).get('alerts', [])
firing = [a for a in alerts if a.get('state') == 'firing']
if firing:
    print('  ✅ FIRING ALERTS:')
    for alert in firing:
        print(f\"    - {alert.get('labels', {}).get('alertname', 'Unknown')}: {alert.get('annotations', {}).get('description', 'No description')}\")
else:
    print('  ℹ️  No firing alerts (check if alert rules are loaded)')
"

echo ""
echo "Alertmanager Alerts:"
curl -s 'http://localhost:9093/api/v2/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
if data:
    print('  ✅ Active alerts in Alertmanager:')
    for alert in data:
        print(f\"    - {alert.get('labels', {}).get('alertname', 'Unknown')}: {alert.get('annotations', {}).get('description', 'No description')}\")
else:
    print('  ℹ️  No alerts in Alertmanager')
"

echo ""
echo "🔗 View alerts in browser:"
echo "   - Prometheus: http://localhost:9090/alerts"
echo "   - Alertmanager: http://localhost:9093"
echo ""

read -p "Press Enter to restart the application..."

echo "▶️  Restarting application..."
docker-compose start app

echo ""
echo "⏳ Waiting for app to be healthy..."
sleep 15

# Check if app is up
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Application is back online!"
    echo ""
    echo "The alert should resolve automatically in a few seconds."
else
    echo "❌ Application is not responding yet. Check logs:"
    echo "   docker-compose logs app"
fi

