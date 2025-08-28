package analytics

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/google/uuid"
	"real-time-communication-analytics-platform/models"
)

// Service handles analytics operations
type Service struct {
	redisClient *redis.Client
	mutex       sync.RWMutex
	messageCount int64
	lastReset   time.Time
}

// NewService creates a new analytics service
func NewService(redisClient *redis.Client) *Service {
	return &Service{
		redisClient: redisClient,
		lastReset:   time.Now(),
	}
}

// GetAnalyticsData returns current analytics data
func (s *Service) GetAnalyticsData() models.AnalyticsData {
	ctx := context.Background()

	// Get cached analytics from Redis
	cached, err := s.redisClient.Get(ctx, "analytics").Result()
	if err == nil {
		var analytics models.AnalyticsData
		if json.Unmarshal([]byte(cached), &analytics) == nil {
			return analytics
		}
	}

	// Calculate analytics (simplified for demo)
	now := time.Now()
	successRate := 0.95 // Mock data
	if s.messageCount > 0 {
		successRate = 0.95 + (float64(now.UnixNano()%100) / 1000.0)
	}

	analytics := models.AnalyticsData{
		TotalMessages:     s.messageCount,
		SuccessRate:       successRate,
		TotalCost:         float64(s.messageCount) * 0.01,
		MessagesPerSecond: float64(s.messageCount) / time.Since(s.lastReset).Seconds(),
		ByCarrier: map[string]int64{
			"Verizon":  s.messageCount / 4,
			"AT&T":     s.messageCount / 4,
			"T-Mobile": s.messageCount / 4,
			"Other":    s.messageCount / 4,
		},
		ByRegion: map[string]int64{
			"US-East":    s.messageCount / 3,
			"US-West":    s.messageCount / 3,
			"US-Central": s.messageCount / 3,
		},
		ByType: map[string]int64{
			"sms":    s.messageCount / 2,
			"voice":  s.messageCount / 4,
			"email":  s.messageCount / 4,
			"webrtc": 0,
		},
		RecentMessages: []models.Message{},
		Alerts: []models.Alert{
			{
				ID:        uuid.New().String(),
				Type:      models.AlertTypeInfo,
				Message:   "System running normally",
				Timestamp: now,
				Severity:  models.AlertSeverityLow,
			},
		},
	}

	// Cache analytics
	analyticsJSON, _ := json.Marshal(analytics)
	s.redisClient.Set(ctx, "analytics", analyticsJSON, time.Minute)

	return analytics
}

// UpdateAnalytics updates analytics with a new message
func (s *Service) UpdateAnalytics(message models.Message) models.Alert {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.messageCount++

	// Reset counter every hour
	if time.Since(s.lastReset) > time.Hour {
		s.messageCount = 1
		s.lastReset = time.Now()
	}

	// Check for alerts
	if message.Status == models.MessageStatusFailed {
		alert := models.Alert{
			ID:        uuid.New().String(),
			Type:      models.AlertTypeError,
			Message:   "Message delivery failed: " + message.ID,
			Timestamp: time.Now(),
			Severity:  models.AlertSeverityHigh,
		}
		return alert
	}

	return models.Alert{}
}

// GetMessageCount returns the current message count
func (s *Service) GetMessageCount() int64 {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.messageCount
}

// GetMessagesPerSecond returns the current messages per second rate
func (s *Service) GetMessagesPerSecond() float64 {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return float64(s.messageCount) / time.Since(s.lastReset).Seconds()
}

// GetSuccessRate returns the current success rate
func (s *Service) GetSuccessRate() float64 {
	return 0.95 // Mock data - in real implementation, this would be calculated from actual data
}
