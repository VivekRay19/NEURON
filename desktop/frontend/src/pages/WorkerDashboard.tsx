import { useState, useEffect } from 'react'
import {
  Server,
  Users,
  Play,
  CheckCircle,
  Monitor,
  Wifi,
  AlertTriangle,
  Activity,
  TrendingUp,
  Dropper,
  LayoutGrid,
  HardDrive,
  Smartphone,
  RefreshCw,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { formatBytes, formatDuration, formatRelativeTime, getStatusColor } from '../lib/utils'
import { cn } from '../lib/utils'

export function WorkerDashboard() {
  const { clusterStatus, workers, jobs, GetClusterStatus, GetWorkers, GetJobs, addNotification } = useAppStore()
  const [refreshInterval, setRefreshInterval] = useState<NodeJS.Timeout | null>(null)
  const [isConnected, setIsConnected] = useState(false)
  const [isAvailable, setIsAvailable] = useState(true)

  useEffect(() => {
    GetClusterStatus()
    GetWorkers()
    GetJobs()

    refreshInterval = setInterval(() => {
      GetClusterStatus()
      GetWorkers()
      GetJobs()
    }, 5000)

    return () => {
      if (refreshInterval) clearInterval(refreshInterval)
    }
  }, [GetClusterStatus, GetWorkers, GetJobs])

  useEffect(() => {
    setIsConnected(clusterStatus?.coordinatorState !== 'Offline' && clusterStatus?.coordinatorState !== '')
  }, [clusterStatus])

  const activeTasks = jobs.filter(j => j.status === 'RUNNING').length
  const completedTasks = jobs.filter(j => j.status === 'COMPLETED').length

  const kpiCards = [
    {
      title: 'Active Tasks',
      value: activeTasks,
      icon: Play,
      color: 'text-[#A855F7]',
      subtitle: 'Currently executing',
    },
    {
      title: 'Completed Tasks',
      value: completedTasks,
      icon: CheckCircle,
      color: 'text-[#22C55E]',
      subtitle: 'Successfully finished',
    },
    {
      title: 'Compute Time',
      value: '0h',
      icon: Activity,
      color: 'text-[#3B82F6]',
      subtitle: 'Total contribution',
    },
    {
      title: 'CPU Usage',
      value: '0%',
      icon: Monitor,
      color: 'text-[#A855F7]',
      subtitle: 'Current utilization',
    },
  ]

  const currentTask = jobs.find(j => j.status === 'RUNNING')

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Worker Dashboard</h1>
          <p className="text-[#A1A1AA]">Monitor your compute contribution and tasks</p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={() => setIsAvailable(!isAvailable)}
            className={cn('btn', isAvailable ? 'btn-secondary' : 'btn-primary', 'flex items-center gap-2')}
          >
            {isAvailable ? (
              <>
                <Pause className="w-4 h-4" />
                Pause Availability
              </>
            ) : (
              <>
                <Play className="w-4 h-4" />
                Resume Availability
              </>
            )}
          </button>
          <button
            onClick={() => {
              addNotification({ type: 'warning', title: 'Disconnect', message: 'Worker disconnect functionality requires backend implementation' })
            }}
            className="btn-ghost flex items-center gap-2"
          >
            <Wifi className="w-4 h-4" />
            Disconnect
          </button>
        </div>
      </div>

      {/* Connection Status */}
      <div className="card p-5">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h2 className="font-bold text-white">Connection Status</h2>
            <p className="text-sm text-[#A1A1AA]">Connected to NEURON cluster coordinator</p>
          </div>
          <div className="flex items-center gap-3">
            <span className={cn('flex items-center gap-2 px-3 py-1.5 rounded-full text-xs font-medium', isConnected ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#EF4444]/20 text-[#EF4444] border border-[#EF4444]/20')}>
              <div className={cn('w-2 h-2 rounded-full', isConnected ? 'bg-[#22C55E] animate-pulse' : 'bg-[#EF4444]')} />
              {isConnected ? 'Connected to Host' : 'Disconnected'}
            </span>
          </div>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-1">Coordinator Address</p>
            <p className="text-sm text-white font-mono">localhost:50051</p>
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-1">Worker Status</p>
            <p className="text-sm text-white">{isAvailable ? 'Available' : 'Paused'}</p>
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-1">Last Heartbeat</p>
            <p className="text-sm text-white">Just now</p>
          </div>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {kpiCards.map((card) => (
          <div key={card.title} className="card p-5">
            <div className="flex items-center justify-between mb-3">
              <div className="w-10 h-10 rounded-xl bg-[#1A1A2E] flex items-center justify-center">
                <card.icon className="w-5 h-5" className={cn(card.color)} />
              </div>
              <div className="text-right">
                <p className="text-xs text-[#6B6B6B] uppercase tracking-wider">{card.subtitle}</p>
              </div>
            </div>
            <div className="flex items-baseline gap-1">
              <span className="text-3xl font-bold text-white">{card.value}</span>
            </div>
            <h3 className="text-sm font-medium text-[#A1A1AA] mt-2">{card.title}</h3>
          </div>
        ))}
      </div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Current Task */}
        <div className="lg:col-span-2">
          <div className="card p-6">
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-lg font-bold text-white">Current Task</h2>
              {currentTask && (
                <span className={cn('px-2 py-1 rounded text-xs font-medium', 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20')}>
                  Running
                </span>
              )}
            </div>
            {currentTask ? (
              <div className="space-y-4">
                <div>
                  <p className="text-sm font-medium text-[#A1A1AA]">Workload</p>
                  <p className="text-lg font-bold text-white">{currentTask.jobType}</p>
                </div>
                <div>
                  <p className="text-sm font-medium text-[#A1A1AA]">Task ID</p>
                  <p className="text-sm text-[#A1A1AA] font-mono truncate">{currentTask.jobId}</p>
                </div>
                <div>
                  <p className="text-sm font-medium text-[#A1A1AA]">Progress</p>
                  <div className="mt-2">
                    <div className="w-full bg-[#2A1F3F] h-2.5 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full transition-all duration-500" style={{ width: '65%' }} />
                    </div>
                    <div className="flex justify-between text-xs text-[#A1A1AA] mt-1">
                      <span>65%</span>
                      <span>Est. 2m 14s remaining</span>
                    </div>
                  </div>
                </div>
                <div className="flex items-center justify-between pt-3 border-t border-[#2A1F3F]/50">
                  <div>
                    <p className="text-xs text-[#6B6B6B]">Elapsed Time</p>
                    <p className="text-sm text-white">4m 32s</p>
                  </div>
                  <div>
                    <p className="text-xs text-[#6B6B6B]">CPU Allocated</p>
                    <p className="text-sm text-white">2 cores</p>
                  </div>
                </div>
              </div>
            ) : (
              <div className="text-center py-12">
                <Play className="w-12 h-12 text-[#6B6B6B] mb-4" />
                <h3 className="text-lg font-medium text-white">No Active Task</h3>
                <p className="text-[#A1A1AA] mt-2">Your worker is available and waiting for task assignments.</p>
                <div className="mt-6">
                  <button className="btn-secondary flex items-center justify-center gap-2">
                    <RefreshCw className="w-4 h-4" />
                    Refresh Status
                  </button>
                </div>
              </div>
            )}
          </div>

          {/* Resource Charts */}
          <div className="card p-6 mt-6 lg:mt-0">
            <h2 className="text-lg font-bold text-white mb-4">Resource Usage</h2>
            <div className="grid grid-cols-2 gap-4">
              <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
                <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">CPU</p>
                <div className="w-full bg-[#1A1A2E] h-3 rounded-full overflow-hidden mb-2">
                  <div className="h-full bg-[#A855F7] rounded-full" style={{ width: '45%' }} />
                </div>
                <div className="flex justify-between text-xs text-[#A1A1AA]">
                  <span>45%</span>
                  <span>2.1 cores / 4.0 cores</span>
                </div>
              </div>
              <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
                <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">Memory</p>
                <div className="w-full bg-[#1A1A2E] h-3 rounded-full overflow-hidden mb-2">
                  <div className="h-full bg-[#22C55E] rounded-full" style={{ width: '62%' }} />
                </div>
                <div className="flex justify-between text-xs text-[#A1A1AA]">
                  <span>62%</span>
                  <span>8.4 GB / 13.5 GB</span>
                </div>
              </div>
            </div>
            <div className="mt-6 p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
              <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">Disk</p>
              <div className="w-full bg-[#1A1A2E] h-3 rounded-full overflow-hidden mb-2">
                <div className="h-full bg-[#3B82F6] rounded-full" style={{ width: '28%' }} />
              </div>
              <div className="flex justify-between text-xs text-[#A1A1AA]">
                <span>28%</span>
                <span>140 GB / 500 GB</span>
              </div>
            </div>
          </div>
        </div>

        {/* Right Sidebar - System Info & Recent Tasks */}
        <div className="lg:col-span-1">
          {/* System Resources */}
          <div className="card p-5">
            <h2 className="text-lg font-bold text-white mb-4">System Resources</h2>
            <div className="space-y-4">
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-[#A1A1AA]">Processor</span>
                  <span className="text-white">Intel Core i7-12700K</span>
                </div>
                <div className="w-full bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                  <div className="h-full bg-[#A855F7] rounded-full" style={{ width: '45%' }} />
                </div>
              </div>
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-[#A1A1AA]">Memory</span>
                  <span className="text-white">13.5 GB</span>
                </div>
                <div className="w-full bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                  <div className="h-full bg-[#22C55E] rounded-full" style={{ width: '62%' }} />
                </div>
              </div>
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-[#A1A1AA]">Storage</span>
                  <span className="text-white">500 GB NVMe</span>
                </div>
                <div className="w-full bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                  <div className="h-full bg-[#3B82F6] rounded-full" style={{ width: '28%' }} />
                </div>
              </div>
            </div>
          </div>

          {/* Recent Tasks */}
          <div className="card p-5 mt-4">
            <h2 className="text-lg font-bold text-white mb-4">Recent Tasks</h2>
            <div className="space-y-3">
              {jobs.slice(0, 5).map((job) => (
                <div key={job.jobId} className="flex items-start gap-3 p-3 rounded-lg bg-[#2A1F3F]/30 border border-[#2A1F3F]/50">
                  <div className="flex-shrink-0 w-8 h-8 rounded-lg bg-[#A855F7]/10 flex items-center justify-center">
                    <Play className="w-4 h-4 text-[#A855F7]" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm text-white truncate">{job.jobType}</p>
                    <p className="text-xs text-[#6B6B6B]">{formatRelativeTime(job.createdAt)}</p>
                    <span className={cn('text-[10px] font-medium px-1.5 py-0.5 rounded-full', getStatusColor(job.status).includes('green') ? 'bg-[#22C55E]/20 text-[#22C55E]' : 'bg-[#6B6B6B]/20 text-[#6B6B6B]')}>
                      {job.status}
                    </span>
                  </div>
                </div>
              ))}
              {jobs.length === 0 && (
                <div className="text-center py-6">
                  <Play className="w-8 h-8 text-[#6B6B6B] mb-2" />
                  <p className="text-sm text-[#6B6B6B]">No recent tasks</p>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

// Pause icon (not in lucide-react by default name, use StopCircle as fallback)
const Pause = StopCircle
