package main

import (
	"log"
	"time"

	"real-time-communication-analytics-platform/analytics"
	"real-time-communication-analytics-platform/config"
	"real-time-communication-analytics-platform/handlers"
	"real-time-communication-analytics-platform/rate_limiter"
	"real-time-communication-analytics-platform/services"
	ws "real-time-communication-analytics-platform/websocket"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberws "github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default values")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize services
	redisService := services.NewRedisService(cfg)
	kafkaService := services.NewKafkaService(cfg)

	// Initialize rate limiter
	rateLimiter := rate_limiter.NewRateLimiter(cfg.RateLimit.Rate, cfg.RateLimit.Burst)

	// Initialize analytics service
	analyticsService := analytics.NewService(redisService.GetClient())

	// Initialize WebSocket hub
	websocketHub := ws.NewHub()
	go websocketHub.Run()

	// Initialize handlers
	webhookHandler := handlers.NewWebhookHandler(
		rateLimiter,
		redisService.GetClient(),
		kafkaService.GetWriter(),
		analyticsService,
		websocketHub,
	)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)
	healthHandler := handlers.NewHealthHandler()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":      err.Error(),
				"request_id": uuid.New().String(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Routes
	app.Get("/health", healthHandler.HealthCheck)
	app.Get("/metrics", analyticsHandler.GetMetrics)
	app.Post("/webhook", webhookHandler.ProcessWebhook)
	app.Get("/analytics", analyticsHandler.GetAnalytics)
	app.Get("/ws", fiberws.New(func(conn *fiberws.Conn) {
		analytics := analyticsService.GetAnalyticsData()
		websocketHub.HandleWebSocketConnection(conn, analytics)
	}))

	// Start server
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Starting server on %s", addr)
	log.Fatal(app.Listen(addr))
}
