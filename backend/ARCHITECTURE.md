# Backend Architecture Documentation

## 🏗️ Modular Architecture Overview

The backend has been refactored into a clean, modular architecture with clear separation of concerns. Here's how the code is organized:

## 📁 Package Structure

```
backend/
├── main.go                    # Application entry point
├── models/                    # Data structures and constants
│   └── message.go            # Message, AnalyticsData, Alert types
├── config/                    # Configuration management
│   └── config.go             # Environment variables and settings
├── services/                  # External service integrations
│   ├── redis.go              # Redis database operations
│   └── kafka.go              # Kafka message queuing
├── analytics/                 # Business logic for analytics
│   └── analytics.go          # Analytics calculations and caching
├── websocket/                 # Real-time communication
│   └── hub.go                # WebSocket connection management
├── rate_limiter/             # Rate limiting functionality
│   └── rate_limiter.go       # Token bucket algorithm
├── handlers/                  # HTTP request handlers
│   ├── webhook.go            # Webhook processing
│   ├── analytics.go          # Analytics endpoints
│   └── health.go             # Health check endpoints
└── tests/                     # Test files
    └── main_test.go          # Unit tests
```

## 🔧 Package Responsibilities

### 1. **models** Package
- **Purpose**: Defines data structures and constants
- **Key Components**:
  - `Message`: Communication message structure
  - `AnalyticsData`: Aggregated analytics data
  - `Alert`: System alert structure
  - Constants for message types, statuses, and alert severities

### 2. **config** Package
- **Purpose**: Centralized configuration management
- **Key Components**:
  - `Config`: Main configuration struct
  - `ServerConfig`: Server settings (host, port)
  - `RedisConfig`: Redis connection settings
  - `KafkaConfig`: Kafka connection settings
  - `RateLimitConfig`: Rate limiting parameters

### 3. **services** Package
- **Purpose**: External service integrations
- **Key Components**:
  - `RedisService`: Redis database operations
  - `KafkaService`: Kafka message queuing operations

### 4. **analytics** Package
- **Purpose**: Business logic for analytics processing
- **Key Components**:
  - `Service`: Analytics calculations and caching
  - Methods for updating and retrieving analytics data
  - Redis caching integration

### 5. **websocket** Package
- **Purpose**: Real-time WebSocket communication
- **Key Components**:
  - `Hub`: Manages all WebSocket connections
  - `Client`: Individual WebSocket client
  - Broadcasting functionality for real-time updates

### 6. **rate_limiter** Package
- **Purpose**: Request rate limiting
- **Key Components**:
  - `RateLimiter`: Token bucket algorithm implementation
  - Configurable rate and burst limits

### 7. **handlers** Package
- **Purpose**: HTTP request processing
- **Key Components**:
  - `WebhookHandler`: Processes incoming webhook messages
  - `AnalyticsHandler`: Serves analytics data and metrics
  - `HealthHandler`: Health check endpoints

## 🔄 Data Flow

### Webhook Processing Flow:
```
1. HTTP Request → WebhookHandler
2. Rate Limiting Check
3. Message Validation
4. Async Processing:
   - Store in Redis
   - Send to Kafka
   - Update Analytics
   - Broadcast to WebSocket clients
5. Return Response
```

### Analytics Flow:
```
1. Request → AnalyticsHandler
2. Get cached data from Redis
3. Calculate analytics if needed
4. Cache results
5. Return JSON response
```

### WebSocket Flow:
```
1. Client connects → WebSocket Hub
2. Send initial analytics data
3. Listen for broadcasts
4. Broadcast updates on new messages
5. Handle disconnections
```

## 🎯 Benefits of This Architecture

### 1. **Separation of Concerns**
- Each package has a single responsibility
- Easy to understand and maintain
- Clear boundaries between components

### 2. **Testability**
- Each component can be tested independently
- Mock dependencies easily
- Unit tests for each package

### 3. **Scalability**
- Services can be scaled independently
- Easy to add new features
- Modular deployment possible

### 4. **Maintainability**
- Clear code organization
- Easy to find and fix issues
- Simple to add new functionality

### 5. **Dependency Injection**
- Services are injected into handlers
- Easy to swap implementations
- Loose coupling between components

## 🔧 Configuration

The application uses environment variables for configuration:

```bash
# Server Configuration
PORT=8080
HOST=0.0.0.0

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Kafka Configuration
KAFKA_ADDR=localhost:9092
KAFKA_TOPIC=communication-messages

# Rate Limiting
RATE_LIMIT_RATE=10ms
RATE_LIMIT_BURST=200
```

## 🚀 Deployment

The modular structure makes deployment flexible:

1. **Monolithic**: Deploy all packages together
2. **Microservices**: Split packages into separate services
3. **Serverless**: Deploy handlers as individual functions

## 🧪 Testing Strategy

Each package has its own test file:
- Unit tests for individual components
- Integration tests for service interactions
- End-to-end tests for complete flows

## 📈 Future Enhancements

The modular structure makes it easy to add:
- Authentication and authorization
- Database migrations
- Message persistence
- Advanced analytics
- Monitoring and logging
- API versioning
