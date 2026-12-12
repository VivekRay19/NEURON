import { useEffect, useState } from 'react'
import {
  Users,
  TrendingUp,
  AlertTriangle,
  CheckCircle,
  Loader2,
  Cpu,
  Briefcase,
  RefreshCw,
  Plus,
  Shield,
  Settings,
} from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { useAppStore } from '../store/appStore'
import { cn, getStatusColor, getStatusIcon, formatRelativeTime } from '../lib/utils'

interface Job {
  job_id: string
  job_type: string
  status: string
  priority: number
  total_tasks: number
  completed_tasks: number
  failed_tasks: number
  created_at: number
  completed_at?: number
  config: Record<string, any>
}

interface Worker {
  worker_id: string
  hostname: string
  cpu_cores: number
  max_concurrent_tasks: number
  status: string
  last_heartbeat: number
  available_slots: number
  active_tasks: number
  cpu_utilization: number
  memory_utilization: number
  registered_at: number
  is_host_worker: boolean
}

interface CoordinatorState {
  total_workers: number
  online_workers: number
  offline_workers: number
  total_slots: number
  available_slots: number
  active_jobs: number
  completed_jobs: number
  failed_jobs: number
  queued_tasks: number
}

interface MockStatus {
  version: string
  uptime_seconds: number
  coordinator_state: CoordinatorState
  workers: Worker[]
  jobs: Job[]
}

