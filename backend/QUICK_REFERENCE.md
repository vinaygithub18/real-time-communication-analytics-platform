# Quick Reference - Modular Backend

## 🚀 **Quick Start**

```bash
# Build and run
cd backend
go build -o main
./main

# Test endpoints
curl http://localhost:8080/health
curl http://localhost:8080/analytics
curl -X POST http://localhost:8080/webhook -H "Content-Type: application/json" -d '{"type":"sms","from":"+123","to":"+456","status":"sent"}'
```

## 📁 **Package Quick Reference**

| Package | Purpose | Key Files | Main Functions |
|---------|---------|-----------|----------------|
| **models** | Data structures | `message.go` | `Message`, `AnalyticsData`, `Alert` |
| **config** | Configuration | `config.go` | `Load()`, environment variables |
| **services** | External services | `redis.go`, `kafka.go` | Database, message queuing |
| **analytics** | Business logic | `analytics.go` | Analytics calculations |
| **websocket** | Real-time | `hub.go` | WebSocket management |
| **rate_limiter** | Rate limiting | `rate_limiter.go` | Token bucket algorithm |
| **handlers** | HTTP endpoints | `webhook.go`, `analytics.go`, `health.go` | Request processing |

## 🔧 **Common Operations**

### **Adding New Message Type**
1. Add constant to `models/message.go`
2. Update validation in `handlers/webhook.go`
3. Update analytics in `analytics/analytics.go`

### **Adding New Endpoint**
1. Create handler in `handlers/` package
2. Add route in `main.go`
3. Update tests

### **Adding New Service**
1. Create service in `services/` package
2. Add config in `config/config.go`
3. Inject into handlers

## 📊 **API Endpoints**

| Method | Endpoint | Purpose | Handler |
|--------|----------|---------|---------|
| `GET` | `/health` | Health check | `HealthHandler.HealthCheck` |
| `GET` | `/analytics` | Analytics data | `AnalyticsHandler.GetAnalytics` |
| `POST` | `/webhook` | Process messages | `WebhookHandler.ProcessWebhook` |
| `GET` | `/metrics` | Prometheus metrics | `AnalyticsHandler.GetMetrics` |
| `GET` | `/ws` | WebSocket connection | WebSocket Hub |

## 🔄 **Data Flow**

```
Webhook → Handler → Validation → Async Processing → Response
Analytics → Handler → Cache Check → Calculation → Response
WebSocket → Hub → Client Registration → Broadcasting
```

## ⚙️ **Configuration**

```bash
# Server
PORT=8080
HOST=0.0.0.0

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Kafka
KAFKA_ADDR=localhost:9092
KAFKA_TOPIC=communication-messages

# Rate Limiting
RATE_LIMIT_RATE=10ms
RATE_LIMIT_BURST=200
```

## 🧪 **Testing**

```bash
# Run tests
go test ./...

# Test specific package
go test ./handlers
go test ./analytics
go test ./websocket
```

## 🐛 **Debugging**

```bash
# Check logs
tail -f logs/app.log

# Monitor metrics
curl http://localhost:8080/metrics

# Test WebSocket
wscat -c ws://localhost:8080/ws
```

## 📈 **Monitoring**

- **Health**: `GET /health`
- **Metrics**: `GET /metrics` (Prometheus format)
- **Analytics**: `GET /analytics` (JSON)
- **WebSocket**: Real-time updates

## 🚀 **Deployment**

```bash
# Build for production
go build -ldflags="-s -w" -o main

# Run with environment
PORT=8080 REDIS_ADDR=redis:6379 ./main
```

## 💡 **Best Practices**

1. **Always validate input** in handlers
2. **Use dependency injection** for services
3. **Handle errors gracefully** with proper HTTP codes
4. **Cache frequently accessed data** in Redis
5. **Use async processing** for heavy operations
6. **Monitor rate limits** and adjust as needed
7. **Test each package independently**
8. **Document new features** in appropriate packages

## 🔗 **Dependencies**

- **Fiber**: Web framework
- **Redis**: Caching and session storage
- **Kafka**: Message queuing
- **WebSocket**: Real-time communication
- **UUID**: Unique identifiers
- **Godotenv**: Environment variables

## 📚 **Documentation**

- `ARCHITECTURE.md` - Detailed architecture guide
- `MODULAR_GUIDE.md` - Comprehensive modular guide
- `README.md` - Project overview
- `test-examples.md` - API testing examples
