
import { AnalyticsData } from '../types/analytics'
import { MessageSquare, TrendingUp, DollarSign, Activity } from 'lucide-react'

interface MetricsGridProps {
  analytics: AnalyticsData
}

export function MetricsGrid({ analytics }: MetricsGridProps) {
  const metrics = [
    {
      title: 'Total Messages',
      value: analytics.total_messages.toLocaleString(),
      change: '+12.5%',
      changeType: 'positive' as const,
      icon: MessageSquare,
      color: 'text-primary-600',
      bgColor: 'bg-primary-50',
    },
    {
      title: 'Success Rate',
      value: `${(analytics.success_rate * 100).toFixed(1)}%`,
      change: '+2.1%',
      changeType: 'positive' as const,
      icon: TrendingUp,
      color: 'text-success-600',
      bgColor: 'bg-success-50',
    },
    {
      title: 'Total Cost',
      value: `$${analytics.total_cost.toFixed(2)}`,
      change: '+8.3%',
      changeType: 'negative' as const,
      icon: DollarSign,
      color: 'text-warning-600',
      bgColor: 'bg-warning-50',
    },
    {
      title: 'Messages/Second',
      value: analytics.messages_per_second.toFixed(1),
      change: '+15.2%',
      changeType: 'positive' as const,
      icon: Activity,
      color: 'text-error-600',
      bgColor: 'bg-error-50',
    },
  ]

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      {metrics.map((metric, index) => (
        <div key={index} className="metric-card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-gray-600">{metric.title}</p>
              <p className="text-2xl font-bold text-gray-900 mt-1">{metric.value}</p>
              <div className="flex items-center mt-2">
                <span
                  className={`text-sm font-medium ${
                    metric.changeType === 'positive' ? 'text-success-600' : 'text-error-600'
                  }`}
                >
                  {metric.change}
                </span>
                <span className="text-sm text-gray-500 ml-1">from last hour</span>
              </div>
            </div>
            <div className={`p-3 rounded-lg ${metric.bgColor}`}>
              <metric.icon className={`h-6 w-6 ${metric.color}`} />
            </div>
          </div>
        </div>
      ))}
    </div>
  )
}
