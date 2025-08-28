package models

import "time"

// Message represents a communication message
type Message struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // sms, voice, email, webrtc
	From      string    `json:"from"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Status    string    `json:"status"` // sent, delivered, failed
	Carrier   string    `json:"carrier"`
	Region    string    `json:"region"`
	Cost      float64   `json:"cost"`
	Duration  int       `json:"duration,omitempty"`
	Quality   float64   `json:"quality,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"request_id"`
}

// AnalyticsData represents aggregated analytics
type AnalyticsData struct {
	TotalMessages     int64            `json:"total_messages"`
	SuccessRate       float64          `json:"success_rate"`
	TotalCost         float64          `json:"total_cost"`
	MessagesPerSecond float64          `json:"messages_per_second"`
	ByCarrier         map[string]int64 `json:"by_carrier"`
	ByRegion          map[string]int64 `json:"by_region"`
	ByType            map[string]int64 `json:"by_type"`
	RecentMessages    []Message        `json:"recent_messages"`
	Alerts            []Alert          `json:"alerts"`
}

// Alert represents system alerts
type Alert struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // error, warning, info
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Severity  string    `json:"severity"`
}

// MessageType constants
const (
	MessageTypeSMS    = "sms"
	MessageTypeVoice  = "voice"
	MessageTypeEmail  = "email"
	MessageTypeWebRTC = "webrtc"
)

// MessageStatus constants
const (
	MessageStatusSent      = "sent"
	MessageStatusDelivered = "delivered"
	MessageStatusFailed    = "failed"
)

// AlertType constants
const (
	AlertTypeError   = "error"
	AlertTypeWarning = "warning"
	AlertTypeInfo    = "info"
)

// AlertSeverity constants
const (
	AlertSeverityLow    = "low"
	AlertSeverityMedium = "medium"
	AlertSeverityHigh   = "high"
)
