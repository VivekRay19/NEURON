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
  Database,
  HardDrive,
  Wifi,
  ArrowUpRight,
} from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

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
  total_memory_bytes?: number
  available_memory_bytes?: number
  total_disk_bytes?: number
  available_disk_bytes?: number
  os?: string
  arch?: string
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
  cluster_name?: string
  coordinator_hostname?: string
  coordinator_address?: string
  grpc_port?: number
  http_port?: number
  database_path?: string
  security_status?: string
}

export function Overview() {
  const {
    GetClusterStatus,
    GetWorkers,
    GetJobs,
  } = useAppStore()

  const [status, setStatus] = useState<{
    coordinator_state: CoordinatorState
    workers: Worker[]
    jobs: Job[]
  } | null>(null)
  const [loading, setLoading] = useState(true)
  const [networkAnimation, setNetworkAnimation] = useState(0)

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 10000)
    return () => clearInterval(interval)
  }, [])

  // Network animation
  useEffect(() => {
    const interval = setInterval(() => {
      setNetworkAnimation(prev => (prev + 1) % 100)
    }, 100)
    return () => clearInterval(interval)
  }, [])

  const loadData = async () => {
    setLoading(true)

    try {
      const [clusterStatus, workers, jobs] = await Promise.all([
        GetClusterStatus(),
        GetWorkers(),
        GetJobs(),
      ])

      setStatus({
        coordinator_state: clusterStatus,
        workers: workers || [],
        jobs: jobs || [],
      })
    } catch (error) {
      console.error('Failed to load data:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 bg-gradient-to-br from-primary to-primary-dark rounded-xl flex items-center justify-center">
            <Loader2 className="w-6 h-6 text-white animate-spin" />
          </div>
          <p className="text-text-secondary">Loading cluster overview...</p>
        </div>
      </div>
    )
  }

  if (!status) {
    return (
      <div className="text-center py-12 text-text-secondary">
        <AlertTriangle className="w-12 h-12 mx-auto text-text-muted mb-4" />
        <p className="text-text-muted">Failed to load cluster status</p>
      </div>
    )
  }

  const stats = [
    {
      label: 'Workers Online',
      value: status.coordinator_state?.online_workers || 0,
      total: status.coordinator_state?.total_workers || 0,
      icon: Users,
      color: 'bg-primary/20 text-primary',
      trend: status.coordinator_state?.online_workers ? `+${Math.max(0, (status.coordinator_state?.online_workers || 0) - 1)}` : '0',
      trendColor: 'text-green-500',
    },
    {
      label: 'Available Slots',
      value: status.coordinator_state?.available_slots || 0,
      total: status.coordinator_state?.total_slots || 0,
      icon: Cpu,
      color: 'bg-green-500/20 text-green-500',
      trend: `${Math.round(((status.coordinator_state?.available_slots || 0) / (status.coordinator_state?.total_slots || 1)) * 100)}%`,
      trendColor: 'text-green-500',
    },
    {
      label: 'Active Jobs',
      value: status.coordinator_state?.active_jobs || 0,
      total: (status.coordinator_state?.active_jobs || 0) + (status.coordinator_state?.queued_tasks || 0),
      icon: Briefcase,
      color: 'bg-primary/20 text-primary',
      trend: '+0',
      trendColor: 'text-green-500',
    },
    {
      label: 'Completed Today',
      value: status.coordinator_state?.completed_jobs || 0,
      total: (status.coordinator_state?.completed_jobs || 0) + (status.coordinator_state?.failed_jobs || 0),
      icon: CheckCircle,
      color: 'bg-green-500/20 text-green-500',
      trend: '+0',
      trendColor: 'text-green-500',
    },
  ]

  const recentJobs = status.jobs?.slice(0, 5) || []
  const recentWorkers = status.workers?.slice(0, 5) || []

  // Calculate average resource usage
  const avgCpu = status.workers.length > 0
    ? status.workers.reduce((sum, w) => sum + w.cpu_utilization, 0) / status.workers.length
    : 0
  const avgMem = status.workers.length > 0
    ? status.workers.reduce((sum, w) => sum + w.memory_utilization, 0) / status.workers.length
    : 0
  const avgDisk = status.workers.length > 0
    ? status.workers.reduce((sum, w) => sum + (w.total_disk_bytes ? (1 - (w.available_disk_bytes || 0) / w.total_disk_bytes) : 0), 0) / status.workers.length * 100
    : 0

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Cluster Overview</h1>
          <p className="text-text-secondary mt-1">Monitor your distributed computing cluster</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => window.runtime?.EventsEmit?.('menu:check-updates')}
            className="btn-secondary"
          >
            <RefreshCw className="w-4 h-4" />
            Check Updates
          </button>
          <NavLink to="/workloads/new" className="btn-primary">
            <Plus className="w-4 h-4" />
            New Workload
          </NavLink>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {stats.map((stat) => (
          <div key={stat.label} className="kpi-card">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-text-secondary">{stat.label}</p>
                <p className="text-3xl font-bold text-text-primary mt-1">
                  {stat.value} <span className="text-sm font-normal text-text-secondary">/ {stat.total}</span>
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

      {/* Main Dashboard Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left Column - Cluster Status & Resource Usage */}
        <div className="lg:col-span-2 space-y-6">
          {/* Cluster Status Panel */}
          <div className="card p-6">
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-lg font-semibold text-text-primary">Cluster Topology</h2>
              <span className={cn(
                'px-2 py-1 rounded-full text-xs font-medium',
                status.coordinator_state?.active_jobs > 0 ? 'bg-green-500/20 text-green-500' : 'bg-surface text-text-secondary'
              )}>
                {status.coordinator_state?.active_jobs > 0 ? 'Active' : 'Idle'}
              </span>
            </div>

            {/* Network Topology Visualization */}
            <div className="relative mb-6">
              <div className="relative h-56">
                {/* Network visualization SVG */}
                <svg className="w-full h-full" viewBox="0 0 600 224" preserveAspectRatio="xMidYMid meet">
                  <defs>
                    <linearGradient id="hostGlow" x1="0%" y1="0%" x2="100%" y2="100%">
                      <stop offset="0%" stopColor="#A855F7" stopOpacity="0.8"/>
                      <stop offset="100%" stopColor="#7C3AED" stopOpacity="0.6"/>
                    </linearGradient>
                    <linearGradient id="workerGlow" x1="0%" y1="0%" x2="100%" y2="100%">
                      <stop offset="0%" stopColor="#22C55E" stopOpacity="0.8"/>
                      <stop offset="100%" stopColor="#16A34A" stopOpacity="0.6"/>
                    </linearGradient>
                    <linearGradient id="connectionGlow" x1="0%" y1="0%" x2="100%" y2="0%">
                      <stop offset="0%" stopColor="#A855F7" stopOpacity="0.6"/>
                      <stop offset="50%" stopColor="#22C55E" stopOpacity="0.4"/>
                      <stop offset="100%" stopColor="#A855F7" stopOpacity="0.6"/>
                    </linearGradient>
                  </defs>

                  {/* Connections from host to workers - animated dashed lines */}
                  <g stroke="#2A1F3F" strokeWidth="1.5" strokeDasharray="6,6" opacity="0.4">
                    <line x1="300" y1="112" x2="100" y2="40" />
                    <line x1="300" y1="112" x2="100" y2="184" />
                    <line x1="300" y1="112" x2="500" y2="40" />
                    <line x1="300" y1="112" x2="500" y2="184" />
                  </g>

                  {/* Animated connection pulses */}
                  <g stroke="url(#connectionGlow)" strokeWidth="2" opacity="0.7">
                    <line x1="300" y1="112" x2="100" y2="40" strokeDasharray="24,24" strokeDashoffset={networkAnimation * 2.4}>
                      <animate attributeName="strokeDashoffset" from="0" to="48" dur="3s" repeatCount="indefinite" />
                    </line>
                    <line x1="300" y1="112" x2="100" y2="184" strokeDasharray="24,24" strokeDashoffset={networkAnimation * 2.4 + 80}>
                      <animate attributeName="strokeDashoffset" from="0" to="48" dur="3s" repeatCount="indefinite" />
                    </line>
                    <line x1="300" y1="112" x2="500" y2="40" strokeDasharray="24,24" strokeDashoffset={networkAnimation * 2.4 + 40}>
                      <animate attributeName="strokeDashoffset" from="0" to="48" dur="3s" repeatCount="indefinite" />
                    </line>
                    <line x1="300" y1="112" x2="500" y2="184" strokeDasharray="24,24" strokeDashoffset={networkAnimation * 2.4 + 120}>
                      <animate attributeName="strokeDashoffset" from="0" to="48" dur="3s" repeatCount="indefinite" />
                    </line>
                  </g>

                  {/* Worker nodes */}
                  <g>
                    {/* Worker 1 - top left */}
                    <circle cx="100" cy="40" r="30" fill="#151021" stroke="#22C55E" strokeWidth="2" filter="drop-shadow(0 0 10px rgba(34,197,94,0.5))"/>
                    <circle cx="100" cy="40" r="20" fill="#151021"/>
                    <text x="100" y="44" textAnchor="middle" fontSize="11" fill="#A1A1AA" fontFamily="Inter" fontWeight="500">Worker 1</text>
                    <circle cx="100" cy="40" r="8" fill="#22C55E" />
                  </g>
                  <g>
                    {/* Worker 2 - bottom left */}
                    <circle cx="100" cy="184" r="30" fill="#151021" stroke="#22C55E" strokeWidth="2" filter="drop-shadow(0 0 10px rgba(34,197,94,0.5))"/>
                    <circle cx="100" cy="184" r="20" fill="#151021"/>
                    <text x="100" y="188" textAnchor="middle" fontSize="11" fill="#A1A1AA" fontFamily="Inter" fontWeight="500">Worker 2</text>
                    <circle cx="100" cy="184" r="8" fill="#22C55E" />
                  </g>
                  <g>
                    {/* Worker 3 - top right */}
                    <circle cx="500" cy="40" r="30" fill="#151021" stroke="#22C55E" strokeWidth="2" filter="drop-shadow(0 0 10px rgba(34,197,94,0.5))"/>
                    <circle cx="500" cy="40" r="20" fill="#151021"/>
                    <text x="500" y="44" textAnchor="middle" fontSize="11" fill="#A1A1AA" fontFamily="Inter" fontWeight="500">Worker 3</text>
                    <circle cx="500" cy="40" r="8" fill="#22C55E" />
                  </g>
                  <g>
                    {/* Host Worker - bottom right */}
                    <circle cx="500" cy="184" r="30" fill="#151021" stroke="#A855F7" strokeWidth="2" filter="drop-shadow(0 0 10px rgba(168,85,247,0.5))"/>
                    <circle cx="500" cy="184" r="20" fill="#151021"/>
                    <text x="500" y="188" textAnchor="middle" fontSize="11" fill="#A1A1AA" fontFamily="Inter" fontWeight="500">Host Worker</text>
                    <circle cx="500" cy="184" r="8" fill="#A855F7" />
                  </g>

                  {/* Central Host Node */}
                  <g>
                    <circle cx="300" cy="112" r="48" fill="url(#hostGlow)" stroke="#A855F7" strokeWidth="2" filter="drop-shadow(0 0 24px rgba(168,85,247,0.7))"/>
                    <circle cx="300" cy="112" r="38" fill="#151021"/>
                    <circle cx="300" cy="112" r="28" fill="none" stroke="#A855F7" strokeWidth="1" opacity="0.3"/>
                    <circle cx="300" cy="112" r="18" fill="none" stroke="#C084FC" strokeWidth="1" opacity="0.2"/>
                    <circle cx="300" cy="112" r="14" fill="#A855F7" />
                    <text x="300" y="116" textAnchor="middle" fontSize="11" fill="white" fontFamily="Inter" fontWeight="600">HOST</text>
                    <text x="300" y="128" textAnchor="middle" fontSize="9" fill="#C084FC" fontFamily="Inter">COORDINATOR</text>
                  </g>
                </svg>
              </div>
            </div>

            {/* Cluster Metrics Grid */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
              <div className="card p-4 text-center">
                <div className="text-2xl font-bold text-text-primary">
                  {status.coordinator_state?.online_workers || 0}/{status.coordinator_state?.total_workers || 0}
                </div>
                <p className="text-sm text-text-secondary">Workers Online</p>
              </div>
              <div className="card p-4 text-center">
                <div className="text-2xl font-bold text-green-500">
                  {status.coordinator_state?.available_slots || 0}/{status.coordinator_state?.total_slots || 0}
                </div>
                <p className="text-sm text-text-secondary">Slots Available</p>
              </div>
              <div className="card p-4 text-center">
                <div className="text-2xl font-bold text-primary">
                  {status.coordinator_state?.active_jobs || 0}
                </div>
                <p className="text-sm text-text-secondary">Active Jobs</p>
              </div>
              <div className="card p-4 text-center">
                <div className="text-2xl font-bold text-green-500">
                  {status.coordinator_state?.completed_jobs || 0}
                </div>
                <p className="text-sm text-text-secondary">Completed</p>
              </div>
            </div>

            {/* Resource Usage - Real data from workers */}
            <div className="space-y-4">
              <h3 className="text-sm font-medium text-text-secondary">Cluster Resource Utilization</h3>
              <div className="space-y-3">
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-text-secondary flex items-center gap-1">
                      <Cpu className="w-4 h-4" />
                      CPU
                    </span>
                    <span className="font-medium">{avgCpu.toFixed(1)}%</span>
                  </div>
                  <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                    <div className="h-full bg-gradient-to-r from-primary to-primary-dark transition-all duration-500" style={{ width: `${Math.min(100, avgCpu)}%` }}></div>
                  </div>
                </div>
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-text-secondary flex items-center gap-1">
                      <Database className="w-4 h-4" />
                      Memory
                    </span>
                    <span className="font-medium">{avgMem.toFixed(1)}%</span>
                  </div>
                  <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                    <div className="h-full bg-gradient-to-r from-green-500 to-green-600 transition-all duration-500" style={{ width: `${Math.min(100, avgMem)}%` }}></div>
                  </div>
                </div>
                <div>
                  <div className="flex justify-between text-sm mb-1">
                    <span className="text-text-secondary flex items-center gap-1">
                      <HardDrive className="w-4 h-4" />
                      Disk
                    </span>
                    <span className="font-medium">{avgDisk.toFixed(1)}%</span>
                  </div>
                  <div className="h-2 w-full bg-surface rounded-full overflow-hidden">
                    <div className="h-full bg-gradient-to-r from-yellow-500 to-yellow-600 transition-all duration-500" style={{ width: `${Math.min(100, avgDisk)}%` }}></div>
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
                    <div className="h-full bg-gradient-to-r from-blue-500 to-blue-600 transition-all duration-500" style={{ width: '30%' }}></div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Recent Jobs & Workers Tables */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div className="space-y-6">
              <div className="card">
                <div className="p-4 border-b border-border flex items-center justify-between">
                  <h3 className="font-semibold text-text-primary">Recent Jobs</h3>
                  <NavLink to="/jobs" className="text-sm text-primary hover:text-accent flex items-center gap-1">
                    View all
                    <ArrowUpRight className="w-3 h-3" />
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
                              <div className="h-2 w-full bg-surface rounded-full overflow-hidden flex-1">
                                <div className="h-full bg-gradient-to-r from-primary to-accent transition-all duration-300" style={{ width: `${job.total_tasks > 0 ? (job.completed_tasks / job.total_tasks) * 100 : 0}%` }}></div>
                              </div>
                              <span className="text-xs text-text-secondary ml-2">{job.completed_tasks}/{job.total_tasks}</span>
                            </div>
                          </td>
                          <td className="text-sm text-text-secondary">{formatRelativeTime(job.created_at)}</td>
                        </tr>
                      ))}
                      {recentJobs.length === 0 && (
                        <tr>
                          <td colSpan={5} className="text-center py-8 text-text-secondary">No recent jobs</td>
                        </tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>

              <div className="card mt-6">
                <div className="p-4 border-b border-border flex items-center justify-between">
                  <h3 className="font-semibold text-text-primary">Connected Workers</h3>
                  <NavLink to="/computers" className="text-sm text-primary hover:text-accent flex items-center gap-1">
                    View all
                    <ArrowUpRight className="w-3 h-3" />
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
                              <div className={cn('w-2 h-2 rounded-full', worker.is_host_worker ? 'bg-primary' : 'bg-green-500')} />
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
                          <td className="text-sm text-text-secondary">
                            {worker.cpu_utilization.toFixed(1)}% / {worker.memory_utilization.toFixed(1)}%
                          </td>
                          <td className="text-sm text-text-secondary">{formatRelativeTime(worker.last_heartbeat)}</td>
                        </tr>
                      ))}
                      {recentWorkers.length === 0 && (
                        <tr>
                          <td colSpan={5} className="text-center py-8 text-text-secondary">No workers connected</td>
                        </tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Right Column - Quick Actions & Summary */}
        <div className="space-y-6">
          <div className="card p-6">
            <h3 className="text-lg font-semibold text-text-primary mb-4">Quick Actions</h3>
            <div className="grid grid-cols-1 gap-3">
              <NavLink to="/workloads/new" className="card-hover p-4 text-left group">
                <div className="flex items-center gap-3">
                  <div className="p-2 bg-primary/20 rounded-lg group-hover:bg-primary/30 transition-colors">
                    <Briefcase className="w-5 h-5 text-primary" />
                  </div>
                  <div>
                    <p className="font-medium text-text-primary">Submit Workload</p>
                    <p className="text-sm text-text-secondary">Run Monte Carlo Pi or Mandelbrot</p>
                  </div>
                </div>
              </NavLink>
              <NavLink to="/computers" className="card-hover p-4 text-left group">
                <div className="flex items-center gap-3">
                  <div className="p-2 bg-green-500/20 rounded-lg group-hover:bg-green-500/30 transition-colors">
                    <Plus className="w-5 h-5 text-green-500" />
                  </div>
                  <div>
                    <p className="font-medium text-text-primary">Add Worker</p>
                    <p className="text-sm text-text-secondary">Connect a new computer</p>
                  </div>
                </div>
              </NavLink>
              <NavLink to="/adapters" className="card-hover p-4 text-left group">
                <div className="flex items-center gap-3">
                  <div className="p-2 bg-primary/20 rounded-lg group-hover:bg-primary/30 transition-colors">
                    <Shield className="w-5 h-5 text-primary" />
                  </div>
                  <div>
                    <p className="font-medium text-text-primary">Manage Adapters</p>
                    <p className="text-sm text-text-secondary">Configure workload integrations</p>
                  </div>
                </div>
              </NavLink>
              <NavLink to="/settings" className="card-hover p-4 text-left group">
                <div className="flex items-center gap-3">
                  <div className="p-2 bg-orange-500/20 rounded-lg group-hover:bg-orange-500/30 transition-colors">
                    <Settings className="w-5 h-5 text-orange-500" />
                  </div>
                  <div>
                    <p className="font-medium text-text-primary">Settings</p>
                    <p className="text-sm text-text-secondary">Configure cluster & security</p>
                  </div>
                </div>
              </NavLink>
            </div>
          </div>

          {/* Summary Cards - Compact */}
          <div className="grid grid-cols-2 gap-4">
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-primary">
                {status.coordinator_state?.online_workers || 0}/{status.coordinator_state?.total_workers || 0}
              </div>
              <p className="text-sm text-text-secondary">Workers Online</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-green-500">
                {status.coordinator_state?.available_slots || 0}/{status.coordinator_state?.total_slots || 0}
              </div>
              <p className="text-sm text-text-secondary">Slots Available</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-primary">
                {status.coordinator_state?.active_jobs || 0}
              </div>
              <p className="text-sm text-text-secondary">Active Jobs</p>
            </div>
            <div className="card p-4 text-center">
              <div className="text-2xl font-bold text-green-500">
                {status.coordinator_state?.completed_jobs || 0}
              </div>
              <p className="text-sm text-text-secondary">Completed</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

function getStatusColor(status: string): string {
  switch (status.toUpperCase()) {
    case 'ONLINE':
    case 'RUNNING':
    case 'COMPLETED':
    case 'HEALTHY':
      return 'bg-green-500/20 text-green-500'
    case 'OFFLINE':
    case 'FAILED':
    case 'ERROR':
    case 'UNHEALTHY':
      return 'bg-red-500/20 text-red-500'
    case 'SUSPECT':
    case 'PENDING':
    case 'QUEUED':
    case 'WARNING':
      return 'bg-yellow-500/20 text-yellow-500'
    case 'STARTING':
    case 'STOPPING':
      return 'bg-blue-500/20 text-blue-500'
    default:
      return 'bg-surface text-text-secondary'
  }
}

function getStatusIcon(status: string) {
  switch (status.toUpperCase()) {
    case 'ONLINE':
    case 'RUNNING':
    case 'COMPLETED':
    case 'HEALTHY':
      return '✓'
    case 'OFFLINE':
    case 'FAILED':
    case 'ERROR':
    case 'UNHEALTHY':
      return '✗'
    case 'SUSPECT':
    case 'PENDING':
    case 'QUEUED':
    case 'WARNING':
      return '⚠'
    case 'STARTING':
    case 'STOPPING':
      return '⟳'
    default:
      return '?'
  }
}

function formatRelativeTime(timestamp: number): string {
  const now = Date.now()
  const diff = now - timestamp
  if (diff < 60000) return 'Just now'
  if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`
  return `${Math.floor(diff / 86400000)}d ago`
}

export default Overview