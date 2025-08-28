
import { BarChart3, MessageSquare, Phone, Mail, Video, Settings, Activity } from 'lucide-react'

export function Sidebar() {
  const menuItems = [
    { icon: BarChart3, label: 'Dashboard', active: true },
    { icon: MessageSquare, label: 'SMS Analytics' },
    { icon: Phone, label: 'Voice Analytics' },
    { icon: Mail, label: 'Email Analytics' },
    { icon: Video, label: 'WebRTC Analytics' },
    { icon: Activity, label: 'Real-time Metrics' },
    { icon: Settings, label: 'Settings' },
  ]

  return (
    <aside className="w-64 bg-white shadow-sm border-r border-gray-200 min-h-screen">
      <nav className="mt-8">
        <ul className="space-y-2">
          {menuItems.map((item, index) => (
            <li key={index}>
              <a
                href="#"
                className={`flex items-center px-4 py-3 text-sm font-medium transition-colors ${
                  item.active
                    ? 'bg-primary-50 text-primary-700 border-r-2 border-primary-700'
                    : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'
                }`}
              >
                <item.icon className="h-5 w-5 mr-3" />
                {item.label}
              </a>
            </li>
          ))}
        </ul>
      </nav>
    </aside>
  )
}
