
import { AnalyticsData } from '../types/analytics'
import { PieChart, Pie, Cell, BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts'

interface ChartsSectionProps {
  analytics: AnalyticsData
}

export function ChartsSection({ analytics }: ChartsSectionProps) {
  // Prepare data for pie chart (by type)
  const typeData = Object.entries(analytics.by_type).map(([type, count]) => ({
    name: type.toUpperCase(),
    value: count,
  }))

  // Prepare data for bar chart (by carrier)
  const carrierData = Object.entries(analytics.by_carrier).map(([carrier, count]) => ({
    name: carrier,
    messages: count,
  }))

  const COLORS = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6']

  return (
    <div className="card">
      <h3 className="text-lg font-semibold text-gray-900 mb-4">Message Distribution</h3>
      
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Pie Chart - By Type */}
        <div>
          <h4 className="text-sm font-medium text-gray-700 mb-3">By Message Type</h4>
          <ResponsiveContainer width="100%" height={200}>
            <PieChart>
              <Pie
                data={typeData}
                cx="50%"
                cy="50%"
                labelLine={false}
                label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                outerRadius={80}
                fill="#8884d8"
                dataKey="value"
              >
                {typeData.map((_, index) => (
                  <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                ))}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
        </div>

        {/* Bar Chart - By Carrier */}
        <div>
          <h4 className="text-sm font-medium text-gray-700 mb-3">By Carrier</h4>
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={carrierData}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="name" />
              <YAxis />
              <Tooltip />
              <Bar dataKey="messages" fill="#3b82f6" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* Region Distribution */}
      <div className="mt-6">
        <h4 className="text-sm font-medium text-gray-700 mb-3">By Region</h4>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          {Object.entries(analytics.by_region).map(([region, count]) => (
            <div key={region} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
              <span className="text-sm font-medium text-gray-700">{region}</span>
              <span className="text-sm font-bold text-gray-900">{count.toLocaleString()}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