export function Overview() {
  const {  } = useAppStore()

  const [status, setStatus] = useState<MockStatus | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 30000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async () => {
    setLoading(true)

    try {
      const mockStatus: MockStatus = {
        version: '0.13.0',
        uptime_seconds: 3600,
        coordinator_state: {
          total_workers: 3,
          online_workers: 2,
          offline_workers: 1,
          total_slots: 6,
          available_slots: 4,
          active_jobs: 1,
          completed_jobs: 5,
          failed_jobs: 0,
          queued_tasks: 3,
        },
        workers: [
          { worker_id: 'host-worker', hostname: 'localhost', cpu_cores: 8, max_concurrent_tasks: 2, status: 'ONLINE', last_heartbeat: Date.now(), available_slots: 2, active_tasks: 1, cpu_utilization: 15.5, memory_utilization: 45.2, registered_at: Date.now() - 3600000, is_host_worker: true },
          { worker_id: 'worker-1', hostname: 'laptop-1', cpu_cores: 4, max_concurrent_tasks: 2, status: 'ONLINE', last_heartbeat: Date.now() - 30000, available_slots: 1, active_tasks: 1, cpu_utilization: 25.3, memory_utilization: 60.1, registered_at: Date.now() - 7200000, is_host_worker: false },
          { worker_id: 'worker-2', hostname: 'laptop-2', cpu_cores: 8, max_concurrent_tasks: 2, status: 'OFFLINE', last_heartbeat: Date.now() - 3600000, available_slots: 2, active_tasks: 0, cpu_utilization: 0, memory_utilization: 0, registered_at: Date.now() - 86400000, is_host_worker: false },
        ],
        jobs: [
          { job_id: 'job-1', job_type: 'monte_carlo_pi', status: 'COMPLETED', priority: 5, total_tasks: 10, completed_tasks: 10, failed_tasks: 0, created_at: Date.now() - 1800000, completed_at: Date.now() - 600000, config: { samples: 10000000 } },
          { job_id: 'job-2', job_type: 'mandelbrot', status: 'RUNNING', priority: 3, total_tasks: 20, completed_tasks: 8, failed_tasks: 0, created_at: Date.now() - 300000, config: { width: 1920, height: 1080 } },
          { job_id: 'job-3', job_type: 'batch-text-analysis', status: 'QUEUED', priority: 1, total_tasks: 5, completed_tasks: 0, failed_tasks: 0, created_at: Date.now() - 60000, config: { input_directory: '/data/text' } },
        ],
      }
      setStatus(mockStatus)
    } catch (error) {
      console.error('Failed to load data:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  if (!status) {
    return (
      <div className="text-center py-12 text-surface-500">
        <AlertTriangle className="w-12 h-12 mx-auto text-surface-400 mb-4" />
        <p className="text-surface-600">Failed to load cluster status</p>
      </div>
    )
  }

  const stats = [
    {
      label: 'Workers Online',
      value: status.coordinator_state?.online_workers || 0,
      total: status.coordinator_state?.total_workers || 0,
      icon: Users,
      color: 'text-blue-600 bg-blue-100 dark:bg-blue-900/30 dark:text-blue-400',
      trend: '+2',
      trendColor: 'text-green-600',
    },
    {
      label: 'Available Slots',
      value: status.coordinator_state?.available_slots || 0,
      total: status.coordinator_state?.total_slots || 0,
      icon: Cpu,
      color: 'text-green-600 bg-green-100 dark:bg-green-900/30 dark:text-green-400',
      trend: '75%',
      trendColor: 'text-green-600',
    },
    {
      label: 'Active Jobs',
      value: status.coordinator_state?.active_jobs || 0,
      total: (status.coordinator_state?.active_jobs || 0) + (status.coordinator_state?.queued_tasks || 0),
      icon: Briefcase,
      color: 'text-purple-600 bg-purple-100 dark:bg-purple-900/30 dark:text-purple-400',
      trend: '+2',
      trendColor: 'text-green-600',
    },
    {
      label: 'Completed Today',
      value: status.coordinator_state?.completed_jobs || 0,
      total: (status.coordinator_state?.completed_jobs || 0) + (status.coordinator_state?.failed_jobs || 0),
      icon: CheckCircle,
      color: 'text-green-600 bg-green-100 dark:bg-green-900/30 dark:text-green-400',
      trend: '+5',
      trendColor: 'text-green-600',
    },
  ]

  const recentJobs = status.jobs?.slice(0, 5) || []
  const recentWorkers = status.workers?.slice(0, 5) || []

  return (
    <div className="space-y-6 animate-in">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Cluster Overview</h1>
          <p className="text-surface-500 mt-1">Monitor your distributed computing cluster</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => window.runtime?.EventsEmit?.('menu:check-updates')}
            className="btn-secondary"
          >
            <RefreshCw className="w-4 h-4" />
            Check Updates
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {stats.map((stat) => (
          <div key={stat.label} className="card-hover p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-surface-500 dark:text-surface-400">{stat.label}</p>
                <p className="text-3xl font-bold text-surface-900 dark:text-white mt-1">
                  {stat.value} <span className="text-sm font-normal text-surface-500">/ {stat.total}</span>
                </p>
                <p className="text-xs mt-1 flex items-center gap-1">
                  <TrendingUp className="w-3 h-3" />
                  <span className={cn('font-medium', stat.trendColor)}>{stat.trend} vs last hour</span>
                </p>
              </div>
              <div className={cn('p-3 rounded-xl', stat.color)}>
                <stat.icon className="w-8 h-8" />
              </div>
            </div>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 card p-6">
          <div className="flex items-center justify-between mb-6">
            <h2 className="text-lg font-semibold text-surface-900 dark:text-white">Cluster Health</h2>
            <span className={cn(
              'px-2 py-1 rounded-full text-xs font-medium',
              status.coordinator_state?.active_jobs > 0 ? 'bg-green-100 text-green-800' : 'bg-surface-100 text-surface-700'
            )}>
              {status.coordinator_state?.active_jobs > 0 ? 'Active' : 'Idle'}
            </span>
          </div>

          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-surface-900 dark:text-white">
                {status.coordinator_state?.online_workers || 0}/{status.coordinator_state?.total_workers || 0}
              </div>
              <p className="text-sm text-surface-500">Workers Online</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-surface-900 dark:text-white">
                {status.coordinator_state?.available_slots || 0}/{status.coordinator_state?.total_slots || 0}
              </div>
              <p className="text-sm text-surface-500">Slots Available</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-surface-900 dark:text-white">
                {status.coordinator_state?.active_jobs || 0}
              </div>
              <p className="text-sm text-surface-500">Active Jobs</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-surface-900 dark:text-white">
                {status.coordinator_state?.completed_jobs || 0}
              </div>
              <p className="text-sm text-surface-500">Completed</p>
            </div>

            <div className="space-y-4">
              <h3 className="text-sm font-medium text-surface-700">Resource Utilization</h3>
              <div className="space-y-3">
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-surface-600">CPU</span>
                    <span className="font-medium">65%</span>
                  </div>
                  <div className="progress-bar">
                    <div className="progress-fill" style={{ width: '65%' }}></div>
                  </div>
                </div>
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-surface-600">Memory</span>
                    <span className="font-medium">45%</span>
                  </div>
                  <div className="progress-bar">
                    <div className="progress-fill" style={{ width: '45%' }}></div>
                  </div>
                </div>
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-surface-600">Disk</span>
                    <span className="font-medium">23%</span>
                  </div>
                  <div className="progress-bar">
                    <div className="progress-fill" style={{ width: '23%' }}></div>
                  </div>
                </div>
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-surface-600">Network</span>
                    <span className="font-medium">12 MB/s</span>
                  </div>
                  <div className="progress-bar">
                    <div className="progress-fill" style={{ width: '30%' }}></div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div className="space-y-6">
            <div className="card">
              <div className="p-4 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                <h3 className="font-semibold text-surface-900 dark:text-white">Recent Jobs</h3>
                <NavLink to="/jobs" className="text-sm text-primary-600 hover:text-primary-700">
                  View all
                </NavLink>
              </div>
              <div className="table-container">
                <table className="table">
                  <thead>
                    <tr>
                      <th>Job ID</th>
                      <th>Type</th>
                      <th>Status</th>
                      <th>Progress</th>
                      <th>Created</th>
                    </tr>
                  </thead>
                  <tbody>
                    {recentJobs.map((job: Job) => (
                      <tr key={job.job_id}>
                        <td className="font-mono text-sm">{job.job_id}</td>
                        <td>{job.job_type}</td>
                        <td>
                          <span className={cn('badge', getStatusColor(job.status))}>
                            {getStatusIcon(job.status)}
                            {job.status}
                          </span>
                        </td>
                        <td>
                          <div className="flex items-center gap-2 w-48">
                            <div className="progress-bar flex-1">
                              <div className="progress-fill" style={{ width: `${job.total_tasks > 0 ? (job.completed_tasks / job.total_tasks) * 100 : 0}%` }}></div>
                            </div>
                            <span className="text-xs text-surface-500 ml-2">{job.completed_tasks}/{job.total_tasks}</span>
                          </div>
                        </td>
                        <td className="text-sm text-surface-500">{formatRelativeTime(job.created_at)}</td>
                      </tr>
                    ))}
                    {recentJobs.length === 0 && (
                      <tr>
                        <td colSpan={5} className="text-center py-8 text-surface-500">No recent jobs</td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>

              <div className="card mt-6">
                <div className="p-4 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                  <h3 className="font-semibold text-surface-900 dark:text-white">Connected Workers</h3>
                  <NavLink to="/computers" className="text-sm text-primary-600 hover:text-primary-700">
                    View all
                  </NavLink>
                </div>
                <div className="table-container">
                  <table className="table">
                    <thead>
                      <tr>
                        <th>Worker</th>
                        <th>Status</th>
                        <th>Slots</th>
                        <th>CPU / Mem</th>
                        <th>Last Seen</th>
                      </tr>
                    </thead>
                    <tbody>
                      {recentWorkers.map((worker: Worker) => (
                        <tr key={worker.worker_id}>
                          <td>
                            <div className="flex items-center gap-2">
                              <div className={cn('w-2 h-2 rounded-full', worker.is_host_worker ? 'bg-purple-500' : 'bg-green-500')} />
                              <span className="font-mono text-sm">{worker.worker_id}</span>
                            </div>
                          </td>
                          <td>
                            <span className={cn('badge', getStatusColor(worker.status))}>
                              {getStatusIcon(worker.status)}
                              {worker.status}
                            </span>
                          </td>
                          <td>{worker.available_slots}/{worker.max_concurrent_tasks}</td>
                          <td className="text-sm text-surface-600">
                            {worker.cpu_utilization.toFixed(1)}% / {worker.memory_utilization.toFixed(1)}%
                          </td>
                          <td className="text-sm text-surface-500">{formatRelativeTime(worker.last_heartbeat)}</td>
                        </tr>
                      ))}
                      {recentWorkers.length === 0 && (
                        <tr>
                          <td colSpan={5} className="text-center py-8 text-surface-500">No workers connected</td>
                        </tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div className="card p-6">
          <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Quick Actions</h3>
          <div className="grid grid-cols-2 gap-3">
            <button className="card-hover p-4 text-left group">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg group-hover:bg-primary-200 dark:group-hover:bg-primary-800/50 transition-colors">
                  <Briefcase className="w-5 h-5 text-primary-600 dark:text-primary-400" />
                </div>
                <div>
                  <p className="font-medium text-surface-900 dark:text-white">Submit Job</p>
                  <p className="text-sm text-surface-500">Run Monte Carlo Pi or Mandelbrot</p>
                </div>
              </div>
            </button>
            <button className="card-hover p-4 text-left group">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-green-100 dark:bg-green-900/30 rounded-lg group-hover:bg-green-200 dark:group-hover:bg-green-800/50 transition-colors">
                  <Plus className="w-5 h-5 text-green-600 dark:text-green-400" />
                </div>
                <div>
                  <p className="font-medium text-surface-900 dark:text-white">Add Worker</p>
                  <p className="text-sm text-surface-500">Connect a new computer</p>
                </div>
              </div>
            </button>
            <button className="card-hover p-4 text-left group">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-purple-100 dark:bg-purple-900/30 rounded-lg group-hover:bg-purple-200 dark:group-hover:bg-purple-800/50 transition-colors">
                  <Shield className="w-5 h-5 text-purple-600 dark:text-purple-400" />
                </div>
                <div>
                  <p className="font-medium text-surface-900 dark:text-white">Manage Adapters</p>
                  <p className="text-sm text-surface-500">Configure workload integrations</p>
                </div>
              </div>
            </button>
            <button className="card-hover p-4 text-left group">
              <div className="flex items-center gap-3">
                <div className="p-2 bg-orange-100 dark:bg-orange-900/30 rounded-lg group-hover:bg-orange-200 dark:group-hover:bg-orange-800/50 transition-colors">
                  <Settings className="w-5 h-5 text-orange-600 dark:text-orange-400" />
                </div>
                <div>
                  <p className="font-medium text-surface-900 dark:text-white">Settings</p>
                  <p className="text-sm text-surface-500">Configure cluster & security</p>
                </div>
              </div>
            </button>
          </div>

          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-6">
            <div className="card p-4 text-center">
              <div className="text-3xl font-bold text-primary-600 dark:text-primary-400">{status.coordinator_state?.online_workers || 0}/{status.coordinator_state?.total_workers || 0}</div>
              <p className="text-sm text-surface-500">Workers Online</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-3xl font-bold text-green-600 dark:text-green-400">{status.coordinator_state?.available_slots || 0}/{status.coordinator_state?.total_slots || 0}</div>
              <p className="text-sm text-surface-500">Slots Available</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-3xl font-bold text-purple-600 dark:text-purple-400">{status.coordinator_state?.active_jobs || 0}</div>
              <p className="text-sm text-surface-500">Active Jobs</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-3xl font-bold text-green-600 dark:text-green-400">{status.coordinator_state?.completed_jobs || 0}</div>
              <p className="text-sm text-surface-500">Completed</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

export default Overview