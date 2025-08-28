import { useState, useEffect } from 'react'
import { AnalyticsDashboard } from './components/AnalyticsDashboard'
import { Header } from './components/Header'
import { Sidebar } from './components/Sidebar'
import { useWebSocket } from './hooks/useWebSocket'
import { AnalyticsData } from './types/analytics'
import { mockAnalyticsData } from './data/mockData'
import { toast } from 'react-hot-toast'

function App() {
  const [analytics, setAnalytics] = useState<AnalyticsData | null>(null)
  const [isConnected, setIsConnected] = useState(false)
  const [isLoading, setIsLoading] = useState(true)
  const [hasError, setHasError] = useState(false)
  
  // WebSocket connection
  const { data, error } = useWebSocket(
    import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws'
  )
  
  // Handle WebSocket data updates
  useEffect(() => {
    if (data) {
      try {
        const parsedData = JSON.parse(data)
        setAnalytics(parsedData)
        setIsConnected(true)
        setHasError(false)
      } catch (err) {
        console.error('Failed to parse WebSocket data:', err)
      }
    }
  }, [data])
  
  // Handle WebSocket errors
  useEffect(() => {
    if (error) {
      console.error('WebSocket connection failed:', error)
      setIsConnected(false)
      setHasError(true)
    }
  }, [error])
  
  // Initial data fetch
  useEffect(() => {
    const fetchInitialData = async () => {
      try {
        setIsLoading(true)
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080'
        const response = await fetch(`${apiUrl}/analytics`)
        
        if (response.ok) {
          const result = await response.json()
          setAnalytics(result.data)
          setHasError(false)
        } else {
          console.error('API response not ok:', response.status)
          setHasError(true)
        }
      } catch (err) {
        console.error('Failed to fetch initial data:', err)
        setHasError(true)
      } finally {
        setIsLoading(false)
      }
    }
    
    fetchInitialData()
  }, [])
  
  return (
    <div className="min-h-screen bg-gray-50">
      <Header isConnected={isConnected} />
      <div className="flex">
        <Sidebar />
        <main className="flex-1 p-6">
          {isLoading ? (
            <div className="flex items-center justify-center h-64">
              <div className="text-center">
                <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
                <p className="text-gray-600">Loading analytics data...</p>
              </div>
            </div>
          ) : hasError ? (
            <div className="flex items-center justify-center h-64">
              <div className="text-center max-w-md">
                <div className="w-16 h-16 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-4">
                  <svg className="w-8 h-8 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16.5c-.77.833.192 2.5 1.732 2.5z" />
                  </svg>
                </div>
                <h3 className="text-lg font-semibold text-gray-900 mb-2">Connection Error</h3>
                <p className="text-gray-600 mb-4">
                  Unable to connect to the analytics backend. This might be due to authentication protection or network issues.
                </p>
                <div className="space-y-2 text-sm text-gray-500">
                  <p>• Backend URL: {import.meta.env.VITE_API_URL || 'Not configured'}</p>
                  <p>• WebSocket URL: {import.meta.env.VITE_WS_URL || 'Not configured'}</p>
                </div>
                <div className="flex gap-3 mt-4">
                  <button 
                    onClick={() => window.location.reload()} 
                    className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
                  >
                    Retry Connection
                  </button>
                  <button 
                    onClick={() => {
                      setAnalytics(mockAnalyticsData)
                      setHasError(false)
                      setIsConnected(true)
                      toast.success('Demo mode activated!')
                    }} 
                    className="px-4 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700 transition-colors"
                  >
                    Try Demo Mode
                  </button>
                </div>
              </div>
            </div>
          ) : analytics ? (
            <AnalyticsDashboard analytics={analytics} />
          ) : (
            <div className="flex items-center justify-center h-64">
              <div className="text-center">
                <div className="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
                  <svg className="w-8 h-8 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                  </svg>
                </div>
                <p className="text-gray-600">No analytics data available</p>
              </div>
            </div>
          )}
        </main>
      </div>
    </div>
  )
}

export default App
