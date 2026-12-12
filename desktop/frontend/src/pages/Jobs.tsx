import { useEffect, useState } from 'react'
import {
  Plus,
  Search,
  Loader2,
  Eye,
  Pause,
  StopCircle,
  RotateCcw,
  XCircle,
} from 'lucide-react'
import { cn, getStatusColor, getStatusIcon } from '../lib/utils'

export function Jobs() {
  const [allJobs, setAllJobs] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [statusFilter, setStatusFilter] = useState<string>('all')
  const [typeFilter, setTypeFilter] = useState<string>('all')

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 15000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      // Mock data
      const mockJobs = [
        { job_id: 'job-1', job_type: 'monte_carlo_pi', status: 'COMPLETED', priority: 5, total_tasks: 10, completed_tasks: 10, failed_tasks: 0, created_at: Date.now() - 1800000, completed_at: Date.now() - 600000, config: { samples: 10000000 } },
        { job_id: 'job-2', job_type: 'mandelbrot', status: 'RUNNING', priority: 3, total_tasks: 20, completed_tasks: 8, failed_tasks: 0, created_at: Date.now() - 300000, config: { width: 1920, height: 1080 } },
        { job_id: 'job-3', job_type: 'batch-text-analysis', status: 'QUEUED', priority: 1, total_tasks: 5, completed_tasks: 0, failed_tasks: 0, created_at: Date.now() - 60000, config: { input_directory: '/data/text' } },
        { job_id: 'job-4', job_type: 'monte_carlo_pi', status: 'FAILED', priority: 2, total_tasks: 5, completed_tasks: 2, failed_tasks: 3, created_at: Date.now() - 7200000, completed_at: Date.now() - 3600000, config: { samples: 5000000 } },
      ]
      setAllJobs(mockJobs)
    } catch (error) {
      console.error('Failed to load jobs:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const filteredJobs = allJobs.filter(job => {
    const matchesSearch = job.job_id.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         job.job_type.toLowerCase().includes(searchQuery.toLowerCase())
    const matchesStatus = statusFilter === 'all' || job.status === statusFilter
    const matchesType = typeFilter === 'all' || job.job_type === typeFilter
    return matchesSearch && matchesStatus && matchesType
  })

  const statusCounts = {
    all: allJobs.length,
    queued: allJobs.filter(j => j.status === 'QUEUED').length,
    running: allJobs.filter(j => j.status === 'RUNNING').length,
    completed: allJobs.filter(j => j.status === 'COMPLETED').length,
    failed: allJobs.filter(j => j.status === 'FAILED').length,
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
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Jobs & Workloads</h1>
          <p className="text-surface-500 mt-1">Manage and monitor computational jobs</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
          <button className="btn-primary">
            <Plus className="w-4 h-4" />
            Submit Job
          </button>
        </div>
      </div>

      {/* Stats Tabs */}
      <div className="flex flex-wrap gap-2 mb-4">
        {[
          { key: 'all', label: 'All', count: statusCounts.all },
          { key: 'queued', label: 'Queued', count: statusCounts.queued },
          { key: 'running', label: 'Running', count: statusCounts.running },
          { key: 'completed', label: 'Completed', count: statusCounts.completed },
          { key: 'failed', label: 'Failed', count: statusCounts.failed },
        ].map((tab) => (
          <button
            key={tab.key}
            onClick={() => setStatusFilter(tab.key)}
            className={cn(
              'px-3 py-1.5 text-sm font-medium rounded-lg transition-colors',
              statusFilter === tab.key
                ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'text-surface-500 hover:bg-surface-100 dark:hover:bg-surface-800'
            )}
          >
            {tab.label} <span className={cn('ml-2 px-1.5 py-0.5 rounded-full text-xs', statusFilter === tab.key ? 'bg-white dark:bg-surface-800' : 'bg-surface-100 dark:bg-surface-800')}>{tab.count}</span>
          </button>
        ))}
      </div>

      {/* Type Filter */}
      <div className="flex gap-2 mb-4">
        <select
          value={typeFilter}
          onChange={(e) => setTypeFilter(e.target.value)}
          className="input w-auto"
        >
          <option value="all">All Types</option>
          <option value="monte_carlo_pi">Monte Carlo Pi</option>
          <option value="mandelbrot">Mandelbrot</option>
          <option value="batch-text-analysis">Batch Text Analysis</option>
        </select>

        <div className="relative max-w-md ml-auto">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search jobs..."
            className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
          />
        </div>
      </div>

      {/* Jobs Table */}
      <div className="card">
        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Job ID</th>
                <th>Type</th>
                <th>Status</th>
                <th>Priority</th>
                <th>Progress</th>
                <th>Created</th>
                <th>Completed</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {filteredJobs.map((job) => (
                <tr key={job.job_id}>
                  <td className="font-mono text-sm">{job.job_id}</td>
                  <td>
                    <span className={cn('badge', job.job_type === 'monte_carlo_pi' && 'bg-blue-100 text-blue-800', job.job_type === 'mandelbrot' && 'bg-purple-100 text-purple-800', job.job_type === 'batch-text-analysis' && 'bg-green-100 text-green-800')}>
                      {job.job_type}
                    </span>
                  </td>
                  <td>
                    <span className={cn('badge', getStatusColor(job.status))}>
                      {getStatusIcon(job.status)}
                      {job.status}
                    </span>
                  </td>
                  <td className="text-center">
                    <span className={cn('badge', job.priority >= 8 && 'bg-red-100 text-red-800', job.priority >= 5 && 'bg-yellow-100 text-yellow-800', job.priority < 5 && 'bg-green-100 text-green-800')}>
                      P{job.priority}
                    </span>
                  </td>
                  <td>
                    <div className="flex items-center gap-2 w-48">
                      <div className="progress-bar flex-1">
                        <div className="progress-fill" style={{ width: `${job.total_tasks > 0 ? (job.completed_tasks / job.total_tasks) * 100 : 0}%` }}></div>
                      </div>
                      <span className="text-xs text-surface-500 font-mono">{job.completed_tasks}/{job.total_tasks}</span>
                    </div>
                  </td>
                  <td className="text-sm text-surface-500">{new Date(job.created_at).toLocaleString()}</td>
                  <td className="text-sm text-surface-500">
                    {job.completed_at ? new Date(job.completed_at).toLocaleString() : '-'}
                  </td>
                  <td>
                    <div className="flex items-center gap-1">
                      <button
                        className="btn-ghost btn-icon p-1.5"
                        title="View details"
                      >
                        <Eye className="w-4 h-4" />
                      </button>
                      {job.status === 'RUNNING' && (
                        <button
                          className="btn-ghost btn-icon p-1.5"
                          title="Pause"
                        >
                          <Pause className="w-4 h-4" />
                        </button>
                      )}
                      {job.status === 'QUEUED' && (
                        <button
                          className="btn-ghost btn-icon p-1.5 text-red-600 hover:text-red-700 hover:bg-red-50"
                          title="Cancel"
                        >
                          <StopCircle className="w-4 h-4" />
                        </button>
                      )}
                      {job.status === 'RUNNING' && (
                        <button
                          className="btn-ghost btn-icon p-1.5 text-red-600 hover:text-red-700 hover:bg-red-50"
                          title="Cancel"
                        >
                          <XCircle className="w-4 h-4" />
                        </button>
                      )}
                      {(job.status === 'COMPLETED' || job.status === 'FAILED') && (
                        <button
                          className="btn-ghost btn-icon p-1.5"
                          title="Retry"
                        >
                          <RotateCcw className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
              {filteredJobs.length === 0 && (
                <tr>
                  <td colSpan={8} className="text-center py-12 text-surface-500">
                    {searchQuery || statusFilter !== 'all' || typeFilter !== 'all'
                      ? 'No jobs match your filters'
                      : 'No jobs yet. Click "Submit Job" to create your first job.'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Stats Summary */}
      <div className="grid grid-cols-2 md:grid-cols-5 gap-4 mt-6">
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-surface-900 dark:text-white">{statusCounts.all}</div>
          <p className="text-sm text-surface-500">Total</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-blue-600 dark:text-blue-400">{statusCounts.queued}</div>
          <p className="text-sm text-surface-500">Queued</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-yellow-600 dark:text-yellow-400">{statusCounts.running}</div>
          <p className="text-sm text-surface-500">Running</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-green-600 dark:text-green-400">{statusCounts.completed}</div>
          <p className="text-sm text-surface-500">Completed</p>
        </div>
        <div className="card p-4 text-center">
          <div className="text-3xl font-bold text-red-600 dark:text-red-400">{statusCounts.failed}</div>
          <p className="text-sm text-surface-500">Failed</p>
        </div>
      </div>
    </div>
  )
}

export default Jobs