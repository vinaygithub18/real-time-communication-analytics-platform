
import { Alert } from '../types/analytics'
import { AlertTriangle, Info, XCircle, Clock } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'

interface AlertsPanelProps {
  alerts: Alert[]
}

export function AlertsPanel({ alerts }: AlertsPanelProps) {
  const getAlertIcon = (type: string) => {
    switch (type) {
      case 'error':
        return <XCircle className="h-4 w-4 text-error-500" />
      case 'warning':
        return <AlertTriangle className="h-4 w-4 text-warning-500" />
      case 'info':
        return <Info className="h-4 w-4 text-primary-500" />
      default:
        return <Info className="h-4 w-4 text-gray-500" />
    }
  }

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'high':
        return 'border-error-200 bg-error-50'
      case 'medium':
        return 'border-warning-200 bg-warning-50'
      case 'low':
        return 'border-primary-200 bg-primary-50'
      default:
        return 'border-gray-200 bg-gray-50'
    }
  }

  return (
    <div className="card">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-gray-900">System Alerts</h3>
        <span className="text-sm text-gray-500">
          {alerts.length} active
        </span>
      </div>

      <div className="space-y-3">
        {alerts.length > 0 ? (
          alerts.slice(0, 5).map((alert) => (
            <div
              key={alert.id}
              className={`p-3 border rounded-lg ${getSeverityColor(alert.severity)}`}
            >
              <div className="flex items-start space-x-3">
                <div className="flex-shrink-0 mt-0.5">
                  {getAlertIcon(alert.type)}
                </div>
                
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-gray-900">
                    {alert.message}
                  </p>
                  
                  <div className="flex items-center space-x-2 mt-2">
                    <div className="flex items-center space-x-1 text-xs text-gray-500">
                      <Clock className="h-3 w-3" />
                      <span>
                        {formatDistanceToNow(new Date(alert.timestamp), { addSuffix: true })}
                      </span>
                    </div>
                    
                    <span
                      className={`status-indicator ${
                        alert.severity === 'high'
                          ? 'status-error'
                          : alert.severity === 'medium'
                          ? 'status-warning'
                          : 'status-info'
                      }`}
                    >
                      {alert.severity}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          ))
        ) : (
          <div className="text-center py-8">
            <Info className="h-12 w-12 text-gray-400 mx-auto mb-4" />
            <p className="text-gray-500">No active alerts</p>
            <p className="text-sm text-gray-400">System is running normally</p>
          </div>
        )}
      </div>

      {alerts.length > 5 && (
        <div className="mt-4 pt-4 border-t border-gray-200">
          <button className="text-sm text-primary-600 hover:text-primary-700 font-medium">
            View {alerts.length - 5} more alerts
          </button>
        </div>
      )}
    </div>
  )
}
