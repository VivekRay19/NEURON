import { Bell, CheckCircle, AlertCircle, AlertTriangle, Info, Trash2, ChevronRight } from 'lucide-react'
import { formatRelativeTime } from '../lib/utils'
import { cn } from '../lib/utils'

const notifications = [
  { id: 'n-001', type: 'success', title: 'Workload Completed', message: 'Monte Carlo Pi simulation finished successfully on 4 workers', time: '15m ago', read: false },
  { id: 'n-002', type: 'warning', title: 'Worker Disconnected', message: 'LAPTOP-GAMMA has gone offline', time: '1h ago', read: false },
  { id: 'n-003', type: 'info', title: 'New Worker Joined', message: 'DESKTOP-BETA joined the cluster', time: '3h ago', read: true },
  { id: 'n-004', type: 'error', title: 'Task Failed', message: 'FFmpeg video transcode failed due to timeout', time: '5h ago', read: true },
  { id: 'n-005', type: 'success', title: 'Cluster Updated', message: 'Cluster configuration saved successfully', time: '1d ago', read: true },
]

const typeIcons: Record<string, any> = {
  success: CheckCircle,
  warning: AlertTriangle,
  error: AlertCircle,
  info: Info,
}

export function NotificationsPage() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Notifications</h1>
          <p className="text-[#A1A1AA]">Cluster events and system alerts</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-ghost flex items-center gap-2">
            <ChevronRight className="w-4 h-4" />
            Mark All as Read
          </button>
          <button className="btn-ghost flex items-center gap-2 text-[#EF4444] hover:text-[#EF4444]/80">
            <Trash2 className="w-4 h-4" />
            Clear All
          </button>
        </div>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Event</th>
                <th>Type</th>
                <th>Message</th>
                <th>Time</th>
              </tr>
            </thead>
            <tbody>
              {notifications.map((n) => {
                const Icon = typeIcons[n.type] || Info
                return (
                  <tr key={n.id} className={cn('border-b border-[#2A1F3F]/50', !n.read && 'bg-[#A855F7]/10')}>
                    <td>
                      <div className="flex items-center gap-3">
                        <div className={cn('w-8 h-8 rounded-lg flex items-center justify-center', n.type === 'success' ? 'bg-[#22C55E]/20' : n.type === 'warning' ? 'bg-[#EAB308]/20' : n.type === 'error' ? 'bg-[#EF4444]/20' : 'bg-[#3B82F6]/20')}>
                          <Icon className="w-4 h-4" className={cn(n.type === 'success' ? 'text-[#22C55E]' : n.type === 'warning' ? 'text-[#EAB308]' : n.type === 'error' ? 'text-[#EF4444]' : 'text-[#3B82F6]')} />
                        </div>
                        <span className="font-medium text-white">{n.title}</span>
                      </div>
                    </td>
                    <td>
                      <span className={cn('px-2 py-1 rounded text-xs font-medium', n.type === 'success' ? 'bg-[#22C55E]/20 text-[#22C55E]' : n.type === 'warning' ? 'bg-[#EAB308]/20 text-[#EAB308]' : n.type === 'error' ? 'bg-[#EF4444]/20 text-[#EF4444]' : 'bg-[#3B82F6]/20 text-[#3B82F6]')}>
                        {n.type}
                      </span>
                    </td>
                    <td className="text-sm text-[#A1A1AA]">{n.message}</td>
                    <td className="text-xs text-[#6B6B6B] font-mono">{n.time}</td>
                  </tr>
                )
              })}
              {notifications.length === 0 && (
                <tr>
                  <td colSpan="4" className="text-center py-8 text-[#6B6B6B]">
                    <Bell className="w-8 h-8 mb-2" />
                    <p>No notifications</p>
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
