package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHealthCheck(t *testing.T) {
	app := fiber.New()
	app.Get("/health", healthCheck)

	req := httptest.NewRequest("GET", "/health", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	
	assert.Contains(t, result, "status")
	assert.Equal(t, "healthy", result["status"])
}

func TestWebhookProcessing(t *testing.T) {
	app := fiber.New()
	app.Post("/webhook", processWebhook)

	message := Message{
		Type:    "sms",
		From:    "+1234567890",
		To:      "+0987654321",
		Content: "Test message",
		Status:  "sent",
		Carrier: "Verizon",
		Region:  "US-East",
		Cost:    0.01,
	}

	body, _ := json.Marshal(message)
	req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	
	assert.Contains(t, result, "status")
	assert.Equal(t, "accepted", result["status"])
	assert.Contains(t, result, "message_id")
}

func TestAnalyticsEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/analytics", getAnalyticsData)

	req := httptest.NewRequest("GET", "/analytics", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	
	assert.Contains(t, result, "data")
	assert.Contains(t, result, "request_id")
}

func TestRateLimiting(t *testing.T) {
	app := fiber.New()
	app.Post("/webhook", processWebhook)

	message := Message{
		Type:    "sms",
		From:    "+1234567890",
		To:      "+0987654321",
		Content: "Test message",
		Status:  "sent",
		Carrier: "Verizon",
		Region:  "US-East",
		Cost:    0.01,
	}

	body, _ := json.Marshal(message)

	// Send multiple requests rapidly to test rate limiting
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		
		resp, _ := app.Test(req)
		
		// Should not get rate limited for this number of requests
		assert.NotEqual(t, 429, resp.StatusCode)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/metrics", metrics)

	req := httptest.NewRequest("GET", "/metrics", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "text/plain", resp.Header.Get("Content-Type"))
}

// Benchmark tests for performance
func BenchmarkWebhookProcessing(b *testing.B) {
	app := fiber.New()
	app.Post("/webhook", processWebhook)

	message := Message{
		Type:    "sms",
		From:    "+1234567890",
		To:      "+0987654321",
		Content: "Test message",
		Status:  "sent",
		Carrier: "Verizon",
		Region:  "US-East",
		Cost:    0.01,
	}

	body, _ := json.Marshal(message)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		app.Test(req)
	}
}
