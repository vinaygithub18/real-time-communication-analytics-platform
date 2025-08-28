
import { Wifi, WifiOff, Bell, Settings } from 'lucide-react'

interface HeaderProps {
  isConnected: boolean
}

export function Header({ isConnected }: HeaderProps) {
  return (
    <header className="bg-white shadow-sm border-b border-gray-200">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between items-center h-16">
          <div className="flex items-center">
            <h1 className="text-xl font-semibold text-gray-900">
              Real-Time Communication Analytics
            </h1>
          </div>
          
          <div className="flex items-center space-x-4">
            {/* Connection Status */}
            <div className="flex items-center space-x-2">
              {isConnected ? (
                <>
                  <Wifi className="h-4 w-4 text-success-500" />
                  <span className="text-sm text-success-700">Connected</span>
                </>
              ) : (
                <>
                  <WifiOff className="h-4 w-4 text-error-500" />
                  <span className="text-sm text-error-700">Disconnected</span>
                </>
              )}
            </div>
            
            {/* Notifications */}
            <button className="p-2 text-gray-400 hover:text-gray-500 transition-colors">
              <Bell className="h-5 w-5" />
            </button>
            
            {/* Settings */}
            <button className="p-2 text-gray-400 hover:text-gray-500 transition-colors">
              <Settings className="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>
    </header>
  )
}
