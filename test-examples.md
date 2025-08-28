# Testing Examples for Real-Time Communication Analytics Platform

## 🧪 Quick Test Commands

### 1. Health Check
```bash
curl -X GET http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "version": "1.0.0"
}
```

### 2. Get Analytics Data
```bash
curl -X GET http://localhost:8080/analytics
```

**Expected Response:**
```json
{
  "data": {
    "total_messages": 150,
    "success_rate": 0.95,
    "total_cost": 1.50,
    "messages_per_second": 2.5,
    "by_carrier": {
      "Verizon": 37,
      "AT&T": 38,
      "T-Mobile": 37,
      "Other": 38
    },
    "by_region": {
      "US-East": 50,
      "US-West": 50,
      "US-Central": 50
    },
    "by_type": {
      "sms": 75,
      "voice": 37,
      "email": 37,
      "webrtc": 1
    },
    "recent_messages": [],
    "alerts": [
      {
        "id": "uuid-here",
        "type": "info",
        "message": "System running normally",
        "timestamp": "2024-01-15T10:30:00Z",
        "severity": "low"
      }
    ]
  },
  "request_id": "uuid-here"
}
```

### 3. Send SMS Webhook
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "from": "+1234567890",
    "to": "+0987654321",
    "content": "Hello World! This is a test SMS message.",
    "status": "sent",
    "carrier": "Verizon",
    "region": "US-East",
    "cost": 0.01
  }'
```

**Expected Response:**
```json
{
  "status": "accepted",
  "message_id": "uuid-here",
  "request_id": "uuid-here"
}
```

### 4. Send Voice Call Webhook
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "voice",
    "from": "+1234567890",
    "to": "+0987654321",
    "content": "Voice call initiated",
    "status": "delivered",
    "carrier": "AT&T",
    "region": "US-West",
    "cost": 0.05,
    "duration": 120,
    "quality": 0.95
  }'
```

### 5. Send Email Webhook
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "from": "sender@example.com",
    "to": "recipient@example.com",
    "content": "Welcome to our platform!",
    "status": "delivered",
    "carrier": "Gmail",
    "region": "US-Central",
    "cost": 0.001
  }'
```

### 6. Send Failed Message (for testing alerts)
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "from": "+1234567890",
    "to": "+0987654321",
    "content": "This message will fail",
    "status": "failed",
    "carrier": "Verizon",
    "region": "US-East",
    "cost": 0.01
  }'
```

### 7. Get Prometheus Metrics
```bash
curl -X GET http://localhost:8080/metrics
```

**Expected Response:**
```
# HELP messages_total Total number of messages processed
# TYPE messages_total counter
messages_total 150

# HELP messages_per_second Current messages per second
# TYPE messages_per_second gauge
messages_per_second 2.5

# HELP success_rate Message delivery success rate
# TYPE success_rate gauge
success_rate 0.95
```

## 🔄 Load Testing

### Test Rate Limiting
```bash
# Send 50 requests rapidly to test rate limiting
for i in {1..50}; do
  curl -X POST http://localhost:8080/webhook \
    -H "Content-Type: application/json" \
    -d '{
      "type": "sms",
      "from": "+1234567890",
      "to": "+0987654321",
      "content": "Load test message '$i'",
      "status": "sent",
      "carrier": "Verizon",
      "region": "US-East",
      "cost": 0.01
    }' &
done
wait
```

### Continuous Data Generation
```bash
# Generate continuous test data
while true; do
  curl -X POST http://localhost:8080/webhook \
    -H "Content-Type: application/json" \
    -d '{
      "type": "sms",
      "from": "+1234567890",
      "to": "+0987654321",
      "content": "Continuous test message",
      "status": "sent",
      "carrier": "Verizon",
      "region": "US-East",
      "cost": 0.01
    }'
  sleep 1
done
```

## 🌐 WebSocket Testing

### Using wscat (install with: npm install -g wscat)
```bash
# Connect to WebSocket
wscat -c ws://localhost:8080/ws

# You should receive real-time analytics updates
```

### Using Browser Console
```javascript
// Open browser console and run:
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = function() {
  console.log('Connected to WebSocket');
};

ws.onmessage = function(event) {
  console.log('Received:', JSON.parse(event.data));
};

ws.onclose = function() {
  console.log('Disconnected from WebSocket');
};
```

## 📊 Frontend Testing

### Local Development
```bash
cd frontend
npm install
npm run dev
```

Then open http://localhost:3000 in your browser.

### Test WebSocket Connection
1. Open browser developer tools
2. Go to Network tab
3. Filter by WS (WebSocket)
4. Refresh the page
5. You should see a WebSocket connection to `/ws`

## 🚨 Error Testing

### Test Invalid JSON
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "from": "+1234567890"
    "to": "+0987654321"
  }'
```

### Test Missing Required Fields
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "content": "Missing from and to fields"
  }'
```

### Test Invalid Message Type
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "invalid_type",
    "from": "+1234567890",
    "to": "+0987654321",
    "content": "Invalid type test",
    "status": "sent",
    "carrier": "Verizon",
    "region": "US-East",
    "cost": 0.01
  }'
```

## 📈 Performance Testing

### Apache Bench (ab) Test
```bash
# Install apache2-utils first
# Test 1000 requests with 10 concurrent users
ab -n 1000 -c 10 -p webhook-payload.json -T application/json http://localhost:8080/webhook
```

Create `webhook-payload.json`:
```json
{
  "type": "sms",
  "from": "+1234567890",
  "to": "+0987654321",
  "content": "Performance test message",
  "status": "sent",
  "carrier": "Verizon",
  "region": "US-East",
  "cost": 0.01
}
```

## 🔍 Monitoring

### Check Logs
```bash
# If running locally, logs will appear in terminal
# For Vercel deployment, check Vercel dashboard logs
```

### Monitor Metrics
```bash
# Get current metrics
curl http://localhost:8080/metrics

# Monitor in real-time
watch -n 1 'curl -s http://localhost:8080/metrics'
```

## 🎯 Expected Behaviors

1. **Rate Limiting**: After ~200 requests per second, you should get 429 responses
2. **Real-time Updates**: WebSocket connections should receive live data updates
3. **Error Handling**: Invalid requests should return appropriate HTTP status codes
4. **Performance**: Should handle 1000+ requests per second under normal load
5. **Caching**: Analytics data should be cached in Redis (if available)
6. **Alerts**: Failed messages should trigger alerts visible in the dashboard
