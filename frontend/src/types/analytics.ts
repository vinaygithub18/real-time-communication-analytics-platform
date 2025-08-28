export interface Message {
  id: string
  type: 'sms' | 'voice' | 'email' | 'webrtc'
  from: string
  to: string
  content: string
  status: 'sent' | 'delivered' | 'failed'
  carrier: string
  region: string
  cost: number
  duration?: number
  quality?: number
  timestamp: string
  request_id: string
}

export interface Alert {
  id: string
  type: 'error' | 'warning' | 'info'
  message: string
  timestamp: string
  severity: 'low' | 'medium' | 'high'
}

export interface AnalyticsData {
  total_messages: number
  success_rate: number
  total_cost: number
  messages_per_second: number
  by_carrier: Record<string, number>
  by_region: Record<string, number>
  by_type: Record<string, number>
  recent_messages: Message[]
  alerts: Alert[]
}
