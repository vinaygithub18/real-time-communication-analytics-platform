package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"real-time-communication-analytics-platform/analytics"
	"real-time-communication-analytics-platform/models"
	"real-time-communication-analytics-platform/rate_limiter"
	"real-time-communication-analytics-platform/websocket"
)

// WebhookHandler handles webhook processing
type WebhookHandler struct {
	rateLimiter    *rate_limiter.RateLimiter
	redisClient    *redis.Client
	kafkaWriter    *kafka.Writer
	analyticsSvc   *analytics.Service
	websocketHub   *websocket.Hub
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(
	rateLimiter *rate_limiter.RateLimiter,
	redisClient *redis.Client,
	kafkaWriter *kafka.Writer,
	analyticsSvc *analytics.Service,
	websocketHub *websocket.Hub,
) *WebhookHandler {
	return &WebhookHandler{
		rateLimiter:  rateLimiter,
		redisClient:  redisClient,
		kafkaWriter:  kafkaWriter,
		analyticsSvc: analyticsSvc,
		websocketHub: websocketHub,
	}
}

// ProcessWebhook handles incoming webhook messages
func (h *WebhookHandler) ProcessWebhook(c *fiber.Ctx) error {
	requestID := uuid.New().String()

	// Rate limiting
	if !h.rateLimiter.Allow() {
		return c.Status(429).JSON(fiber.Map{
			"error":      "Rate limit exceeded",
			"request_id": requestID,
		})
	}

	var message models.Message
	if err := c.BodyParser(&message); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":      "Invalid request body",
			"request_id": requestID,
		})
	}

	// Set request ID and timestamp
	message.ID = uuid.New().String()
	message.RequestID = requestID
	message.Timestamp = time.Now()

	// Validate message
	if err := h.validateMessage(message); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":      err.Error(),
			"request_id": requestID,
		})
	}

	// Process message asynchronously
	go h.processMessageAsync(message)

	return c.JSON(fiber.Map{
		"status":     "accepted",
		"message_id": message.ID,
		"request_id": requestID,
	})
}

// validateMessage validates the incoming message
func (h *WebhookHandler) validateMessage(message models.Message) error {
	if message.Type == "" {
		return fiber.NewError(400, "Message type is required")
	}
	if message.From == "" {
		return fiber.NewError(400, "From field is required")
	}
	if message.To == "" {
		return fiber.NewError(400, "To field is required")
	}

	// Validate message type
	validTypes := []string{
		models.MessageTypeSMS,
		models.MessageTypeVoice,
		models.MessageTypeEmail,
		models.MessageTypeWebRTC,
	}
	
	isValidType := false
	for _, validType := range validTypes {
		if message.Type == validType {
			isValidType = true
			break
		}
	}
	
	if !isValidType {
		return fiber.NewError(400, "Invalid message type")
	}

	// Validate status
	validStatuses := []string{
		models.MessageStatusSent,
		models.MessageStatusDelivered,
		models.MessageStatusFailed,
	}
	
	isValidStatus := false
	for _, validStatus := range validStatuses {
		if message.Status == validStatus {
			isValidStatus = true
			break
		}
	}
	
	if !isValidStatus {
		return fiber.NewError(400, "Invalid message status")
	}

	return nil
}

// processMessageAsync processes the message asynchronously
func (h *WebhookHandler) processMessageAsync(message models.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Store in Redis for caching
	messageJSON, _ := json.Marshal(message)
	h.redisClient.Set(ctx, "message:"+message.ID, messageJSON, time.Hour)

	// Send to Kafka for processing
	h.kafkaWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(message.Type),
		Value: messageJSON,
	})

	// Update analytics
	alert := h.analyticsSvc.UpdateAnalytics(message)

	// Broadcast to WebSocket clients
	analytics := h.analyticsSvc.GetAnalyticsData()
	h.websocketHub.BroadcastAnalytics(analytics)

	// Broadcast alert if any
	if alert.ID != "" {
		h.websocketHub.BroadcastAlert(alert)
	}
}
