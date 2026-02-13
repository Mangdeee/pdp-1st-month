#!/bin/bash

# Script to test Prometheus queries with proper URL encoding

echo "🔍 Testing Prometheus Queries"
echo "=============================="
echo ""

# Test 1: Basic metric
echo "1️⃣  Testing: http_requests_total"
curl -s "http://localhost:9090/api/v1/query?query=http_requests_total" | \
  python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d.get('status')=='success' and d.get('data',{}).get('result') else '❌ No data'); print(f\"   Found {len(d.get('data',{}).get('result',[]))} series\")" 2>/dev/null || echo "❌ Query failed"
echo ""

# Test 2: Rate query (URL encoded)
echo "2️⃣  Testing: sum(rate(http_requests_total[5m]))"
RESULT=$(curl -s "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total%5B5m%5D))")
echo "$RESULT" | python3 -c "import sys, json; d=json.load(sys.stdin); result=d.get('data',{}).get('result',[]); print('✅ Has data' if result else '⚠️  No data (need 1-2 min of continuous traffic)'); [print(f\"   Rate: {r.get('value',['N/A'])[1]} req/s\") for r in result]" 2>/dev/null || echo "⚠️  Query needs more data"
echo ""

# Test 3: P99 latency (URL encoded)
echo "3️⃣  Testing: P99 latency"
curl -s "http://localhost:9090/api/v1/query?query=histogram_quantile(0.99,sum(rate(http_request_duration_seconds_bucket%5B5m%5D))by(le))" | \
  python3 -c "import sys, json; d=json.load(sys.stdin); result=d.get('data',{}).get('result',[]); print('✅ Has data' if result else '⚠️  No data'); [print(f\"   P99: {float(r.get('value',['N/A','0'])[1])*1000:.2f} ms\") for r in result]" 2>/dev/null || echo "⚠️  Query needs more data"
echo ""

# Test 4: Error rate
echo "4️⃣  Testing: Error rate"
curl -s "http://localhost:9090/api/v1/query?query=(sum(rate(http_requests_total%7Bstatus%3D~%225..%22%7D%5B5m%5D))%2Fsum(rate(http_requests_total%5B5m%5D)))*100" | \
  python3 -c "import sys, json; d=json.load(sys.stdin); result=d.get('data',{}).get('result',[]); print('✅ Has data' if result else '⚠️  No data'); [print(f\"   Error rate: {float(r.get('value',['N/A','0'])[1]):.2f}%\") for r in result]" 2>/dev/null || echo "⚠️  Query needs more data"
echo ""

echo "📝 Note: Use URL encoding for special characters in curl:"
echo "   [ = %5B"
echo "   ] = %5D"
echo "   { = %7B"
echo "   } = %7D"
echo "   ~ = %7E"
echo "   \" = %22"
echo "   / = %2F"
echo ""
echo "💡 Or use Prometheus UI: http://localhost:9090/graph"
echo "   (No URL encoding needed in the UI)"
