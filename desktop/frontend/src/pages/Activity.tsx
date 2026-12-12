import { useEffect, useState } from 'react'
import {
  Loader2,
  ChevronLeft,
  ChevronRight,
  Search,
} from 'lucide-react'
import { cn } from '../lib/utils'

export function Activity() {
  const [activities, setActivities] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [kindFilter, setKindFilter] = useState<string>('all')
  const [severityFilter, setSeverityFilter] = useState<string>('all')
  const [page, setPage] = useState(1)
  const pageSize = 50

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 30000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      // Mock data
      const mockActivities = [
        { kind: 'job', severity: 'info', message: 'Job job-1 completed successfully', timestamp: Date.now() - 300000 },
        { kind: 'worker', severity: 'info', message: 'Worker worker-1 joined the cluster', timestamp: Date.now() - 600000 },
        { kind: 'worker', severity: 'warning', message: 'Worker worker-2 marked as suspect', timestamp: Date.now() - 900000 },
        { kind: 'job', severity: 'error', message: 'Job job-4 failed: worker disconnected', timestamp: Date.now() - 1800000 },
        { kind: 'system', severity: 'info', message: 'Coordinator started', timestamp: Date.now() - 3600000 },
        { kind: 'checkpoint', severity: 'info', message: 'Checkpoint saved for job job-2 task-5', timestamp: Date.now() - 120000 },
        { kind: 'worker', severity: 'info', message: 'Worker worker-1 heartbeat received', timestamp: Date.now() - 30000 },
        { kind: 'security', severity: 'warning', message: 'Failed authentication attempt from 192.168.1.50', timestamp: Date.now() - 7200000 },
        { kind: 'job', severity: 'info', message: 'Job job-3 queued with 5 tasks', timestamp: Date.now() - 180000 },
        { kind: 'checkpoint', severity: 'info', message: 'Checkpoint saved for job job-1 task-3', timestamp: Date.now() - 240000 },
      ]
      setActivities(mockActivities)
    } catch (error) {
      console.error('Failed to load activity:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const filteredActivities = activities.filter(activity => {
    const matchesSearch = activity.message.toLowerCase().includes(searchQuery.toLowerCase())
    const matchesKind = kindFilter === 'all' || activity.kind === kindFilter
    const matchesSeverity = severityFilter === 'all' || activity.severity === severityFilter
    return matchesSearch && matchesKind && matchesSeverity
  })

  const paginatedActivities = filteredActivities.slice((page - 1) * pageSize, page * pageSize)
  const totalPages = Math.ceil(filteredActivities.length / pageSize)

  const kinds = ['all', 'job', 'worker', 'system', 'checkpoint', 'security', 'adapter']
  const severities = ['all', 'info', 'warning', 'error']

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Activity Feed</h1>
          <p className="text-surface-500 mt-1">Monitor cluster events and system activity</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap gap-3 mb-4">
        <div className="relative max-w-md flex-1 min-w-[200px]">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search activity messages..."
            className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
          />
        </div>
        <div className="flex gap-2">
          <select
            value={kindFilter}
            onChange={(e) => setKindFilter(e.target.value)}
            className="input w-auto min-w-[150px]"
          >
            {kinds.map(k => (
              <option key={k} value={k}>{k.charAt(0).toUpperCase() + k.slice(1)}</option>
            ))}
          </select>
          <select
            value={severityFilter}
            onChange={(e) => setSeverityFilter(e.target.value)}
            className="input w-auto min-w-[150px]"
          >
            {severities.map(s => (
              <option key={s} value={s}>{s.charAt(0).toUpperCase() + s.slice(1)}</option>
            ))}
          </select>
        </div>
      </div>

      {/* Activity List */}
      <div className="card">
        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th className="w-48">Time</th>
                <th className="w-32">Kind</th>
                <th className="w-24">Severity</th>
                <th>Message</th>
              </tr>
            </thead>
            <tbody>
              {paginatedActivities.map((activity) => (
                <tr key={activity.timestamp}>
                  <td className="text-sm font-mono text-surface-500">
                    {new Date(activity.timestamp).toLocaleString()}
                  </td>
                  <td>
                    <span className={cn('badge',
                      activity.kind === 'job' && 'badge-info',
                      activity.kind === 'worker' && 'badge-purple',
                      activity.kind === 'system' && 'badge-neutral',
                      activity.kind === 'checkpoint' && 'badge-blue',
                      activity.kind === 'security' && 'badge-red',
                      activity.kind === 'adapter' && 'badge-green'
                    )}>
                      {activity.kind.charAt(0).toUpperCase() + activity.kind.slice(1)}
                    </span>
                  </td>
                  <td>
                    <span className={cn('badge',
                      activity.severity === 'info' && 'badge-info',
                      activity.severity === 'warning' && 'badge-warning',
                      activity.severity === 'error' && 'badge-error',
                      activity.severity === 'success' && 'badge-success'
                    )}>
                      {activity.severity.charAt(0).toUpperCase() + activity.severity.slice(1)}
                    </span>
                  </td>
                  <td className="text-surface-700 dark:text-surface-300 max-w-2xl truncate">
                    {activity.message}
                  </td>
                </tr>
              ))}
              {filteredActivities.length === 0 && (
                <tr>
                  <td colSpan={4} className="text-center py-12 text-surface-500">
                    No activity matches your filters
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {totalPages > 1 && (
          <div className="p-4 border-t border-surface-200 dark:border-surface-700 flex items-center justify-between">
            <p className="text-sm text-surface-500">
              Showing {(page - 1) * pageSize + 1} to {Math.min(page * pageSize, filteredActivities.length)} of {filteredActivities.length} events
            </p>
            <div className="flex items-center gap-2">
              <button
                onClick={() => setPage(p => Math.max(1, p - 1))}
                disabled={page === 1}
                className="btn-ghost btn-icon p-1.5"
              >
                <ChevronLeft className="w-4 h-4" />
              </button>
              <span className="text-sm text-surface-600">
                Page {page} of {totalPages}
              </span>
              <button
                onClick={() => setPage(p => Math.min(totalPages, p + 1))}
                disabled={page === totalPages}
                className="btn-ghost btn-icon p-1.5"
              >
                <ChevronRight className="w-4 h-4" />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default Activity