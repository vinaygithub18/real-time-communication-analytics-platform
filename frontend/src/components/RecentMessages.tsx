
import { Message } from '../types/analytics'
import { MessageSquare, Phone, Mail, Video, Clock } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'

interface RecentMessagesProps {
  messages: Message[]
}

export function RecentMessages({ messages }: RecentMessagesProps) {
  const getMessageIcon = (type: string) => {
    switch (type) {
      case 'sms':
        return <MessageSquare className="h-4 w-4" />
      case 'voice':
        return <Phone className="h-4 w-4" />
      case 'email':
        return <Mail className="h-4 w-4" />
      case 'webrtc':
        return <Video className="h-4 w-4" />
      default:
        return <MessageSquare className="h-4 w-4" />
    }
  }

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'delivered':
        return 'status-success'
      case 'sent':
        return 'status-info'
      case 'failed':
        return 'status-error'
      default:
        return 'status-warning'
    }
  }

  return (
    <div className="card">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-gray-900">Recent Messages</h3>
        <button className="text-sm text-primary-600 hover:text-primary-700 font-medium">
          View All
        </button>
      </div>

      <div className="space-y-3">
        {messages.length > 0 ? (
          messages.slice(0, 10).map((message) => (
            <div key={message.id} className="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg">
              <div className="flex-shrink-0">
                <div className="p-2 bg-white rounded-lg shadow-sm">
                  {getMessageIcon(message.type)}
                </div>
              </div>
              
              <div className="flex-1 min-w-0">
                <div className="flex items-center justify-between">
                  <p className="text-sm font-medium text-gray-900 truncate">
                    {message.from} → {message.to}
                  </p>
                  <span className={`status-indicator ${getStatusColor(message.status)}`}>
                    {message.status}
                  </span>
                </div>
                
                <p className="text-sm text-gray-600 truncate mt-1">
                  {message.content}
                </p>
                
                <div className="flex items-center justify-between mt-2">
                  <div className="flex items-center space-x-4 text-xs text-gray-500">
                    <span>{message.carrier}</span>
                    <span>{message.region}</span>
                    {message.cost > 0 && <span>${message.cost.toFixed(4)}</span>}
                  </div>
                  
                  <div className="flex items-center space-x-1 text-xs text-gray-500">
                    <Clock className="h-3 w-3" />
                    <span>
                      {formatDistanceToNow(new Date(message.timestamp), { addSuffix: true })}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          ))
        ) : (
          <div className="text-center py-8">
            <MessageSquare className="h-12 w-12 text-gray-400 mx-auto mb-4" />
            <p className="text-gray-500">No recent messages</p>
            <p className="text-sm text-gray-400">Messages will appear here as they are processed</p>
          </div>
        )}
      </div>
    </div>
  )
}
