#!/bin/bash

# Script to test Google Chat alerts via Alertmanager
# This will trigger a ServiceDown alert which should send a message to Google Chat

echo "📱 Testing Google Chat Alerts"
echo "============================="
echo ""
echo "This will:"
echo "  1. Stop the application"
echo "  2. Wait for ServiceDown alert to fire (2+ minutes)"
echo "  3. Send message to Google Chat"
echo "  4. Restart the application"
echo "  5. Send resolution message to Google Chat"
echo ""

read -p "Press Enter to start the test..."

echo ""
echo "⏹️  Stopping application..."
docker-compose stop app

echo ""
echo "⏳ Waiting 2 minutes for ServiceDown alert to fire..."
echo "   (Check your Google Chat space after 2 minutes)"
echo ""

for i in {120..1}; do
    printf "\r   Time remaining: %02d:%02d" $((i/60)) $((i%60))
    sleep 1
done
echo ""

echo ""
echo "📊 Checking alert status..."
echo ""

# Check if alert is firing
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
alerts = data.get('data', {}).get('alerts', [])
firing = [a for a in alerts if a.get('state') == 'firing' and 'ServiceDown' in a.get('labels', {}).get('alertname', '')]
if firing:
    print('  ✅ ServiceDown alert is FIRING!')
    print('  📱 Message should have been sent to Google Chat')
else:
    print('  ⚠️  Alert not firing yet (may need more time)')
"

echo ""
echo "📱 Check your Google Chat space for the alert message!"
echo ""

# Check Alertmanager
echo "Alertmanager status:"
alertmanager_response=$(curl -s 'http://localhost:9093/api/v2/alerts' 2>/dev/null)
if [ -n "$alertmanager_response" ] && [ "$alertmanager_response" != "null" ] && [ "$alertmanager_response" != "[]" ]; then
    echo "$alertmanager_response" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    if isinstance(data, list) and len(data) > 0:
        print(f'  ✅ {len(data)} active alert(s) in Alertmanager')
        for alert in data:
            name = alert.get('labels', {}).get('alertname', 'Unknown')
            print(f'     - {name}')
    else:
        print('  ℹ️  No alerts in Alertmanager')
except Exception as e:
    print('  ℹ️  No alerts in Alertmanager')
" 2>/dev/null || echo '  ℹ️  No alerts in Alertmanager'
else
    echo '  ℹ️  No alerts in Alertmanager'
fi

echo ""
read -p "Press Enter to restart the application (this will resolve the alert and send a resolution message)..."

echo ""
echo "▶️  Restarting application..."
docker-compose start app

echo ""
echo "⏳ Waiting for app to be healthy..."
sleep 15

if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Application is back online!"
    echo ""
    echo "📱 You should receive a resolution message in Google Chat in a few seconds"
    echo ""
    echo "✅ Test complete!"
    echo ""
    echo "What happened:"
    echo "  1. Alert fired → Message sent to Google Chat"
    echo "  2. App restarted → Alert resolved"
    echo "  3. Resolution → Resolution message sent to Google Chat"
else
    echo "❌ Application is not responding. Check logs:"
    echo "   docker-compose logs app"
fi

echo ""
echo "🔗 View alerts:"
echo "   - Prometheus: http://localhost:9090/alerts"
echo "   - Alertmanager: http://localhost:9093"

