# Real-Time Communication Analytics Platform

A comprehensive real-time analytics platform for multi-channel communication systems, built with Go (backend) and React (frontend), designed for deployment on Vercel.

## 🚀 Features

### Backend (Go)
- **High-throughput webhook processing** with rate limiting
- **Real-time WebSocket connections** for live updates
- **Multi-channel support**: SMS, Voice, Email, WebRTC
- **Redis caching** for performance optimization
- **Kafka integration** for message queuing
- **Prometheus metrics** for monitoring
- **Production-ready error handling** and logging

### Frontend (React)
- **Real-time dashboard** with live updates
- **Interactive charts** using Recharts
- **Responsive design** with Tailwind CSS
- **WebSocket integration** for live data
- **Modern UI/UX** with beautiful animations
- **Multi-channel analytics** visualization

## 🏗️ Architecture

```
┌─────────────────┐    ┌──────────────────┐    
│   Frontend      │    │    Backend       │  
│   (React/Vite)  │    │   (Go/Fiber)     │     
└─────────┬───────┘    └─────────┬───────┘
          │                      │                       
          └──────────────────────┼
                                 │
                   ┌─────────────┴─────────────┐
                   │   API Gateway (Go)        │
                   │   - Rate Limiting         │
                   │   - Authentication        │
                   │   - Load Balancing        │
                   └─────────────┬─────────────┘
                                 │
         ┌───────────────────────┼───────────────────────┐
         │                       │                       │
┌────────▼─────────┐    ┌────────▼──────────┐  ┌────────▼──────────┐
│ Message Processor│    │ Analytics Engine  │  │ Notification Svc  │
│ (Go Workers)     │    │ (Go + ClickHouse) │  │ (Go + WebSocket)  │
│ - Webhook Parse  │    │ - Real-time Agg   │  │ - Live Updates    │
│ - Validation     │    │ - Pattern Detection│  │ - Alert System   │
│ - Enrichment     │    │ - Report Gen      │  │ - Push Notifs     │
└────────┬─────────┘    └───────────────────┘  └───────────────────┘
         │
    ┌────▼─────┐
    │  Kafka   │     ┌─────────────────┐    ┌──────────────┐
    │ Message  │────▶│   TimescaleDB   │    │    Redis     │
    │  Queue   │     │ (Time-series)   │    │   (Cache)    │
    └──────────┘     └─────────────────┘    └──────────────┘
```

## 📦 Project Structure

```
real-time-communication-analytics-platform/
├── backend/
│   ├── main.go              # Main Go server
│   ├── go.mod               # Go dependencies
│   ├── vercel.json          # Vercel deployment config
│   └── env.example          # Environment variables
├── frontend/
│   ├── src/
│   │   ├── components/      # React components
│   │   ├── hooks/          # Custom React hooks
│   │   ├── types/          # TypeScript types
│   │   ├── App.tsx         # Main app component
│   │   └── main.tsx        # Entry point
│   ├── package.json        # Node.js dependencies
│   ├── vercel.json         # Vercel deployment config
│   └── vite.config.ts      # Vite configuration
└── README.md               # This file
```

## 🛠️ Setup Instructions

### Prerequisites
- Go 1.21+
- Node.js 18+
- Redis (optional, for caching)
- Kafka (optional, for message queuing)

### Backend Setup

1. **Navigate to backend directory:**
   ```bash
   cd backend
   ```

2. **Install Go dependencies:**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables:**
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

4. **Run locally:**
   ```bash
   go run main.go
   ```

### Frontend Setup

1. **Navigate to frontend directory:**
   ```bash
   cd frontend
   ```

2. **Install Node.js dependencies:**
   ```bash
   npm install
   ```

3. **Run development server:**
   ```bash
   npm run dev
   ```

## 🚀 Deployment to Vercel

### Backend Deployment

1. **Deploy backend:**
   ```bash
   cd backend
   vercel --prod
   ```

2. **Set environment variables in Vercel:**
   ```bash
   vercel env add REDIS_ADDR
   vercel env add KAFKA_ADDR
   vercel env add PORT
   ```

### Frontend Deployment

1. **Update API URLs in frontend/vercel.json:**
   ```json
   {
     "env": {
       "VITE_API_URL": "https://your-backend-url.vercel.app",
       "VITE_WS_URL": "wss://your-backend-url.vercel.app/ws"
     }
   }
   ```

2. **Deploy frontend:**
   ```bash
   cd frontend
   vercel --prod
   ```

## 📡 API Endpoints

### Webhook Processing
```bash
POST /webhook
Content-Type: application/json

{
  "type": "sms",
  "from": "+1234567890",
  "to": "+0987654321",
  "content": "Hello World",
  "status": "sent",
  "carrier": "Verizon",
  "region": "US-East",
  "cost": 0.01
}
```

### Analytics Data
```bash
GET /analytics
```

### Health Check
```bash
GET /health
```

### Metrics (Prometheus)
```bash
GET /metrics
```

### WebSocket Connection
```bash
WS /ws
```

## 🧪 Testing

### Backend Testing
```bash
cd backend
go test ./...
```

### Frontend Testing
```bash
cd frontend
npm run test
```

### Load Testing
```bash
# Test webhook endpoint
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sms",
    "from": "+1234567890",
    "to": "+0987654321",
    "content": "Test message",
    "status": "sent",
    "carrier": "Verizon",
    "region": "US-East",
    "cost": 0.01
  }'
```

## 📊 Monitoring

The platform includes comprehensive monitoring:

- **Prometheus metrics** at `/metrics`
- **Health checks** at `/health`
- **Real-time WebSocket connections**
- **Rate limiting** and error tracking
- **Performance monitoring**

## 🔧 Configuration

### Environment Variables

#### Backend
- `REDIS_ADDR`: Redis server address
- `KAFKA_ADDR`: Kafka server address
- `PORT`: Server port (default: 8080)
- `CLICKHOUSE_ADDR`: ClickHouse server address (optional)

#### Frontend
- `VITE_API_URL`: Backend API URL
- `VITE_WS_URL`: WebSocket URL

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For support and questions:
- Create an issue in the repository
- Check the documentation
- Review the code examples

## 🔮 Future Enhancements

- [ ] Authentication and authorization
- [ ] Advanced analytics and ML insights
- [ ] Multi-tenant support
- [ ] Mobile app
- [ ] Advanced alerting system
- [ ] Cost optimization recommendations
- [ ] A/B testing framework
