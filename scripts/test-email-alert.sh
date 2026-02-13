#!/bin/bash

# Script to test email alerts
# This will trigger a ServiceDown alert which should send an email

echo "📧 Email Alert Test"
echo "==================="
echo ""
echo "This will:"
echo "  1. Stop the application"
echo "  2. Wait for ServiceDown alert to fire (2+ minutes)"
echo "  3. Send you an email notification"
echo "  4. Restart the application"
echo "  5. Send you a resolution email"
echo ""

# Check if email is configured
if grep -q "your-email@gmail.com" docker/prometheus/alertmanager.yml; then
    echo "⚠️  WARNING: Email not configured yet!"
    echo ""
    echo "Please edit docker/prometheus/alertmanager.yml and:"
    echo "  1. Set smtp_from to your email"
    echo "  2. Set smtp_auth_username to your email"
    echo "  3. Set smtp_auth_password (Gmail App Password)"
    echo "  4. Set 'to' field in receivers to your email"
    echo ""
    echo "See docs/EMAIL_ALERTS_SETUP.md for details"
    echo ""
    read -p "Press Enter to continue anyway (will test alert but no email)..."
fi

read -p "Press Enter to start the test..."

echo ""
echo "⏹️  Stopping application..."
docker-compose stop app

echo ""
echo "⏳ Waiting 2 minutes for ServiceDown alert to fire..."
echo "   (Check your email after 2 minutes)"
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
    print('  📧 Email should have been sent (check your inbox)')
else:
    print('  ⚠️  Alert not firing yet (may need more time)')
"

echo ""
echo "📧 Check your email inbox for the alert notification!"
echo ""

# Check Alertmanager
echo "Alertmanager status:"
curl -s 'http://localhost:9093/api/v2/alerts' | python3 -c "
import sys, json
data = json.load(sys.stdin)
if data:
    print(f'  ✅ {len(data)} active alert(s) in Alertmanager')
    for alert in data:
        print(f'     - {alert.get(\"labels\", {}).get(\"alertname\", \"Unknown\")}')
else:
    print('  ℹ️  No alerts in Alertmanager')
"

echo ""
read -p "Press Enter to restart the application (this will resolve the alert and send a resolution email)..."

echo ""
echo "▶️  Restarting application..."
docker-compose start app

echo ""
echo "⏳ Waiting for app to be healthy..."
sleep 15

if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Application is back online!"
    echo ""
    echo "📧 You should receive a resolution email in a few seconds"
    echo ""
    echo "✅ Test complete!"
    echo ""
    echo "What happened:"
    echo "  1. Alert fired → Email sent (if configured)"
    echo "  2. App restarted → Alert resolved"
    echo "  3. Resolution → Resolution email sent (if configured)"
else
    echo "❌ Application is not responding. Check logs:"
    echo "   docker-compose logs app"
fi

echo ""
echo "🔗 View alerts:"
echo "   - Prometheus: http://localhost:9090/alerts"
echo "   - Alertmanager: http://localhost:9093"

