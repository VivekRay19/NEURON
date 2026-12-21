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
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { formatBytes, formatDuration, formatRelativeTime, getStatusColor } from '../lib/utils'
import { cn } from '../lib/utils'

export function HostDashboard() {
  const { clusterStatus, workers, jobs, GetClusterStatus, GetWorkers, GetJobs, addNotification } = useAppStore()
  const [refreshInterval, setRefreshInterval] = useState<NodeJS.Timeout | null>(null)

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

  const onlineWorkers = clusterStatus?.onlineWorkers || 0
  const activeJobs = clusterStatus?.activeJobs || 0
  const completedJobs = clusterStatus?.completedJobs || 0
  const coordinatorState = clusterStatus?.coordinatorState || 'Offline'
  const isConnected = coordinatorState !== 'Offline' && coordinatorState !== ''

  const kpiCards = [
    {
      title: 'Workers Online',
      value: onlineWorkers,
      icon: Users,
      color: 'text-green-400',
      subtitle: `${workers.length} registered`,
    },
    {
      title: 'Active Tasks',
      value: activeJobs,
      icon: Play,
      color: 'text-[#A855F7]',
      subtitle: `of ${clusterStatus?.totalSlots || 0} slots`,
    },
    {
      title: 'Completed Tasks',
      value: completedJobs,
      icon: CheckCircle,
      color: 'text-[#22C55E]',
      subtitle: 'Successfully finished',
    },
    {
      title: 'Coordinator Status',
      value: 0,
      icon: Server,
      color: isConnected ? 'text-[#22C55E]' : 'text-[#EF4444]',
      subtitle: coordinatorState,
    },
  ]

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Host Dashboard</h1>
          <p className="text-[#A1A1AA]">Monitor and manage your NEURON cluster</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-primary flex items-center gap-2">
            <Play className="w-4 h-4" />
            New Workload
          </button>
          <button className="btn-ghost flex items-center gap-2">
            <RefreshCw className="w-4 h-4" />
          </button>
        </div>
      </div>

      {/* Status Alert */}
      {!isConnected && (
        <div className="p-4 rounded-xl bg-[#EF4444]/10 border border-[#EF4444]/20 flex items-start gap-3">
          <AlertTriangle className="w-5 h-5 text-[#EF4444] mt-0.5" />
          <div>
            <h4 className="font-medium text-[#EF4444]">Coordinator Offline</h4>
            <p className="text-sm text-[#A1A1AA] mt-1">
              The cluster coordinator is not running. Start hosting to begin accepting workloads.
            </p>
          </div>
        </div>
      )}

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
              <span className="text-sm text-[#A1A1AA]">{card.title === 'Coordinator Status' ? '' : ''}</span>
            </div>
            <h3 className="text-sm font-medium text-[#A1A1AA] mt-2">{card.title}</h3>
          </div>
        ))}
      </div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Cluster Topology (Left - 2/3 width on lg) */}
        <div className="lg:col-span-2">
          <div className="card p-6">
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-lg font-bold text-white">Cluster Topology</h2>
              <span className={cn('px-2 py-1 rounded text-xs font-medium', isConnected ? 'bg-[#22C55E]/10 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#EF4444]/10 text-[#EF4444] border border-[#EF4444]/20')}>
                {isConnected ? 'Online' : 'Offline'}
              </span>
            </div>
            <div className="flex flex-col md:flex-row gap-6 items-start">
              {/* Host Node */}
              <div className="flex flex-col items-center gap-4 p-6 rounded-2xl border-2 border-[#A855F7]/30 bg-[#A855F7]/5 relative group">
                <div className="absolute -top-3 left-1/2 -translate-x-1/2 w-6 h-6 bg-[#A855F7] rounded-full flex items-center justify-center text-xs font-bold text-white shadow-lg shadow-[#A855F7]/40">
                  HOST
                </div>
                <Server className="w-12 h-12 text-[#A855F7]" />
                <div className="text-center">
                  <p className="font-semibold text-white">This Host</p>
                  <p className="text-xs text-[#A1A1AA]">Coordinator Active</p>
                </div>
                <div className="w-2 h-2 rounded-full bg-[#22C55E] animate-pulse" />
              </div>

              {/* Connector Line */}
              <div className="hidden md:flex flex-1 items-center justify-center h-4">
                <div className="w-full h-[2px] bg-[#2A1F3F] relative">
                  <div className="absolute left-0 top-1/2 -translate-y-1/2 w-3 h-3 bg-[#A855F7] rounded-full animate-pulse" />
                </div>
              </div>

              {/* Worker Nodes */}
              <div className="flex gap-4 overflow-x-auto pb-4 md:overflow-visible">
                {workers.slice(0, 4).map((worker) => (
                  <div key={worker.workerId} className="flex flex-col items-center gap-3 p-4 rounded-2xl border border-[#2A1F3F] bg-[#1A1A2E]/50 min-w-[140px]">
                    <div className="flex items-center justify-center w-8 h-8 rounded-full bg-[#151021] border border-[#2A1F3F]">
                      <Users className="w-4 h-4 text-[#A1A1AA]" />
                    </div>
                    <div className="text-center">
                      <p className="text-xs font-medium text-white truncate" title={worker.hostname}>
                        {worker.hostname}
                      </p>
                      <span className={cn('text-[10px] font-medium px-1.5 py-0.5 rounded-full', worker.status === 'ONLINE' ? 'bg-[#22C55E]/20 text-[#22C55E]' : 'bg-[#6B6B6B]/20 text-[#6B6B6B]')}>
                        {worker.status}
                      </span>
                    </div>
                    <div className="w-full bg-[#2A1F3F] h-1.5 rounded-full mt-2 overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full transition-all duration-500" style={{ width: `${Math.min(worker.cpuUtilization || 0, 100)}%` }} />
                    </div>
                    <p className="text-[10px] text-[#6B6B6B]">{worker.cpuUtilization || 0}% CPU</p>
                  </div>
                ))}
                {workers.length === 0 && (
                  <div className="flex flex-col items-center gap-2 p-4 text-center">
                    <Users className="w-8 h-8 text-[#6B6B6B]" />
                    <p className="text-sm text-[#6B6B6B]">No workers connected</p>
                    <p className="text-xs text-[#6B6B6B]">Workers will appear here when they join</p>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>

        {/* Right Sidebar - Activity & Recent Jobs */}
        <div className="lg:col-span-1">
          {/* Recent Activity */}
          <div className="card p-5">
            <h2 className="text-lg font-bold text-white mb-4">Recent Activity</h2>
            <div className="space-y-3">
              {jobs.slice(0, 5).map((job) => (
                <div key={job.jobId} className="flex items-start gap-3 p-3 rounded-lg bg-[#2A1F3F]/30 border border-[#2A1F3F]/50">
                  <div className="flex-shrink-0 w-8 h-8 rounded-lg bg-[#A855F7]/10 flex items-center justify-center">
                    <Activity className="w-4 h-4 text-[#A855F7]" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm text-white truncate">{job.jobType} job</p>
                    <p className="text-xs text-[#6B6B6B]">{formatRelativeTime(job.createdAt)}</p>
                    <span className={cn('text-[10px] font-medium px-1.5 py-0.5 rounded-full', getStatusColor(job.status).includes('green') ? 'bg-[#22C55E]/20 text-[#22C55E]' : 'bg-[#6B6B6B]/20 text-[#6B6B6B]')}>
                      {job.status}
                    </span>
                  </div>
                </div>
              ))}
              {jobs.length === 0 && (
                <div className="text-center py-6">
                  <Activity className="w-8 h-8 text-[#6B6B6B] mb-2" />
                  <p className="text-sm text-[#6B6B6B]">No recent activity</p>
                </div>
              )}
            </div>
          </div>

          {/* Quick Actions */}
          <div className="card p-5 mt-4">
            <h2 className="text-lg font-bold text-white mb-4">Quick Actions</h2>
            <div className="space-y-2">
              <button className="w-full flex items-center justify-between px-4 py-3 rounded-xl bg-[#2A1F3F] border border-[#3A2E4F] hover:bg-[#3A2E4F] text-left transition-colors">
                <span className="flex items-center gap-2">
                  <Play className="w-4 h-4 text-[#A855F7]" />
                  <span className="text-white">Submit New Workload</span>
                </span>
                <ArrowRight className="w-4 h-4 text-[#6B6B6B]" />
              </button>
              <button className="w-full flex items-center justify-between px-4 py-3 rounded-xl bg-[#2A1F3F] border border-[#3A2E4F] hover:bg-[#3A2E4F] text-left transition-colors">
                <span className="flex items-center gap-2">
                  <Wifi className="w-4 h-4 text-[#22C55E]" />
                  <span className="text-white">Discover Workers</span>
                </span>
                <ArrowRight className="w-4 h-4 text-[#6B6B6B]" />
              </button>
              <button className="w-full flex items-center justify-between px-4 py-3 rounded-xl bg-[#2A1F3F] border border-[#3A2E4F] hover:bg-[#3A2E4F] text-left transition-colors">
                <span className="flex items-center gap-2">
                  <TrendingUp className="w-4 h-4 text-[#A1A1AA]" />
                  <span className="text-white">View Analytics</span>
                </span>
                <ArrowRight className="w-4 h-4 text-[#6B6B6B]" />
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Connected Workers Table */}
      <div className="card p-6">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-lg font-bold text-white">Connected Workers</h2>
          <button className="text-sm text-[#A855F7] hover:text-[#C084FC]">View All Workers</button>
        </div>
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Worker</th>
                <th>Status</th>
                <th>CPU</th>
                <th>Memory</th>
                <th>Active Tasks</th>
                <th>Last Heartbeat</th>
              </tr>
            </thead>
            <tbody>
              {workers.map((worker) => (
                <tr key={worker.workerId}>
                  <td className="font-medium text-white">{worker.hostname}</td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', worker.status === 'ONLINE' ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#6B6B6B]/20 text-[#6B6B6B] border border-[#6B6B6B]/20')}>
                      {worker.status}
                    </span>
                  </td>
                  <td>
                    <div className="w-24 bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full" style={{ width: `${Math.min(worker.cpuUtilization || 0, 100)}%` }} />
                    </div>
                    <span className="text-xs text-[#A1A1AA] block mt-1">{worker.cpuUtilization || 0}%</span>
                  </td>
                  <td>
                    <span className="text-sm text-[#A1A1AA]">
                      {formatBytes(worker.availableMemoryBytes || 0)} / {formatBytes(worker.totalMemoryBytes || 0)}
                    </span>
                  </td>
                  <td>
                    <span className="text-sm text-white">{worker.activeTasks || 0}</span>
                  </td>
                  <td>
                    <span className="text-xs text-[#6B6B6B]">{formatRelativeTime(worker.lastHeartbeat)}</span>
                  </td>
                </tr>
              ))}
              {workers.length === 0 && (
                <tr>
                  <td colSpan="6" className="text-center py-8 text-[#6B6B6B]">
                    No workers connected yet. Start hosting and have workers join your cluster.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
