import React, { useState, useEffect, useCallback } from 'react'
import { NavLink, useLocation } from 'react-router-dom'
import {
  LayoutDashboard,
  Server,
  Briefcase,
  Activity,
  Settings,
  ChevronLeft,
  Bell,
  Moon,
  Menu,
  X,
  Search,
  ChevronDown,
  User,
  Play,
  Users,
  BarChart3,
  FileText,
  ArrowRight,
  Power,
  Monitor as MonitorIcon,
  HelpCircle,
  Sun,
} from 'lucide-react'

// SlidersHorizontal icon not in lucide-react, use Settings as fallback
const SlidersHorizontal = Settings

interface NavItem {
  name: string
  href: string
  icon: any
}

import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

const hostNavigation: NavItem[] = [
  { name: 'Overview', href: '/overview', icon: LayoutDashboard },
  { name: 'Workloads', href: '/workloads', icon: Briefcase },
  { name: 'Workers', href: '/workers', icon: Users },
  { name: 'Tasks', href: '/tasks', icon: Play },
  { name: 'Execution History', href: '/execution-history', icon: FileText },
  { name: 'Analytics', href: '/analytics', icon: BarChart3 },
  { name: 'Logs', href: '/logs', icon: Activity },
  { name: 'Notifications', href: '/notifications', icon: Bell },
  { name: 'Settings', href: '/settings', icon: Settings },
  { name: 'Profile & Device', href: '/profile', icon: User },
]

const workerNavigation: NavItem[] = [
  { name: 'Overview', href: '/overview', icon: LayoutDashboard },
  { name: 'My Tasks', href: '/my-tasks', icon: Play },
  { name: 'Resources', href: '/resources', icon: MonitorIcon },
  { name: 'Preferences', href: '/preferences', icon: SlidersHorizontal },
  { name: 'Execution History', href: '/execution-history', icon: FileText },
  { name: 'Logs & Diagnostics', href: '/logs', icon: Activity },
  { name: 'Settings', href: '/settings', icon: Settings },
  { name: 'Profile & Device', href: '/profile', icon: User },
]

