#!/bin/bash

# Quick script to check current alert status

echo "📊 Current Alert Status"
echo "======================="
echo ""

echo "1. Prometheus Alerts:"
echo "-------------------"
curl -s 'http://localhost:9090/api/v1/alerts' | python3 -c "
import sys, json
from datetime import datetime

data = json.load(sys.stdin)
alerts = data.get('data', {}).get('alerts', [])

if not alerts:
    print('  No alerts configured or loaded')
else:
    firing = [a for a in alerts if a.get('state') == 'firing']
    pending = [a for a in alerts if a.get('state') == 'pending']
    inactive = [a for a in alerts if a.get('state') == 'inactive']
    
    print(f'  Total alerts: {len(alerts)}')
    print(f'  🔴 Firing: {len(firing)}')
    print(f'  🟡 Pending: {len(pending)}')
    print(f'  🟢 Inactive: {len(inactive)}')
    print('')
    
    if firing:
        print('  FIRING ALERTS:')
        for alert in firing:
            name = alert.get('labels', {}).get('alertname', 'Unknown')
            desc = alert.get('annotations', {}).get('description', 'No description')
            value = alert.get('value', 'N/A')
            print(f'    🔴 {name}')
            print(f'       {desc}')
            print(f'       Value: {value}')
            print('')
    
    if pending:
        print('  PENDING ALERTS (will fire soon):')
        for alert in pending:
            name = alert.get('labels', {}).get('alertname', 'Unknown')
            print(f'    🟡 {name}')
        print('')
"

echo ""
echo "2. Alertmanager Alerts:"
echo "----------------------"
alertmanager_response=$(curl -s 'http://localhost:9093/api/v2/alerts' 2>/dev/null)
if [ -n "$alertmanager_response" ] && [ "$alertmanager_response" != "null" ]; then
    echo "$alertmanager_response" | python3 -c "
import sys, json
from datetime import datetime

try:
    data = json.load(sys.stdin)
    if isinstance(data, list) and len(data) > 0:
        print(f'  Active alerts: {len(data)}')
        print('')
        for alert in data:
            name = alert.get('labels', {}).get('alertname', 'Unknown')
            status = alert.get('status', {}).get('state', 'unknown')
            desc = alert.get('annotations', {}).get('description', 'No description')
            starts_at = alert.get('startsAt', 'Unknown')
            
            print(f'    🔴 {name} ({status})')
            print(f'       {desc}')
            print(f'       Started: {starts_at}')
            print('')
    else:
        print('  No active alerts in Alertmanager')
except Exception as e:
    print('  No active alerts in Alertmanager')
" 2>/dev/null || echo '  No active alerts in Alertmanager'
else
    echo '  No active alerts in Alertmanager'
fi

echo ""
echo "3. Alert Rules Status:"
echo "---------------------"
curl -s 'http://localhost:9090/api/v1/rules' | python3 -c "
import sys, json

data = json.load(sys.stdin)
groups = data.get('data', {}).get('groups', [])

if not groups:
    print('  No alert rules loaded')
else:
    total_rules = 0
    for group in groups:
        rules = group.get('rules', [])
        total_rules += len(rules)
        print(f'  Group: {group.get(\"name\", \"Unknown\")}')
        for rule in rules:
            name = rule.get('name', 'Unknown')
            state = rule.get('state', 'unknown')
            health = rule.get('health', 'unknown')
            symbol = '🔴' if state == 'firing' else '🟡' if state == 'pending' else '🟢'
            print(f'    {symbol} {name} - {state} ({health})')
        print('')
    print(f'  Total rules: {total_rules}')
"

echo ""
echo "🔗 View in browser:"
echo "   - Prometheus Alerts: http://localhost:9090/alerts"
echo "   - Alertmanager: http://localhost:9093"
echo "   - Prometheus Rules: http://localhost:9090/rules"

