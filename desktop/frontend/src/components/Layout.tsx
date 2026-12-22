import React, { useState, useEffect, useCallback, useRef } from 'react'
import { NavLink, useLocation, useNavigate } from 'react-router-dom'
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
  Zap,
  Cpu,
  Database,
  Wifi,
  Command,
  Plus,
  Square,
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
  { name: 'Dashboard', href: '/worker-dashboard', icon: Zap },
  { name: 'My Tasks', href: '/my-tasks', icon: Play },
  { name: 'Resources', href: '/resources', icon: MonitorIcon },
  { name: 'Preferences', href: '/preferences', icon: SlidersHorizontal },
  { name: 'Execution History', href: '/execution-history', icon: FileText },
  { name: 'Logs & Diagnostics', href: '/logs', icon: Activity },
  { name: 'Settings', href: '/settings', icon: Settings },
  { name: 'Profile & Device', href: '/profile', icon: User },
]

interface CommandItem {
  label: string
  shortcut: string
  action: () => void
  icon?: React.ReactNode
  role?: 'host' | 'worker'
}

export function Layout({ children }: { children?: React.ReactNode }) {
  const location = useLocation()
  const navigate = useNavigate()
  const {
    sidebarCollapsed,
    toggleSidebar,
    theme,
    setTheme,
    notifications,
    unreadNotifications,
    clusterStatus,
    workers,
    markNotificationRead,
    StartHostWorker,
    StopHostWorker,
    CreateCluster,
  } = useAppStore()

  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false)
  const [notificationsOpen, setNotificationsOpen] = useState(false)
  const [userMenuOpen, setUserMenuOpen] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [commandPaletteOpen, setCommandPaletteOpen] = useState(false)
  const [role, setRole] = useState<'host' | 'worker' | null>(null)
  const [resourceMonitorOpen, setResourceMonitorOpen] = useState(false)
  const commandPaletteRef = useRef<HTMLDivElement>(null)

  // Determine role from cluster status
  useEffect(() => {
    const inferredRole = clusterStatus?.coordinatorState !== 'Offline' && clusterStatus?.coordinatorState !== '' ? 'host' : 'worker'
    if (!role) setRole(inferredRole)
  }, [clusterStatus, role])

  const navigation = role === 'host' ? hostNavigation : workerNavigation

  useEffect(() => {
    document.documentElement.classList.remove('light', 'dark')
    document.documentElement.classList.add('bg-background')
    if (theme === 'dark' || (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.add('light')
    }
  }, [theme])

  // Command Palette keyboard handler
  const handleCommandPalette = useCallback((e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
      e.preventDefault()
      setCommandPaletteOpen(!commandPaletteOpen)
    }
    if (e.key === 'Escape') {
      setCommandPaletteOpen(false)
      setNotificationsOpen(false)
      setUserMenuOpen(false)
    }
  }, [commandPaletteOpen])

  useEffect(() => {
    window.addEventListener('keydown', handleCommandPalette)
    return () => window.removeEventListener('keydown', handleCommandPalette)
  }, [handleCommandPalette])

  // Focus management for command palette
  useEffect(() => {
    if (commandPaletteOpen) {
      commandPaletteRef.current?.focus()
    }
  }, [commandPaletteOpen])

  // Command palette actions
  const commandItems: CommandItem[] = [
    {
      label: 'New Workload',
      shortcut: 'Ctrl+N',
      icon: <Plus className="w-4 h-4" />,
      action: () => navigate('/workloads/new'),
    },
    {
      label: 'Add Worker',
      shortcut: 'Ctrl+W',
      icon: <User className="w-4 h-4" />,
      action: () => navigate('/worker-connection'),
    },
    {
      label: 'Start Hosting',
      shortcut: 'Ctrl+S',
      icon: <Play className="w-4 h-4" />,
      action: async () => {
        try { await StartHostWorker() } catch (e) { console.error(e) }
      },
      role: 'host',
    },
    {
      label: 'Stop Hosting',
      shortcut: 'Ctrl+Shift+S',
      icon: <Square className="w-4 h-4" />,
      action: async () => {
        try { await StopHostWorker() } catch (e) { console.error(e) }
      },
      role: 'host',
    },
    {
      label: 'Open Analytics',
      shortcut: 'Ctrl+A',
      icon: <BarChart3 className="w-4 h-4" />,
      action: () => navigate('/analytics'),
    },
    {
      label: 'Open Settings',
      shortcut: 'Ctrl+,',
      icon: <Settings className="w-4 h-4" />,
      action: () => navigate('/settings'),
    },
    {
      label: 'Open Profile',
      shortcut: 'Ctrl+P',
      icon: <User className="w-4 h-4" />,
      action: () => navigate('/profile'),
    },
    {
      label: 'Toggle Theme',
      shortcut: 'Ctrl+T',
      icon: <Moon className="w-4 h-4" />,
      action: () => setTheme(theme === 'dark' ? 'light' : theme === 'light' ? 'system' : 'dark'),
    },
  ]

  const executeCommand = (item: CommandItem) => {
    item.action()
    setCommandPaletteOpen(false)
  }

  const handleNotificationClick = (notification: { id: string; read: boolean; title: string; message: string; timestamp: number; type: string; action?: { label: string; handler: () => void } }) => {
    if (!notification.read) {
      markNotificationRead?.(notification.id)
    }
    if (notification.action?.handler) {
      notification.action.handler()
    }
    setNotificationsOpen(false)
  }

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    if (searchQuery.trim()) {
      // Navigate to search results or filter current view
      navigate(`/search?q=${encodeURIComponent(searchQuery)}`)
    }
  }

  const handleRoleSwitch = async () => {
    const newRole = role === 'host' ? 'worker' : 'host'
    setRole(newRole)
    if (newRole === 'host') {
      try { await CreateCluster('NEURON Cluster') } catch (e) { console.error(e) }
    }
  }

  const filteredCommands = commandItems.filter(
    item => !item.role || item.role === role
  )

  return (
    <div className="min-h-screen bg-background text-text-primary flex overflow-hidden">
      {/* Command Palette Overlay */}
      {commandPaletteOpen && (
        <div
          className="fixed inset-0 z-50 flex items-start justify-center pt-20 p-4 bg-black/60 backdrop-blur-sm"
          onClick={() => setCommandPaletteOpen(false)}
          role="dialog"
          aria-modal="true"
          aria-label="Command Palette"
        >
          <div
            ref={commandPaletteRef}
            className="bg-surface border border-border rounded-2xl shadow-2xl w-full max-w-lg animate-in"
            tabIndex={-1}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="p-4 border-b border-border flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Command className="w-5 h-5 text-primary" />
                <h2 className="text-lg font-semibold text-text-primary">Command Palette</h2>
              </div>
              <kbd className="px-2 py-1 text-xs bg-input rounded text-text-muted">Esc</kbd>
            </div>
            <div className="p-4">
              <div className="relative mb-4">
                <Command className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-text-muted" />
                <input
                  type="text"
                  placeholder="Type a command..."
                  className="input pl-10"
                  autoFocus
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      const match = filteredCommands[0]
                      if (match) executeCommand(match)
                    }
                  }}
                />
              </div>
              <div className="space-y-1 max-h-64 overflow-y-auto">
                {filteredCommands.map((item) => (
                  <button
                    key={item.label}
                    onClick={() => executeCommand(item)}
                    className="w-full text-left px-4 py-2.5 rounded-xl text-sm text-text-secondary hover:bg-hover-bg hover:text-text-primary transition-colors flex items-center justify-between group"
                  >
                    <div className="flex items-center gap-3">
                      {item.icon && <span className="w-5 h-5 text-text-muted group-hover:text-primary transition-colors">{item.icon}</span>}
                      <span>{item.label}</span>
                    </div>
                    <kbd className="px-2 py-0.5 text-xs bg-input rounded text-text-muted">{item.shortcut}</kbd>
                  </button>
                ))}
              </div>
            </div>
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
          'fixed lg:static inset-y-0 left-0 z-50 flex flex-col bg-surface border-r border-border transition-all duration-300 ease-in-out',
          sidebarCollapsed ? 'w-20' : 'w-72',
          mobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
        )}
        aria-label="Main navigation"
      >
        <div className={cn('flex items-center justify-between h-16 px-4 border-b border-border', sidebarCollapsed && 'justify-center')}>
          {!sidebarCollapsed && (
            <NavLink to="/overview" className="flex items-center gap-3">
              <div className="w-10 h-10 bg-gradient-to-br from-primary to-primary-dark rounded-xl flex items-center justify-center shadow-lg">
                <Server className="w-5 h-5 text-white" />
              </div>
              <span className="font-semibold text-lg text-text-primary tracking-tight">NEURON</span>
            </NavLink>
          )}
          {sidebarCollapsed && (
            <NavLink to="/overview" className="p-2.5" aria-label="NEURON Home">
              <div className="w-8 h-8 bg-gradient-to-br from-primary to-primary-dark rounded-lg flex items-center justify-center shadow-lg">
                <Server className="w-5 h-5 text-white" />
              </div>
            </NavLink>
          )}
          {!sidebarCollapsed && (
            <button
              onClick={toggleSidebar}
              className="p-2 rounded-lg hover:bg-hover-bg transition-colors"
              aria-label="Collapse sidebar"
            >
              <ChevronLeft className="w-5 h-5 text-text-secondary" />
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
                    ? 'bg-primary text-text-primary font-semibold shadow-lg'
                    : 'text-text-secondary hover:bg-hover-bg hover:text-text-primary transition-colors'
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

        <div className="p-3 border-t border-border">
          <div className="flex items-center gap-3 p-2.5 rounded-xl bg-surface/50">
            <div className="w-9 h-9 bg-primary/20 rounded-lg flex items-center justify-center">
              <Server className="w-5 h-5 text-primary" />
            </div>
            {!sidebarCollapsed && (
              <div className="flex-1 min-w-0">
                <p className="text-xs font-medium text-text-primary truncate">{role === 'host' ? 'Cluster Host' : 'Cluster Worker'}</p>
                <p className="text-xs text-text-muted truncate">
                  {clusterStatus?.onlineWorkers || 0} workers • {clusterStatus?.activeJobs || 0} active
                </p>
              </div>
            )}
          </div>
        </div>

        {/* Role Switcher at bottom of sidebar */}
        {!sidebarCollapsed && (
          <div className="p-3 mt-3 border-t border-border/50">
            <button
              onClick={handleRoleSwitch}
              className="w-full flex items-center justify-between px-3 py-2 rounded-xl bg-surface hover:bg-hover-bg text-sm text-text-secondary transition-colors"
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
        className="lg:hidden fixed top-4 left-4 z-50 p-2.5 bg-surface rounded-lg shadow-xl border border-border"
        onClick={() => setMobileSidebarOpen(true)}
        aria-label="Open menu"
      >
        <Menu className="w-5 h-5 text-text-secondary" />
      </button>

      {/* Quick Resource Monitor */}
      {resourceMonitorOpen && (
        <div className="fixed bottom-4 right-4 z-40 w-64 bg-surface rounded-2xl shadow-2xl border border-border animate-in" role="region" aria-label="Resource Monitor">
          <div className="p-4">
            <div className="flex items-center justify-between mb-4">
              <h3 className="font-semibold text-text-primary flex items-center gap-2">
                <Activity className="w-5 h-5 text-primary" />
                Resource Monitor
              </h3>
              <button
                onClick={() => setResourceMonitorOpen(false)}
                className="p-1.5 rounded hover:bg-hover-bg"
              >
                <X className="w-4 h-4 text-text-secondary" />
              </button>
            </div>
            <div className="space-y-3">
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-text-secondary flex items-center gap-1">
                    <Cpu className="w-4 h-4" />
                    CPU
                  </span>
                  <span className="font-medium">
                    {workers?.length ? (workers.reduce((sum: number, w: any) => sum + (w.cpuUtilization || w.cpu_utilization || 0), 0) / workers.length).toFixed(1) : 0}%
                  </span>
                </div>
                <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-primary to-primary-dark" style={{ width: `${Math.min(100, workers?.length ? workers.reduce((sum: number, w: any) => sum + (w.cpuUtilization || w.cpu_utilization || 0), 0) / workers.length : 0)}%` }}></div>
                </div>
              </div>
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-text-secondary flex items-center gap-1">
                    <Database className="w-4 h-4" />
                    Memory
                  </span>
                  <span className="font-medium">
                    {workers?.length ? (workers.reduce((sum: number, w: any) => sum + (w.memoryUtilization || w.memory_utilization || 0), 0) / workers.length).toFixed(1) : 0}%
                  </span>
                </div>
                <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-green-500 to-green-600" style={{ width: `${Math.min(100, workers?.length ? workers.reduce((sum: number, w: any) => sum + (w.memoryUtilization || w.memory_utilization || 0), 0) / workers.length : 0)}%` }}></div>
                </div>
              </div>
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-text-secondary flex items-center gap-1">
                    <Wifi className="w-4 h-4" />
                    Network
                  </span>
                  <span className="font-medium">12 MB/s</span>
                </div>
                <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-blue-500 to-blue-600" style={{ width: '30%' }}></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Main Content */}
      <div className="flex-1 lg:ml-0 relative overflow-hidden">
        {/* Decorative Background */}
        <div className="absolute inset-0 -z-10 opacity-30 pointer-events-none">
          <div className="absolute top-0 left-1/4 w-96 h-96 bg-primary/20 rounded-full blur-3xl" />
          <div className="absolute bottom-0 right-1/4 w-96 h-96 bg-primary-dark/20 rounded-full blur-3xl" />
        </div>

        <main className="flex-1 overflow-y-auto p-4 lg:p-6">
          {/* Top Header */}
          <header className="sticky top-0 z-20 bg-surface/80 backdrop-blur-md border-b border-border mb-8">
            <div className="flex items-center justify-between h-16 px-4 lg:px-6">
              <div className="flex-1 lg:flex-none max-w-md">
                <form onSubmit={handleSearch} className="relative">
                  <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-text-muted" aria-hidden="true" />
                  <input
                    type="search"
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    placeholder="Search workloads, workers, tasks... (Ctrl+K)"
                    className="input pl-10"
                    aria-label="Global search"
                  />
                </form>
              </div>

              <div className="flex items-center gap-3 ml-auto">
                {/* Role Badge */}
                <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-surface border border-border/50 text-xs font-medium">
                  <div className={cn('w-2 h-2 rounded-full', role === 'host' ? 'bg-primary' : 'bg-green-500')} style={role === 'host' ? { boxShadow: '0 0 8px rgba(168, 85, 247, 0.4)' } : { boxShadow: '0 0 8px rgba(34, 197, 94, 0.4)' }} />
                  <span className="text-text-primary">{role === 'host' ? 'Host Mode' : 'Worker Mode'}</span>
                </div>

                {/* Theme Toggle */}
                <button
                  onClick={() => setTheme(theme === 'dark' ? 'light' : theme === 'light' ? 'system' : 'dark')}
                  className="p-2.5 rounded-lg hover:bg-hover-bg transition-colors"
                  aria-label={theme === 'dark' ? 'Switch to light mode' : theme === 'light' ? 'Switch to system theme' : 'Switch to dark mode'}
                >
                  {theme === 'dark' ? (
                    <Moon className="w-5 h-5 text-text-secondary" />
                  ) : theme === 'light' ? (
                    <MonitorIcon className="w-5 h-5 text-text-secondary" />
                  ) : (
                    <Sun className="w-5 h-5 text-text-secondary" />
                  )}
                </button>

                {/* Resource Monitor Toggle */}
                <button
                  onClick={() => setResourceMonitorOpen(!resourceMonitorOpen)}
                  className="p-2.5 rounded-lg hover:bg-hover-bg transition-colors"
                  aria-label={resourceMonitorOpen ? 'Hide resource monitor' : 'Show resource monitor'}
                >
                  <Activity className={cn('w-5 h-5', resourceMonitorOpen ? 'text-primary' : 'text-text-secondary')} />
                </button>

                {/* Notifications */}
                <div className="relative">
                  <button
                    onClick={() => setNotificationsOpen(!notificationsOpen)}
                    className="relative p-2.5 rounded-lg hover:bg-hover-bg transition-colors"
                    aria-label={`Notifications${unreadNotifications > 0 ? ` (${unreadNotifications} unread)` : ''}`}
                  >
                    <Bell className="w-5 h-5 text-text-secondary" />
                    {unreadNotifications > 0 && (
                      <span className="absolute -top-1 -right-1 w-5 h-5 bg-primary text-white text-xs font-bold rounded-full flex items-center justify-center">
                        {unreadNotifications > 9 ? '9+' : unreadNotifications}
                      </span>
                    )}
                  </button>

                  {notificationsOpen && (
                    <div className="absolute right-0 mt-2 w-96 bg-surface rounded-2xl shadow-2xl border border-border py-1 z-50">
                      <div className="px-6 py-4 border-b border-border flex items-center justify-between">
                        <h3 className="font-semibold text-text-primary">Notifications</h3>
                        <button
                          onClick={() => setNotificationsOpen(false)}
                          className="p-1.5 rounded hover:bg-hover-bg"
                          aria-label="Close notifications"
                        >
                          <X className="w-4 h-4 text-text-secondary" />
                        </button>
                      </div>
                      <div className="max-h-96 overflow-y-auto">
                        {notifications.length === 0 ? (
                          <div className="px-6 py-8 text-center text-text-secondary text-sm">
                            No notifications
                          </div>
                        ) : (
                          notifications.slice(0, 10).map((notification) => (
                            <button
                              key={notification.id}
                              onClick={() => handleNotificationClick(notification)}
                              className={cn(
                                'w-full px-6 py-3 text-left hover:bg-hover-bg border-b border-border/50',
                                !notification.read && 'bg-primary/10'
                              )}
                            >
                              <div className="flex items-start gap-3">
                                <div className={cn(
                                  'w-2 h-2 rounded-full mt-1 flex-shrink-0',
                                  notification.type === 'success' && 'bg-green-500',
                                  notification.type === 'error' && 'bg-red-500',
                                  notification.type === 'warning' && 'bg-yellow-500',
                                  notification.type === 'info' && 'bg-blue-500'
                                )} />
                                <div className="flex-1 min-w-0">
                                  <p className="text-sm font-medium text-text-primary">{notification.title}</p>
                                  <p className="text-sm text-text-secondary truncate">{notification.message}</p>
                                  <p className="text-xs text-text-muted mt-1">
                                    {new Date(notification.timestamp).toLocaleTimeString()}
                                  </p>
                                </div>
                              </div>
                            </button>
                          ))
                        )}
                      </div>
                      <div className="px-6 py-3 border-t border-border">
                        <button className="text-sm text-primary font-medium w-full text-left hover:text-accent">
                          View all notifications
                        </button>
                      </div>
                    </div>
                  )}
                </div>

                {/* User Menu */}
                <div className="relative">
                  <button
                    onClick={() => setUserMenuOpen(!userMenuOpen)}
                    className="flex items-center gap-2 p-2.5 rounded-lg hover:bg-hover-bg transition-colors"
                    aria-label="User menu"
                  >
                    <div className="w-8 h-8 bg-gradient-to-br from-primary to-primary-dark rounded-full flex items-center justify-center">
                      <User className="w-4 h-4 text-white" />
                    </div>
                    <span className="hidden sm:block text-sm font-medium text-text-secondary">{role === 'host' ? 'Cluster Admin' : 'Worker'}</span>
                    <ChevronDown className="w-4 h-4 text-text-muted" />
                  </button>

                  {userMenuOpen && (
                    <div className="absolute right-0 mt-2 w-56 bg-surface rounded-2xl shadow-2xl border border-border py-1 z-50">
                      <div className="px-6 py-4 border-b border-border">
                        <p className="text-sm font-medium text-text-primary">{role === 'host' ? 'Cluster Administrator' : 'Cluster Worker'}</p>
                        <p className="text-xs text-text-secondary">NEURON Desktop</p>
                      </div>
                      <NavLink to="/profile" className="w-full flex items-center gap-3 px-6 py-3 text-sm text-text-secondary hover:bg-hover-bg hover:text-text-primary transition-colors">
                        <User className="w-4 h-4" />
                        Profile
                      </NavLink>
                      <NavLink to="/settings" className="w-full flex items-center gap-3 px-6 py-3 text-sm text-text-secondary hover:bg-hover-bg hover:text-text-primary transition-colors">
                        <Settings className="w-4 h-4" />
                        Settings
                      </NavLink>
                      <NavLink to="/help" className="w-full flex items-center gap-3 px-6 py-3 text-sm text-text-secondary hover:bg-hover-bg hover:text-text-primary transition-colors">
                        <HelpCircle className="w-4 h-4" />
                        Help & Support
                      </NavLink>
                      <div className="border-t border-border my-1" />
                      <button className="w-full flex items-center gap-3 px-6 py-3 text-sm text-red-500 hover:bg-hover-bg hover:text-red-500/50 transition-colors" onClick={() => window.runtime?.Quit?.()}>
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