export function Layout({ children }: { children?: React.ReactNode }) {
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
  const [commandPaletteOpen, setCommandPaletteOpen] = useState(false)
  const [role, setRole] = useState<'host' | 'worker' | null>(null)

  // Determine role from current view or cluster status
  useEffect(() => {
    const inferredRole = clusterStatus?.coordinatorState !== 'Offline' && clusterStatus?.coordinatorState !== '' ? 'host' : 'worker'
    if (!role) setRole(inferredRole)
  }, [clusterStatus, role])

  const navigation = role === 'host' ? hostNavigation : workerNavigation

  useEffect(() => {
    document.documentElement.classList.remove('light', 'dark')
    document.documentElement.classList.add('bg-[#0B0714]')
    if (theme === 'dark' || (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.add('light')
    }
  }, [theme])

  const handleCommandPalette = useCallback((e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
      e.preventDefault()
      setCommandPaletteOpen(!commandPaletteOpen)
    }
  }, [commandPaletteOpen])

  useEffect(() => {
    window.addEventListener('keydown', handleCommandPalette)
    return () => window.removeEventListener('keydown', handleCommandPalette)
  }, [handleCommandPalette])

  const handleNotificationClick = (notification: { id: string; read: boolean; title: string; message: string; timestamp: number; type: string }) => {
    console.log('Notification clicked:', notification)
  }

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
  }

  const handleRoleSwitch = () => {
    setRole(prev => prev === 'host' ? 'worker' : 'host')
  }

  return (
    <div className="min-h-screen bg-[#0B0714] text-white flex overflow-hidden">
      {/* Command Palette Overlay */}
      {commandPaletteOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm" onClick={() => setCommandPaletteOpen(false)}>
          <div className="bg-[#151021] border border-[#2A1F3F] rounded-2xl shadow-2xl w-full max-w-lg p-6 animate-in">
            <h2 className="text-lg font-semibold text-white mb-4">Command Palette</h2>
            <p className="text-xs text-[#A1A1AA] mb-4">Ctrl+K</p>
            <div className="space-y-2">
              <button className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors flex items-center justify-between">
                <span>New Workload</span>
                <span className="text-[#A855F7]">Ctrl+N</span>
              </button>
              <button className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors flex items-center justify-between">
                <span>Add Worker</span>
                <span className="text-[#A855F7]">Ctrl+W</span>
              </button>
              {role === 'host' && (
                <button className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors flex items-center justify-between">
                  <span>Start Cluster</span>
                  <span className="text-[#A855F7]">Ctrl+S</span>
                </button>
              )}
              {role === 'host' && (
                <button className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors flex items-center justify-between">
                  <span>Stop Cluster</span>
                  <span className="text-[#A855F7]">Ctrl+Shift+S</span>
                </button>
              )}
              <button className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors flex items-center justify-between">
                <span>Open Analytics</span>
                <span className="text-[#A855F7]">Ctrl+A</span>
              </button>
            </div>
            <p className="mt-4 text-xs text-[#6B6B6B]">Press Escape to close</p>
          </div>
        </div>
      )}

      {/* Mobile Backdrop */}
      {mobileSidebarOpen && (
        <div
          className="fixed inset-0 bg-black/60 z-40 lg:hidden"
          onClick={() => setMobileSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed lg:static inset-y-0 left-0 z-50 bg-[#151021] border-r border-[#2A1F3F] transition-all duration-300 ease-in-out',
          sidebarCollapsed ? 'w-20' : 'w-72',
          mobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
        )}
        aria-label="Main navigation"
      >
        <div className={cn('flex items-center justify-between h-16 px-4 border-b border-[#2A1F3F]', sidebarCollapsed && 'justify-center')}>
          {!sidebarCollapsed && (
            <NavLink to="/overview" className="flex items-center gap-3">
              <div className="w-10 h-10 bg-gradient-to-br from-[#A855F7] to-[#7C3AED] rounded-xl flex items-center justify-center shadow-lg">
                <Server className="w-5 h-5 text-white" />
              </div>
              <span className="font-semibold text-lg text-white tracking-tight">NEURON</span>
            </NavLink>
          )}
          {sidebarCollapsed && (
            <NavLink to="/overview" className="p-2.5" aria-label="NEURON Home">
              <div className="w-8 h-8 bg-gradient-to-br from-[#A855F7] to-[#7C3AED] rounded-lg flex items-center justify-center shadow-lg">
                <Server className="w-5 h-5 text-white" />
              </div>
            </NavLink>
          )}
          {!sidebarCollapsed && (
            <button
              onClick={toggleSidebar}
              className="p-2 rounded-lg hover:bg-[#2A1F3F] transition-colors"
              aria-label="Collapse sidebar"
            >
              <ChevronLeft className="w-5 h-5 text-[#A1A1AA]" />
            </button>
          )}
        </div>

        <nav className="flex-1 overflow-y-auto p-3 space-y-0.5" aria-label="Main navigation">
          {navigation.map((item) => {
            const isActive = location.pathname === item.href
            return (
              <NavLink
                key={item.name}
                to={item.href}
                className={({ isActive: isActiveProp }) => cn(
                  'flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium transition-all duration-150',
                  sidebarCollapsed ? 'justify-center px-2' : '',
                  isActiveProp
                    ? 'bg-[#7C3AED] text-white font-semibold shadow-lg'
                    : 'text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors'
                )}
                aria-current={isActive ? 'page' : undefined}
                title={sidebarCollapsed ? item.name : undefined}
              >
                {(() => {
                  const Icon = item.icon as React.ComponentType<any>
                  return React.createElement(Icon, { className: "w-5 h-5 flex-shrink-0", "aria-hidden": true })
                })()}
                {!sidebarCollapsed && <span>{item.name}</span>}
              </NavLink>
            )
          })}
        </nav>

        <div className="p-3 border-t border-[#2A1F3F]">
          <div className="flex items-center gap-3 p-2.5 rounded-xl bg-[#2A1F3F]/50">
            <div className="w-9 h-9 bg-[#A855F7]/20 rounded-lg flex items-center justify-center">
              <Server className="w-5 h-5 text-[#A855F7]" />
            </div>
            {!sidebarCollapsed && (
              <div className="flex-1 min-w-0">
                <p className="text-xs font-medium text-white truncate">{role === 'host' ? 'Cluster Host' : 'Cluster Worker'}</p>
                <p className="text-xs text-[#6B6B6B] truncate">
                  {clusterStatus?.onlineWorkers || 0} workers • {clusterStatus?.activeJobs || 0} active
                </p>
              </div>
            )}
          </div>
        </div>

        {/* Role Switcher at bottom of sidebar */}
        {!sidebarCollapsed && (
          <div className="p-3 mt-3 border-t border-[#2A1F3F]/50">
            <button
              onClick={handleRoleSwitch}
              className="w-full flex items-center justify-between px-3 py-2 rounded-xl bg-[#2A1F3F] hover:bg-[#3A2E4F] text-sm text-[#A1A1AA] transition-colors"
            >
              <span className="flex items-center gap-2">
                <User className="w-4 h-4" />
                Switch to {role === 'host' ? 'Worker' : 'Host'} Mode
              </span>
              <ArrowRight className="w-4 h-4" />
            </button>
          </div>
        )}
      </aside>

      {/* Mobile Menu Button */}
      <button
        className="lg:hidden fixed top-4 left-4 z-50 p-2.5 bg-[#151021] rounded-lg shadow-xl border border-[#2A1F3F]"
        onClick={() => setMobileSidebarOpen(true)}
        aria-label="Open menu"
      >
        <Menu className="w-5 h-5 text-[#A1A1AA]" />
      </button>

      {/* Main Content */}
      <div className="flex-1 lg:ml-0 relative overflow-hidden">
        {/* Decorative Background */}
        <div className="absolute inset-0 -z-10 opacity-30 pointer-events-none">
          <div className="absolute top-0 left-1/4 w-96 h-96 bg-[#A855F7]/20 rounded-full blur-3xl" />
          <div className="absolute bottom-0 right-1/4 w-96 h-96 bg-[#7C3AED]/20 rounded-full blur-3xl" />
        </div>

        <main className="flex-1 overflow-y-auto p-4 lg:p-6">
          {/* Top Header */}
          <header className="sticky top-0 z-20 bg-[#151021]/80 backdrop-blur-md border-b border-[#2A1F3F] mb-8">
            <div className="flex items-center justify-between h-16 px-4 lg:px-6">
              <div className="flex-1 lg:flex-none max-w-md">
                <form onSubmit={handleSearch} className="relative">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-[#6B6B6B]" aria-hidden="true" />
                  <input
                    type="search"
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    placeholder="Search workloads, workers, tasks..."
                    className="w-full pl-10 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent transition-colors"
                    aria-label="Global search"
                  />
                </form>
              </div>

              <div className="flex items-center gap-3 ml-auto">
                {/* Role Badge */}
                <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-[#2A1F3F] border border-[#3A2E4F] text-xs font-medium">
                  <div className={cn('w-2 h-2 rounded-full', role === 'host' ? 'bg-[#A855F7]' : 'bg-[#22C55E]')} style={role === 'host' ? { boxShadow: '0 0 8px #A855F7/40' } : { boxShadow: '0 0 8px #22C55E/40' }} />
                  <span className="text-white">{role === 'host' ? 'Host Mode' : 'Worker Mode'}</span>
                </div>

                <button
                  onClick={() => setTheme(theme === 'dark' ? 'light' : theme === 'light' ? 'system' : 'dark')}
                  className="p-2.5 rounded-lg hover:bg-[#2A1F3F] transition-colors"
                  aria-label={theme === 'dark' ? 'Switch to light mode' : theme === 'light' ? 'Switch to system theme' : 'Switch to dark mode'}
                >
                  {theme === 'dark' ? (
                    <Moon className="w-5 h-5 text-[#A1A1AA]" />
                  ) : theme === 'light' ? (
                    <MonitorIcon className="w-5 h-5 text-[#A1A1AA]" />
                  ) : (
                    <Sun className="w-5 h-5 text-[#A1A1AA]" />
                  )}
                </button>

                <div className="relative">
                  <button
                    onClick={() => setNotificationsOpen(!notificationsOpen)}
                    className="relative p-2.5 rounded-lg hover:bg-[#2A1F3F] transition-colors"
                    aria-label={`Notifications${unreadNotifications > 0 ? ` (${unreadNotifications} unread)` : ''}`}
                  >
                    <Bell className="w-5 h-5 text-[#A1A1AA]" />
                    {unreadNotifications > 0 && (
                      <span className="absolute -top-1 -right-1 w-5 h-5 bg-[#A855F7] text-white text-xs font-bold rounded-full flex items-center justify-center">
                        {unreadNotifications > 9 ? '9+' : unreadNotifications}
                      </span>
                    )}
                  </button>

                  {notificationsOpen && (
                    <div className="absolute right-0 mt-2 w-80 bg-[#151021] rounded-2xl shadow-2xl border border-[#2A1F3F] py-1 z-50">
                      <div className="px-6 py-4 border-b border-[#2A1F3F] flex items-center justify-between">
                        <h3 className="font-semibold text-white">Notifications</h3>
                        <button
                          onClick={() => setNotificationsOpen(false)}
                          className="p-1.5 rounded hover:bg-[#2A1F3F]"
                          aria-label="Close notifications"
                        >
                          <X className="w-4 h-4 text-[#A1A1AA]" />
                        </button>
                      </div>
                      <div className="max-h-96 overflow-y-auto">
                        {notifications.length === 0 ? (
                          <div className="px-6 py-8 text-center text-[#6B6B6B] text-sm">
                            No notifications
                          </div>
                        ) : (
                          notifications.slice(0, 10).map((notification) => (
                            <button
                              key={notification.id}
                              onClick={() => handleNotificationClick(notification)}
                              className={cn(
                                'w-full px-6 py-3 text-left hover:bg-[#2A1F3F] border-b border-[#2A1F3F]/50',
                                !notification.read && 'bg-[#A855F7]/10'
                              )}
                            >
                              <div className="flex items-start gap-3">
                                <div className={cn(
                                  'w-2 h-2 rounded-full mt-1 flex-shrink-0',
                                  notification.type === 'success' && 'bg-[#22C55E]',
                                  notification.type === 'error' && 'bg-[#EF4444]',
                                  notification.type === 'warning' && 'bg-[#EAB308]',
                                  notification.type === 'info' && 'bg-[#3B82F6]'
                                )} />
                                <div className="flex-1 min-w-0">
                                  <p className="text-sm font-medium text-white">{notification.title}</p>
                                  <p className="text-sm text-[#6B6B6B] truncate">{notification.message}</p>
                                  <p className="text-xs text-[#6B6B6B] mt-1">
                                    {new Date(notification.timestamp).toLocaleTimeString()}
                                  </p>
                                </div>
                              </div>
                            </button>
                          ))
                        )}
                      </div>
                      <div className="px-6 py-3 border-t border-[#2A1F3F]">
                        <button className="text-sm text-[#A855F7] font-medium w-full text-left hover:text-[#C084FC]">
                          View all notifications
                        </button>
                      </div>
                    </div>
                  )}
                </div>

                <div className="relative">
                  <button
                    onClick={() => setUserMenuOpen(!userMenuOpen)}
                    className="flex items-center gap-2 p-2.5 rounded-lg hover:bg-[#2A1F3F] transition-colors"
                    aria-label="User menu"
                  >
                    <div className="w-8 h-8 bg-gradient-to-br from-[#A855F7] to-[#7C3AED] rounded-full flex items-center justify-center">
                      <User className="w-4 h-4 text-white" />
                    </div>
                    <span className="hidden sm:block text-sm font-medium text-[#A1A1AA]">{role === 'host' ? 'Cluster Admin' : 'Worker'}</span>
                    <ChevronDown className="w-4 h-4 text-[#6B6B6B]" />
                  </button>

                  {userMenuOpen && (
                    <div className="absolute right-0 mt-2 w-56 bg-[#151021] rounded-2xl shadow-2xl border border-[#2A1F3F] py-1 z-50">
                      <div className="px-6 py-4 border-b border-[#2A1F3F]">
                        <p className="text-sm font-medium text-white">{role === 'host' ? 'Cluster Administrator' : 'Cluster Worker'}</p>
                        <p className="text-xs text-[#6B6B6B]">NEURON Desktop</p>
                      </div>
                      <button className="w-full flex items-center gap-3 px-6 py-3 text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors">
                        <User className="w-4 h-4" />
                        Profile
                      </button>
                      <button className="w-full flex items-center gap-3 px-6 py-3 text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors">
                        <Settings className="w-4 h-4" />
                        Settings
                      </button>
                      <button className="w-full flex items-center gap-3 px-6 py-3 text-sm text-[#A1A1AA] hover:bg-[#2A1F3F] hover:text-white transition-colors">
                        <HelpCircle className="w-4 h-4" />
                        Help & Support
                      </button>
                      <div className="border-t border-[#2A1F3F] my-1" />
                      <button className="w-full flex items-center gap-3 px-6 py-3 text-sm text-[#EF4444] hover:bg-[#2A1F3F] hover:text-[#EF4444]/50 transition-colors" onClick={() => window.runtime?.Quit?.()}>
                        <Power className="w-4 h-4" />
                        Quit NEURON
                      </button>
                    </div>
                  )}
                </div>
              </div>
            </div>
          </header>

          <div className="p-4 lg:p-6">
          {children}
        </div>
        </main>
      </div>
    </div>
  )
}

export default Layout
