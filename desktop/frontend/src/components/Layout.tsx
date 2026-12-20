import { useState, useEffect } from 'react'
import { Outlet, NavLink, useLocation } from 'react-router-dom'
import {
  LayoutDashboard,
  Server,
  Monitor,
  Briefcase,
  Shield,
  Activity,
  Settings,
  ChevronLeft,
  Bell,
  Moon,
  Sun,
  Menu,
  X,
  Search,
  ChevronDown,
  LogOut,
  User,
  Zap,
  Brain,
  Network,
  Cpu,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

const navigation = [
  { name: 'Overview', href: '/overview', icon: LayoutDashboard },
  { name: 'Cluster', href: '/cluster', icon: Server },
  { name: 'Computers', href: '/computers', icon: Monitor },
  { name: 'Jobs', href: '/jobs', icon: Briefcase },
  { name: 'Runtimes', href: '/runtimes', icon: Cpu },
  { name: 'Adapters', href: '/adapters', icon: Shield },
  { name: 'Applications', href: '/applications', icon: Zap },
  { name: 'Workload Intelligence', href: '/workload-intelligence', icon: Brain },
  { name: 'Distribution Control', href: '/distribution', icon: Network },
  { name: 'Activity', href: '/activity', icon: Activity },
  { name: 'Security', href: '/security', icon: Settings },
]

export function Layout() {
  const location = useLocation()
  const {
    sidebarCollapsed,
    toggleSidebar,
    theme,
    setTheme,
    notifications,
    unreadNotifications,
    clusterStatus,
  } = useAppStore()

  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false)
  const [notificationsOpen, setNotificationsOpen] = useState(false)
  const [userMenuOpen, setUserMenuOpen] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')

  useEffect(() => {
    document.documentElement.classList.remove('light', 'dark')
    if (theme === 'dark' || (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.add('light')
    }
  }, [theme])

  const handleNotificationClick = (notification: { id: string; read: boolean; title: string; message: string; timestamp: number; type: string }) => {
    console.log('Notification clicked:', notification)
  }

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
  }

  return (
    <div className="min-h-screen bg-surface-50 dark:bg-surface-950 flex">
      {mobileSidebarOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40 lg:hidden"
          onClick={() => setMobileSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      <aside
        className={cn(
          'fixed lg:static inset-y-0 left-0 z-50 bg-white dark:bg-surface-900 border-r border-surface-200 dark:border-surface-700 transition-all duration-300 ease-in-out',
          sidebarCollapsed ? 'w-16' : 'w-64',
          mobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
        )}
        aria-label="Main navigation"
      >
        <div className={cn('flex items-center justify-between h-16 px-4 border-b border-surface-200 dark:border-surface-700', sidebarCollapsed && 'justify-center')}>
          {!sidebarCollapsed && (
            <NavLink to="/overview" className="flex items-center gap-2">
              <div className="w-8 h-8 bg-primary-600 rounded-lg flex items-center justify-center">
                <Server className="w-5 h-5 text-white" />
              </div>
              <span className="font-semibold text-lg text-surface-900 dark:text-white">NEURON</span>
            </NavLink>
          )}
          {sidebarCollapsed && (
            <NavLink to="/overview" className="p-2" aria-label="NEURON Home">
              <Server className="w-6 h-6 text-primary-600" />
            </NavLink>
          )}
          {!sidebarCollapsed && (
            <button
              onClick={toggleSidebar}
              className="p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors"
              aria-label="Collapse sidebar"
            >
              <ChevronLeft className="w-5 h-5 text-surface-500" />
            </button>
          )}
        </div>

        <nav className="flex-1 overflow-y-auto p-3 space-y-1" aria-label="Main navigation">
          {navigation.map((item) => {
            const isActive = location.pathname === item.href
            return (
              <NavLink
                key={item.name}
                to={item.href}
                className={({ isActive: isActiveProp }) => cn(
                  'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-150',
                  sidebarCollapsed ? 'justify-center px-2' : '',
                  isActiveProp
                    ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'text-surface-600 hover:bg-surface-100 hover:text-surface-900 dark:text-surface-400 dark:hover:bg-surface-800 dark:hover:text-white'
                )}
                aria-current={isActive ? 'page' : undefined}
                title={sidebarCollapsed ? item.name : undefined}
              >
                <item.icon className="w-5 h-5 flex-shrink-0" aria-hidden="true" />
                {!sidebarCollapsed && <span>{item.name}</span>}
              </NavLink>
            )
          })}
        </nav>

        <div className="p-3 border-t border-surface-200 dark:border-surface-700">
          <div className="flex items-center gap-3 p-2 rounded-lg bg-surface-50 dark:bg-surface-800/50">
            <div className="w-8 h-8 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center">
              <Server className="w-5 h-5 text-primary-600 dark:text-primary-400" />
            </div>
            {!sidebarCollapsed && (
              <div className="flex-1 min-w-0">
                <p className="text-xs font-medium text-surface-900 dark:text-white truncate">Local Cluster</p>
                <p className="text-xs text-surface-500 truncate">
                  {clusterStatus?.onlineWorkers || 0} workers â€¢ {clusterStatus?.activeJobs || 0} active jobs
                </p>
              </div>
            )}
          </div>
        </div>
      </aside>

      {mobileSidebarOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40 lg:hidden"
          onClick={() => setMobileSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      <button
        className="lg:hidden fixed top-4 left-4 z-50 p-2 bg-white dark:bg-surface-900 rounded-lg shadow-lg border border-surface-200 dark:border-surface-700"
        onClick={() => setMobileSidebarOpen(true)}
        aria-label="Open menu"
      >
        <Menu className="w-6 h-6 text-surface-700 dark:text-surface-300" />
      </button>

      <main className={cn('flex-1 lg:ml-0 transition-all duration-300', sidebarCollapsed ? 'lg:ml-16' : 'lg:ml-64')}>
        <header className="sticky top-0 z-30 bg-white/80 dark:bg-surface-900/80 backdrop-blur-sm border-b border-surface-200 dark:border-surface-700">
          <div className="flex items-center justify-between h-16 px-4 lg:px-6">
            <div className="flex-1 lg:flex-none max-w-md">
              <form onSubmit={handleSearch} className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" aria-hidden="true" />
                <input
                  type="search"
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder="Search jobs, workers, adapters..."
                  className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
                  aria-label="Search"
                />
              </form>
            </div>

            <div className="flex items-center gap-2 ml-auto">
              <button
                onClick={() => setTheme(theme === 'dark' ? 'light' : theme === 'light' ? 'system' : 'dark')}
                className="p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors"
                aria-label={theme === 'dark' ? 'Switch to light mode' : theme === 'light' ? 'Switch to system theme' : 'Switch to dark mode'}
              >
                {theme === 'dark' ? (
                  <Sun className="w-5 h-5 text-yellow-500" />
                ) : theme === 'light' ? (
                  <Monitor className="w-5 h-5 text-surface-600" />
                ) : (
                  <Moon className="w-5 h-5 text-surface-600" />
                )}
              </button>

              <div className="relative">
                <button
                  onClick={() => setNotificationsOpen(!notificationsOpen)}
                  className="relative p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors"
                  aria-label={`Notifications${unreadNotifications > 0 ? ` (${unreadNotifications} unread)` : ''}`}
                >
                  <Bell className="w-5 h-5 text-surface-600 dark:text-surface-400" />
                  {unreadNotifications > 0 && (
                    <span className="absolute -top-1 -right-1 w-5 h-5 bg-red-500 text-white text-xs font-medium rounded-full flex items-center justify-center">
                      {unreadNotifications > 9 ? '9+' : unreadNotifications}
                    </span>
                  )}
                </button>

                {notificationsOpen && (
                  <div className="absolute right-0 mt-2 w-80 bg-white dark:bg-surface-900 rounded-lg shadow-lg border border-surface-200 dark:border-surface-700 py-1 z-50">
                    <div className="px-4 py-3 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                      <h3 className="font-semibold text-surface-900 dark:text-white">Notifications</h3>
                      <button
                        onClick={() => setNotificationsOpen(false)}
                        className="p-1 rounded hover:bg-surface-100 dark:hover:bg-surface-800"
                        aria-label="Close notifications"
                      >
                        <X className="w-4 h-4 text-surface-500" />
                      </button>
                    </div>
                    <div className="max-h-96 overflow-y-auto">
                      {notifications.length === 0 ? (
                        <div className="px-4 py-8 text-center text-surface-500 text-sm">
                          No notifications
                        </div>
                      ) : (
                        notifications.slice(0, 10).map((notification) => (
                          <button
                            key={notification.id}
                            onClick={() => handleNotificationClick(notification)}
                            className={cn(
                              'w-full px-4 py-3 text-left hover:bg-surface-50 dark:hover:bg-surface-800/50 border-b border-surface-100 dark:border-surface-800',
                              !notification.read && 'bg-blue-50 dark:bg-blue-900/20'
                            )}
                          >
                            <div className="flex items-start gap-3">
                              <div className={cn(
                                'w-2 h-2 rounded-full mt-1.5 flex-shrink-0',
                                notification.type === 'success' && 'bg-green-500',
                                notification.type === 'error' && 'bg-red-500',
                                notification.type === 'warning' && 'bg-yellow-500',
                                notification.type === 'info' && 'bg-blue-500'
                              )} />
                              <div className="flex-1 min-w-0">
                                <p className="text-sm font-medium text-surface-900 dark:text-white">{notification.title}</p>
                                <p className="text-sm text-surface-600 dark:text-surface-400 truncate">{notification.message}</p>
                                <p className="text-xs text-surface-400 mt-1">
                                  {new Date(notification.timestamp).toLocaleTimeString()}
                                </p>
                              </div>
                            </div>
                          </button>
                        ))
                      )}
                    </div>
                    <div className="px-4 py-2 border-t border-surface-200 dark:border-surface-700">
                      <button className="text-sm text-primary-600 hover:text-primary-700 font-medium w-full text-left">
                        View all notifications
                      </button>
                    </div>
                  </div>
                )}
              </div>

              <div className="relative">
                <button
                  onClick={() => setUserMenuOpen(!userMenuOpen)}
                  className="flex items-center gap-2 p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800 transition-colors"
                  aria-label="User menu"
                >
                  <div className="w-8 h-8 bg-primary-100 dark:bg-primary-900/30 rounded-full flex items-center justify-center">
                    <Server className="w-5 h-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <span className="hidden sm:block text-sm font-medium text-surface-700 dark:text-surface-300">Admin</span>
                  <ChevronDown className="w-4 h-4 text-surface-500" />
                </button>

                {userMenuOpen && (
                  <div className="absolute right-0 mt-2 w-48 bg-white dark:bg-surface-900 rounded-lg shadow-lg border border-surface-200 dark:border-surface-700 py-1 z-50">
                    <div className="px-4 py-2 border-b border-surface-200 dark:border-surface-700">
                      <p className="text-sm font-medium text-surface-900 dark:text-white">Administrator</p>
                      <p className="text-xs text-surface-500">admin@neuron.local</p>
                    </div>
                    <button className="dropdown-item w-full flex items-center gap-2 px-4 py-2 text-sm hover:bg-surface-100 dark:hover:bg-surface-800">
                      <User className="w-4 h-4" />
                      Profile
                    </button>
                    <button className="dropdown-item w-full flex items-center gap-2 px-4 py-2 text-sm hover:bg-surface-100 dark:hover:bg-surface-800">
                      <Settings className="w-4 h-4" />
                      Settings
                    </button>
                    <div className="dropdown-divider border-t border-surface-200 dark:border-surface-700 my-1" />
                    <button className="dropdown-item w-full flex items-center gap-2 px-4 py-2 text-sm text-red-600 hover:bg-surface-100 dark:hover:bg-surface-800" onClick={() => window.runtime?.Quit?.()}>
                      <LogOut className="w-4 h-4" />
                      Sign out
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>
        </header>

        <div className="p-4 lg:p-6">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

export default Layout
