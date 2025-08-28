package handlers

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"real-time-communication-analytics-platform/analytics"
)

// AnalyticsHandler handles analytics endpoints
type AnalyticsHandler struct {
	analyticsSvc *analytics.Service
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(analyticsSvc *analytics.Service) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsSvc: analyticsSvc,
	}
}

// GetAnalytics returns analytics data
func (h *AnalyticsHandler) GetAnalytics(c *fiber.Ctx) error {
	requestID := uuid.New().String()

	analytics := h.analyticsSvc.GetAnalyticsData()

	return c.JSON(fiber.Map{
		"data":       analytics,
		"request_id": requestID,
	})
}

// GetMetrics returns Prometheus metrics
func (h *AnalyticsHandler) GetMetrics(c *fiber.Ctx) error {
	messageCount := h.analyticsSvc.GetMessageCount()
	messagesPerSecond := h.analyticsSvc.GetMessagesPerSecond()
	successRate := h.analyticsSvc.GetSuccessRate()

	metrics := `# HELP messages_total Total number of messages processed
# TYPE messages_total counter
messages_total %d

# HELP messages_per_second Current messages per second
# TYPE messages_per_second gauge
messages_per_second %f

# HELP success_rate Message delivery success rate
# TYPE success_rate gauge
success_rate %f
`
	metrics = fmt.Sprintf(metrics, messageCount, messagesPerSecond, successRate)

	c.Set("Content-Type", "text/plain")
	return c.SendString(metrics)
}
