import { useEffect, useState } from 'react'
import {
  Cpu,
  MemoryStick,
  HardDrive,
  Wifi,
  CheckCircle,
  Clock,
  Zap,
  Loader2,
  AlertCircle,
  TrendingUp,
  Server,
  ArrowUpRight,
} from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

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
  gpus?: Array<{
    deviceId: number
    name: string
    vramMb: number
    computeCapability: string
    driverVersion: string
    cudaVersion: string
    utilizationPct: number
  }>
  supportedWorkloadTypes?: string[]
  runtimeCapabilities?: Array<{
    runtimeId: string
    version: string
    executablePath: string
    supportedDevices: string[]
    supportedWorkloads: string[]
  }>
}

interface Task {
  task_id: string
  job_id: string
  task_type: string
  status: string
  assigned_worker: string
  started_at?: number
  completed_at?: number
  created_at: number
  progress: number
  result?: any
  error?: string
}

export function WorkerDashboard() {
  const {
    GetWorkers,
    GetJobs,
    GetJobTasks,
    GetClusterStatus,
  } = useAppStore()

  const [worker, setWorker] = useState<Worker | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [loading, setLoading] = useState(true)
  const [clusterStatus, setClusterStatus] = useState<any>(null)

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 10000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async () => {
    setLoading(true)
    try {
      const [workers, status] = await Promise.all([
        GetWorkers(),
        GetClusterStatus(),
      ])

      // Find the current worker (non-host worker)
      const currentWorker = workers?.find((w: Worker) => !w.is_host_worker)
      if (currentWorker) {
        setWorker(currentWorker)
      }
      setClusterStatus(status)
    } catch (error) {
      console.error('Failed to load worker dashboard:', error)
    } finally {
      setLoading(false)
    }
  }

  const loadTasks = async () => {
    if (!worker) return
    try {
      const jobs = await GetJobs()
      // Get tasks for each job and filter for this worker
      let allTasks: Task[] = []
      for (const job of jobs || []) {
        const jobTasks = await GetJobTasks(job.job_id)
        const workerTasks = jobTasks?.filter((t: Task) => t.assigned_worker === worker.worker_id) || []
        allTasks = [...allTasks, ...workerTasks]
      }
      setTasks(allTasks)
    } catch (error) {
      console.error('Failed to load tasks:', error)
    }
  }

  // Load tasks when worker is available
  useEffect(() => {
    if (worker) {
      loadTasks()
    }
  }, [worker])

  // Calculate stats
  const completedTasks = tasks.filter(t => t.status === 'COMPLETED').length
  const activeTask = tasks.find(t => t.status === 'RUNNING' || t.status === 'STARTING')
  const computeTime = tasks
    .filter(t => t.status === 'COMPLETED' && t.started_at && t.completed_at)
    .reduce((sum, t) => sum + (t.completed_at! - t.started_at!), 0)

  const formatComputeTime = (ms: number) => {
    if (ms < 1000) return `${ms}ms`
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
    if (ms < 3600000) return `${(ms / 60000).toFixed(1)}m`
    return `${(ms / 3600000).toFixed(1)}h`
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 bg-gradient-to-br from-green-500 to-green-600 rounded-xl flex items-center justify-center">
            <Loader2 className="w-6 h-6 text-white animate-spin" />
          </div>
          <p className="text-text-secondary">Loading worker dashboard...</p>
        </div>
      </div>
    )
  }

  if (!worker) {
    return (
      <div className="text-center py-12 text-text-secondary">
        <Server className="w-12 h-12 mx-auto text-text-muted mb-4" />
        <h2 className="text-xl font-semibold text-text-primary mb-2">No Worker Found</h2>
        <p className="text-text-secondary max-w-md mx-auto">
          This machine is not registered as a worker. Connect to a cluster from the Worker Connection page.
        </p>
        <NavLink to="/worker-connection" className="btn-primary mt-4 inline-flex">
          <Zap className="w-4 h-4 mr-2" />
          Connect to Cluster
        </NavLink>
      </div>
    )
  }

  const isConnected = clusterStatus?.coordinatorState && clusterStatus.coordinatorState !== 'Offline'

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Worker Dashboard</h1>
          <p className="text-text-secondary mt-1">Monitor your local compute resources and tasks</p>
        </div>
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-surface border border-border/50 text-xs font-medium">
            <div className={cn('w-2 h-2 rounded-full', isConnected ? 'bg-green-500' : 'bg-text-muted')} style={isConnected ? { boxShadow: '0 0 8px rgba(34, 197, 94, 0.4)' } : {}} />
            <span className="text-text-primary">{isConnected ? 'Connected' : 'Disconnected'}</span>
          </div>
        </div>
      </div>

      {/* KPI Cards - Worker Focused */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="kpi-card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-text-secondary">Active Task</p>
              <p className="text-3xl font-bold text-text-primary mt-1">
                {activeTask ? '1' : '0'}
              </p>
              <p className="text-xs mt-1 flex items-center gap-1 text-text-secondary">
                {activeTask ? 'Running' : 'Idle'}
              </p>
            </div>
            <div className="p-3 rounded-xl bg-primary/20 text-primary">
              <Zap className="w-8 h-8" />
            </div>
          </div>
        </div>

        <div className="kpi-card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-text-secondary">Tasks Completed</p>
              <p className="text-3xl font-bold text-text-primary mt-1">{completedTasks}</p>
              <p className="text-xs mt-1 flex items-center gap-1 text-green-500">
                <TrendingUp className="w-3 h-3" />
                <span className="font-medium">All time</span>
              </p>
            </div>
            <div className="p-3 rounded-xl bg-green-500/20 text-green-500">
              <CheckCircle className="w-8 h-8" />
            </div>
          </div>
        </div>

        <div className="kpi-card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-text-secondary">Compute Time</p>
              <p className="text-3xl font-bold text-text-primary mt-1">{formatComputeTime(computeTime)}</p>
              <p className="text-xs mt-1 flex items-center gap-1 text-text-secondary">
                <Clock className="w-3 h-3" />
                <span className="font-medium">Total execution</span>
              </p>
            </div>
            <div className="p-3 rounded-xl bg-blue-500/20 text-blue-500">
              <Clock className="w-8 h-8" />
            </div>
          </div>
        </div>

        <div className="kpi-card">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-text-secondary">Local CPU Usage</p>
              <p className="text-3xl font-bold text-text-primary mt-1">{worker.cpu_utilization.toFixed(1)}%</p>
              <p className="text-xs mt-1 flex items-center gap-1 text-text-secondary">
                <Cpu className="w-3 h-3" />
                <span className="font-medium">{worker.cpu_cores} cores</span>
              </p>
            </div>
            <div className="p-3 rounded-xl bg-orange-500/20 text-orange-500">
              <Cpu className="w-8 h-8" />
            </div>
          </div>
        </div>
      </div>

      {/* Main Dashboard Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left Column - Current Task & Resource Usage */}
        <div className="lg:col-span-2 space-y-6">
          {/* Current Task Panel */}
          <div className="card p-6">
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-lg font-semibold text-text-primary">Current Task</h2>
              {activeTask && (
                <span className="badge bg-primary/20 text-primary">Running</span>
              )}
            </div>

            {activeTask ? (
              <div className="space-y-4">
                <div className="p-4 bg-surface rounded-xl border border-border">
                  <div className="flex items-start justify-between mb-3">
                    <div>
                      <h3 className="font-semibold text-text-primary">{activeTask.task_type}</h3>
                      <p className="text-sm text-text-secondary font-mono mt-1">{activeTask.task_id}</p>
                    </div>
                    <div className="text-right">
                      <p className="text-sm text-text-secondary">Job</p>
                      <p className="font-mono text-text-primary text-sm">{activeTask.job_id}</p>
                    </div>
                  </div>
                  <div className="space-y-2">
                    <div>
                      <div className="flex justify-between text-sm mb-1">
                        <span className="text-text-secondary">Progress</span>
                        <span className="font-medium">{activeTask.progress}%</span>
                      </div>
                      <div className="h-3 w-full bg-surface rounded-full overflow-hidden">
                        <div className="h-full bg-gradient-to-r from-primary to-accent transition-all duration-300" style={{ width: `${activeTask.progress}%` }}></div>
                      </div>
                    </div>
                    <div className="grid grid-cols-2 gap-4 text-sm">
                      <div>
                        <p className="text-text-secondary">Started</p>
                        <p className="font-mono text-text-primary">{activeTask.started_at ? new Date(activeTask.started_at).toLocaleTimeString() : 'Pending'}</p>
                      </div>
                      <div>
                        <p className="text-text-secondary">Elapsed</p>
                        <p className="font-mono text-text-primary">
                          {activeTask.started_at ? formatComputeTime(Date.now() - activeTask.started_at) : '—'}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>

                {activeTask.error && (
                  <div className="p-4 bg-red-900/20 border border-red-500/30 rounded-xl">
                    <div className="flex items-start gap-3">
                      <AlertCircle className="w-5 h-5 text-red-500 mt-0.5" />
                      <div>
                        <h4 className="font-medium text-red-400">Task Error</h4>
                        <p className="text-sm text-red-300 mt-1">{activeTask.error}</p>
                      </div>
                    </div>
                  </div>
                )}
              </div>
            ) : (
              <div className="text-center py-12">
                <div className="w-16 h-16 mx-auto mb-4 bg-surface rounded-xl flex items-center justify-center border border-border">
                  <Zap className="w-8 h-8 text-text-muted" />
                </div>
                <h3 className="text-lg font-medium text-text-primary mb-2">No Active Task</h3>
                <p className="text-text-secondary">Waiting for work from the coordinator...</p>
              </div>
            )}
          </div>

          {/* Local Resource Usage */}
          <div className="card p-6">
            <h2 className="text-lg font-semibold text-text-primary mb-6">Local Resource Usage</h2>
            <div className="space-y-4">
              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-text-secondary flex items-center gap-1">
                    <Cpu className="w-4 h-4" />
                    CPU Usage
                  </span>
                  <span className="font-medium">{worker.cpu_utilization.toFixed(1)}%</span>
                </div>
                <div className="h-3 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-primary to-primary-dark transition-all duration-500" style={{ width: `${Math.min(100, worker.cpu_utilization)}%` }}></div>
                </div>
                <p className="text-xs text-text-secondary mt-1">{worker.cpu_cores} cores • {worker.active_tasks} active task{worker.active_tasks !== 1 ? 's' : ''}</p>
              </div>

              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-text-secondary flex items-center gap-1">
                    <MemoryStick className="w-4 h-4" />
                    Memory Usage
                  </span>
                  <span className="font-medium">{worker.memory_utilization.toFixed(1)}%</span>
                </div>
                <div className="h-3 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-green-500 to-green-600 transition-all duration-500" style={{ width: `${Math.min(100, worker.memory_utilization)}%` }}></div>
                </div>
                <p className="text-xs text-text-secondary mt-1">
                  {worker.total_memory_bytes
                    ? `${(worker.total_memory_bytes / 1024 / 1024 / 1024).toFixed(1)} GB total • ${((worker.total_memory_bytes - (worker.available_memory_bytes || 0)) / 1024 / 1024 / 1024).toFixed(1)} GB used`
                    : 'Details unavailable'}
                </p>
              </div>

              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-text-secondary flex items-center gap-1">
                    <HardDrive className="w-4 h-4" />
                    Disk Usage
                  </span>
                  <span className="font-medium">
                    {worker.total_disk_bytes
                      ? `${((1 - (worker.available_disk_bytes || 0) / worker.total_disk_bytes) * 100).toFixed(1)}%`
                      : '0%'}
                  </span>
                </div>
                <div className="h-3 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-yellow-500 to-yellow-600 transition-all duration-500" style={{ width: '23%' }}></div>
                </div>
                <p className="text-xs text-text-secondary mt-1">
                  {worker.total_disk_bytes
                    ? `${(worker.total_disk_bytes / 1024 / 1024 / 1024).toFixed(1)} GB total`
                    : 'Details unavailable'}
                </p>
              </div>

              <div>
                <div className="flex justify-between text-sm mb-2">
                  <span className="text-text-secondary flex items-center gap-1">
                    <Wifi className="w-4 h-4" />
                    Network
                  </span>
                  <span className="font-medium">12 MB/s</span>
                </div>
                <div className="h-3 w-full bg-surface rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-r from-blue-500 to-blue-600 transition-all duration-500" style={{ width: '30%' }}></div>
                </div>
              </div>

              {/* GPU Resources */}
              {worker.gpus && worker.gpus.length > 0 && (
                <div className="border-t border-border pt-4 mt-4">
                  <h3 className="text-sm font-medium text-text-secondary mb-3">GPU Resources</h3>
                  <div className="space-y-3">
                    {worker.gpus.map((gpu, idx) => (
                      <div key={idx} className="p-3 bg-surface rounded-lg border border-border">
                        <div className="flex items-center justify-between">
                          <div className="flex items-center gap-3">
                            <Cpu className="w-5 h-5 text-primary" />
                            <div>
                              <p className="font-medium text-text-primary">{gpu.name}</p>
                              <p className="text-sm text-text-secondary">{gpu.vramMb} MB VRAM</p>
                            </div>
                          </div>
                          <div className="text-right">
                            <p className="font-medium text-text-primary">{gpu.utilizationPct?.toFixed(1) || 0}%</p>
                            <p className="text-xs text-text-secondary">Utilization</p>
                          </div>
                        </div>
                        <div className="h-2 w-full bg-surface rounded-full overflow-hidden mt-2">
                          <div className="h-full bg-gradient-to-r from-purple-500 to-purple-600" style={{ width: `${gpu.utilizationPct || 0}%` }}></div>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Right Column - Worker Info & Recent Tasks */}
        <div className="space-y-6">
          {/* Worker Info Card */}
          <div className="card p-6">
            <div className="flex items-center gap-4 mb-6">
              <div className="w-14 h-14 bg-green-500/20 rounded-xl flex items-center justify-center">
                <Server className="w-7 h-7 text-green-500" />
              </div>
              <div>
                <h2 className="text-xl font-semibold text-text-primary">{worker.worker_id}</h2>
                <p className="text-text-secondary">{worker.hostname}</p>
              </div>
            </div>

            <div className="space-y-3">
              <div className="flex justify-between text-sm">
                <span className="text-text-secondary">Status</span>
                <span className={cn('badge', getStatusColor(worker.status))}>
                  {getStatusIcon(worker.status)} {worker.status}
                </span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-text-secondary">Execution Slots</span>
                <span className="font-mono text-text-primary">{worker.available_slots}/{worker.max_concurrent_tasks}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-text-secondary">CPU Cores</span>
                <span className="font-mono text-text-primary">{worker.cpu_cores}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-text-secondary">Memory</span>
                <span className="font-mono text-text-primary">
                  {worker.total_memory_bytes ? `${(worker.total_memory_bytes / 1024 / 1024 / 1024).toFixed(1)} GB` : 'N/A'}
                </span>
              </div>
              {worker.os && (
                <div className="flex justify-between text-sm">
                  <span className="text-text-secondary">OS</span>
                  <span className="font-mono text-text-primary">{worker.os} ({worker.arch})</span>
                </div>
              )}
              <div className="flex justify-between text-sm">
                <span className="text-text-secondary">Registered</span>
                <span className="font-mono text-text-primary">{new Date(worker.registered_at).toLocaleDateString()}</span>
              </div>
            </div>
          </div>

          {/* Supported Workloads */}
          {worker.supportedWorkloadTypes && worker.supportedWorkloadTypes.length > 0 && (
            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">Supported Workloads</h3>
              <div className="flex flex-wrap gap-2">
                {worker.supportedWorkloadTypes.map((type) => (
                  <span key={type} className="badge bg-primary/20 text-primary">{type}</span>
                ))}
              </div>
            </div>
          )}

          {/* Recent Tasks */}
          <div className="card">
            <div className="p-4 border-b border-border flex items-center justify-between">
              <h3 className="font-semibold text-text-primary">Recent Tasks</h3>
              <NavLink to="/my-tasks" className="text-sm text-primary hover:text-accent flex items-center gap-1">
                View all
                <ArrowUpRight className="w-3 h-3" />
              </NavLink>
            </div>
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>Task</th>
                    <th>Type</th>
                    <th>Status</th>
                    <th>Progress</th>
                    <th>Time</th>
                  </tr>
                </thead>
                <tbody>
                  {tasks.slice(0, 10).map((task: Task) => (
                    <tr key={task.task_id}>
                      <td className="font-mono text-sm">{task.task_id}</td>
                      <td>{task.task_type}</td>
                      <td>
                        <span className={cn('badge', getStatusColor(task.status))}>
                          {getStatusIcon(task.status)} {task.status}
                        </span>
                      </td>
                      <td>
                        <div className="flex items-center gap-2 w-40">
                          <div className="h-2 w-full bg-surface rounded-full overflow-hidden flex-1">
                            <div className="h-full bg-gradient-to-r from-primary to-accent transition-all duration-300" style={{ width: `${task.progress}%` }}></div>
                          </div>
                          <span className="text-xs text-text-secondary ml-2">{task.progress}%</span>
                        </div>
                      </td>
                      <td className="text-sm text-text-secondary">
                        {task.started_at
                          ? formatComputeTime(task.completed_at ? task.completed_at - task.started_at : Date.now() - task.started_at)
                          : '—'}
                      </td>
                    </tr>
                  ))}
                  {tasks.length === 0 && (
                    <tr>
                      <td colSpan={5} className="text-center py-8 text-text-secondary">No tasks executed yet</td>
                    </tr>
                  )}
                </tbody>
              </table>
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

export default WorkerDashboard