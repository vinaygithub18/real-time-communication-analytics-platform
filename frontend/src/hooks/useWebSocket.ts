import { useState, useEffect, useRef } from 'react'

interface UseWebSocketReturn {
  data: string | null
  error: string | null
  isConnected: boolean
  sendMessage: (message: string) => void
}

export function useWebSocket(url: string): UseWebSocketReturn {
  const [data, setData] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [isConnected, setIsConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimeoutRef = useRef<number | null>(null)

  useEffect(() => {
    const connect = () => {
      try {
        const ws = new WebSocket(url)
        wsRef.current = ws

        ws.onopen = () => {
          setIsConnected(true)
          setError(null)
          console.log('WebSocket connected')
        }

        ws.onmessage = (event) => {
          setData(event.data)
        }

        ws.onclose = () => {
          setIsConnected(false)
          console.log('WebSocket disconnected')
          
          // Attempt to reconnect after 5 seconds
          if (reconnectTimeoutRef.current) {
            clearTimeout(reconnectTimeoutRef.current)
          }
          reconnectTimeoutRef.current = setTimeout(() => {
            connect()
          }, 5000)
        }

        ws.onerror = (event) => {
          setError('WebSocket error occurred')
          console.error('WebSocket error:', event)
        }
      } catch (err) {
        setError('Failed to connect to WebSocket')
        console.error('WebSocket connection error:', err)
      }
    }

    connect()

    return () => {
      if (wsRef.current) {
        wsRef.current.close()
      }
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current)
      }
    }
  }, [url])

  const sendMessage = (message: string) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(message)
    }
  }

  return {
    data,
    error,
    isConnected,
    sendMessage,
  }
}
