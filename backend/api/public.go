package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// PublicHandler handles public API requests
func PublicHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Route based on path
	switch r.URL.Path {
	case "/health":
		handleHealth(w, r)
	case "/analytics":
		handleAnalytics(w, r)
	case "/webhook":
		handleWebhook(w, r)
	case "/metrics":
		handleMetrics(w, r)
	default:
		handleNotFound(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   "1.0.0",
		"message":   "Modular backend is working!",
	}
	
	json.NewEncoder(w).Encode(response)
}

func handleAnalytics(w http.ResponseWriter, r *http.Request) {
	// Mock analytics data
	analytics := map[string]interface{}{
		"total_messages":     1250,
		"success_rate":       0.96,
		"total_cost":         12.50,
		"messages_per_second": 2.1,
		"by_carrier": map[string]int{
			"Verizon":  450,
			"AT&T":     380,
			"T-Mobile": 320,
			"Other":    100,
		},
		"by_region": map[string]int{
			"US-East":    500,
			"US-West":    400,
			"US-Central": 350,
		},
		"by_type": map[string]int{
			"sms":    800,
			"voice":  300,
			"email":  100,
			"webrtc": 50,
		},
		"recent_messages": []map[string]interface{}{
			{
				"id":        "msg-001",
				"type":      "sms",
				"from":      "+1234567890",
				"to":        "+0987654321",
				"content":   "Hello from deployed backend!",
				"status":    "delivered",
				"carrier":   "Verizon",
				"region":    "US-East",
				"cost":      0.01,
				"timestamp": time.Now().Format(time.RFC3339),
			},
		},
		"alerts": []map[string]interface{}{
			{
				"id":        "alert-001",
				"type":      "info",
				"message":   "System running normally",
				"timestamp": time.Now().Format(time.RFC3339),
				"severity":  "low",
			},
		},
	}

	response := map[string]interface{}{
		"data":       analytics,
		"request_id": "public-api",
	}

	json.NewEncoder(w).Encode(response)
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple webhook processing
	response := map[string]interface{}{
		"status":     "accepted",
		"message_id": "webhook-processed",
		"request_id": "public-api",
		"message":    "Webhook received successfully",
	}

	json.NewEncoder(w).Encode(response)
}

func handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	
	metrics := `# HELP messages_total Total number of messages processed
# TYPE messages_total counter
messages_total 1250

# HELP messages_per_second Current messages per second
# TYPE messages_per_second gauge
messages_per_second 2.1

# HELP success_rate Message delivery success rate
# TYPE success_rate gauge
success_rate 0.96
`
	
	w.Write([]byte(metrics))
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	response := map[string]interface{}{
		"error":      "Endpoint not found",
		"path":       r.URL.Path,
		"request_id": "public-api",
	}
	
	json.NewEncoder(w).Encode(response)
}
