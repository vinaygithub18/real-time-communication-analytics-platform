
import { AnalyticsData } from '../types/analytics'
import { MetricsGrid } from './MetricsGrid'
import { ChartsSection } from './ChartsSection'
import { RecentMessages } from './RecentMessages'
import { AlertsPanel } from './AlertsPanel'

interface AnalyticsDashboardProps {
  analytics: AnalyticsData
}

export function AnalyticsDashboard({ analytics }: AnalyticsDashboardProps) {
  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div>
        <h2 className="text-2xl font-bold text-gray-900">Analytics Dashboard</h2>
        <p className="text-gray-600">Real-time communication analytics and insights</p>
      </div>

      {/* Metrics Grid */}
      <MetricsGrid analytics={analytics} />

      {/* Charts Section */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartsSection analytics={analytics} />
        <AlertsPanel alerts={analytics.alerts} />
      </div>

      {/* Recent Messages */}
      <RecentMessages messages={analytics.recent_messages} />
    </div>
  )
}
