import { useEffect, useState } from 'react'
import {
  Cpu,
  MemoryStick,
  Loader2,
  Eye,
  Edit,
  Trash2,
  Search,
} from 'lucide-react'
import { cn, getStatusColor, getStatusIcon, formatRelativeTime } from '../lib/utils'

export function Computers() {
  const [allWorkers, setAllWorkers] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<string>('all')

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 30000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      const mockWorkers = [
        { worker_id: 'host-worker', hostname: 'desktop-host', cpu_cores: 8, max_concurrent_tasks: 2, status: 'ONLINE', last_heartbeat: Date.now(), available_slots: 2, active_tasks: 1, cpu_utilization: 15.5, memory_utilization: 45.2, registered_at: Date.now() - 3600000, is_host_worker: true },
        { worker_id: 'worker-1', hostname: 'laptop-1', cpu_cores: 4, max_concurrent_tasks: 2, status: 'ONLINE', last_heartbeat: Date.now() - 30000, available_slots: 1, active_tasks: 1, cpu_utilization: 25.3, memory_utilization: 60.1, registered_at: Date.now() - 7200000, is_host_worker: false },
        { worker_id: 'worker-2', hostname: 'laptop-2', cpu_cores: 8, max_concurrent_tasks: 2, status: 'OFFLINE', last_heartbeat: Date.now() - 3600000, available_slots: 2, active_tasks: 0, cpu_utilization: 0, memory_utilization: 0, registered_at: Date.now() - 86400000, is_host_worker: false },
      ]
      setAllWorkers(mockWorkers)
    } catch (error) {
      console.error('Failed to load workers:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const filteredWorkers = allWorkers.filter(worker => {
    const matchesSearch = worker.worker_id.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         worker.hostname.toLowerCase().includes(searchQuery.toLowerCase())
    const matchesStatus = statusFilter === 'all' || worker.status === statusFilter
    return matchesSearch && matchesStatus
  })

  const statusCounts = {
    all: allWorkers.length,
    online: allWorkers.filter(w => w.status === 'ONLINE').length,
    offline: allWorkers.filter(w => w.status === 'OFFLINE').length,
    suspect: allWorkers.filter(w => w.status === 'SUSPECT').length,
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  return (
    <div className="space-y-6 animate-in">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Computers</h1>
          <p className="text-surface-500 mt-1">Manage connected workers and host participation</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className="w-4 h-4" />
            Refresh
          </button>
        </div>
      </div>

      <div className="flex gap-2 mb-4">
        {[
          { key: 'all', label: 'All', count: statusCounts.all },
          { key: 'online', label: 'Online', count: statusCounts.online },
          { key: 'suspect', label: 'Suspect', count: statusCounts.suspect },
          { key: 'offline', label: 'Offline', count: statusCounts.offline },
        ].map((tab) => (
          <button
            key={tab.key}
            onClick={() => setStatusFilter(tab.key)}
            className={cn(
              'px-4 py-2 text-sm font-medium rounded-lg transition-colors',
              statusFilter === tab.key
                ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'text-surface-500 hover:bg-surface-100 dark:hover:bg-surface-800'
            )}
          >
            {tab.label} <span className={cn('ml-2 px-2 py-0.5 rounded-full text-xs', statusFilter === tab.key ? 'bg-white dark:bg-surface-800' : 'bg-surface-100 dark:bg-surface-800')}>{tab.count}</span>
          </button>
        ))}
      </div>

      <div className="mb-4">
        <div className="relative max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search workers by ID or hostname..."
            className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
          />
        </div>
      </div>

      <div className="card">
        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Worker</th>
                <th>Status</th>
                <th>Host</th>
                <th>CPU / Memory</th>
                <th>Slots</th>
                <th>Active Tasks</th>
                <th>Last Heartbeat</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {filteredWorkers.map((worker) => (
                <tr key={worker.worker_id} className={worker.is_host_worker ? 'bg-purple-50/50 dark:bg-purple-900/10' : ''}>
                  <td>
                    <div className="flex items-center gap-3">
                      <div className={cn('w-2 h-2 rounded-full', worker.is_host_worker ? 'bg-purple-500' : 'bg-green-500')} />
                      <div>
                        <p className="font-medium text-surface-900 dark:text-white">{worker.worker_id}</p>
                        <p className="text-sm text-surface-500">{worker.hostname}</p>
                      </div>
                    </div>
                  </td>
                  <td>
                    <span className={cn('badge', getStatusColor(worker.status))}>
                      {getStatusIcon(worker.status)}
                      {worker.status}
                    </span>
                  </td>
                  <td className="text-surface-600 dark:text-surface-400">{worker.hostname}</td>
                  <td className="text-sm">
                    <div className="flex items-center gap-2 text-xs">
                      <div className="flex items-center gap-1 text-surface-600">
                        <Cpu className="w-3 h-3" />
                        <span>{worker.cpu_utilization.toFixed(1)}%</span>
                      </div>
                      <div className="flex items-center gap-1 text-surface-600">
                        <MemoryStick className="w-3 h-3" />
                        <span>{worker.memory_utilization.toFixed(1)}%</span>
                      </div>
                    </div>
                  </td>
                  <td className="text-sm font-mono">
                    {worker.available_slots}/{worker.max_concurrent_tasks}
                  </td>
                  <td className="text-sm">
                    <span className={cn('badge', worker.active_tasks > 0 ? 'bg-blue-100 text-blue-800' : 'bg-surface-100 text-surface-700')}>
                      {worker.active_tasks} active
                    </span>
                  </td>
                  <td className="text-sm text-surface-500">{formatRelativeTime(worker.last_heartbeat)}</td>
                  <td>
                    <div className="flex items-center gap-1">
                      <button
                        className="btn-ghost btn-icon p-1.5"
                        title="View details"
                      >
                        <Eye className="w-4 h-4" />
                      </button>
                      <button
                        className="btn-ghost btn-icon p-1.5"
                        title="Edit"
                      >
                        <Edit className="w-4 h-4" />
                      </button>
                      {worker.status !== 'OFFLINE' && (
                        <button
                          className="btn-ghost btn-icon p-1.5 text-red-600 hover:text-red-700 hover:bg-red-50"
                          title="Stop worker"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
              {filteredWorkers.length === 0 && (
                <tr>
                  <td colSpan={8} className="text-center py-12 text-surface-500">
                    {searchQuery || statusFilter !== 'all'
                      ? 'No workers match your filters'
                      : 'No workers connected. Click "Add Worker" to connect a new computer.'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-primary-600 dark:text-primary-400">{statusCounts.all}</div>
          <p className="text-sm text-surface-500">Total Workers</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-green-600 dark:text-green-400">{statusCounts.online}</div>
          <p className="text-sm text-surface-500">Online</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-yellow-600 dark:text-yellow-400">{statusCounts.suspect}</div>
          <p className="text-sm text-surface-500">Suspect</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-red-600 dark:text-red-400">{statusCounts.offline}</div>
          <p className="text-sm text-surface-500">Offline</p>
        </div>
      </div>
    </div>
  )
}

export default Computers