import { AnalyticsData } from '../types/analytics'

export const mockAnalyticsData: AnalyticsData = {
  total_messages: 1250,
  success_rate: 0.96,
  total_cost: 12.50,
  messages_per_second: 2.1,
  by_carrier: {
    "Verizon": 450,
    "AT&T": 380,
    "T-Mobile": 320,
    "Other": 100
  },
  by_region: {
    "US-East": 500,
    "US-West": 400,
    "US-Central": 350
  },
  by_type: {
    "sms": 800,
    "voice": 300,
    "email": 100,
    "webrtc": 50
  },
  recent_messages: [
    {
      id: "msg-001",
      type: "sms",
      from: "+1234567890",
      to: "+0987654321",
      content: "Hello from demo mode!",
      status: "delivered",
      carrier: "Verizon",
      region: "US-East",
      cost: 0.01,
      timestamp: new Date().toISOString(),
      request_id: "req-001"
    },
    {
      id: "msg-002",
      type: "voice",
      from: "+1234567890",
      to: "+0987654321",
      content: "Voice call",
      status: "sent",
      carrier: "AT&T",
      region: "US-West",
      cost: 0.05,
      duration: 120,
      quality: 0.95,
      timestamp: new Date(Date.now() - 60000).toISOString(),
      request_id: "req-002"
    },
    {
      id: "msg-003",
      type: "email",
      from: "sender@example.com",
      to: "recipient@example.com",
      content: "Email notification",
      status: "delivered",
      carrier: "Other",
      region: "US-Central",
      cost: 0.001,
      timestamp: new Date(Date.now() - 120000).toISOString(),
      request_id: "req-003"
    }
  ],
  alerts: [
    {
      id: "alert-001",
      type: "info",
      message: "Demo mode active - showing mock data",
      timestamp: new Date().toISOString(),
      severity: "low"
    },
    {
      id: "alert-002",
      type: "warning",
      message: "High message volume detected",
      timestamp: new Date(Date.now() - 300000).toISOString(),
      severity: "medium"
    }
  ]
}
