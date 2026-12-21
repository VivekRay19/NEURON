import { Activity, Search as SearchIcon, Filter, Download, ChevronRight } from 'lucide-react'
import { formatRelativeTime } from '../lib/utils'
import { cn } from '../lib/utils'

export function Logs() {
  const logs = [
    { level: 'INFO', message: 'Coordinator started successfully', source: 'coordinator', time: 'Just now' },
    { level: 'INFO', message: 'Worker DESKTOP-ALPHA registered', source: 'coordinator', time: '2m ago' },
    { level: 'INFO', message: 'Job j-001 submitted: Monte Carlo Pi', source: 'coordinator', time: '5m ago' },
    { level: 'WARN', message: 'Worker LAPTOP-GAMMA heartbeat missed', source: 'coordinator', time: '10m ago' },
    { level: 'ERROR', message: 'Job j-004 task failed: timeout', source: 'worker-001', time: '15m ago' },
  ]

  const levelColors: Record<string, string> = {
    INFO: 'text-[#3B82F6]',
    WARN: 'text-[#EAB308]',
    ERROR: 'text-[#EF4444]',
    DEBUG: 'text-[#A1A1AA]',
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Logs</h1>
          <p className="text-[#A1A1AA]">View system and application logs</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-ghost flex items-center gap-2">
            <Download className="w-4 h-4" />
            Export
          </button>
          <button className="btn-ghost flex items-center gap-2">
            <RefreshCw className="w-4 h-4" />
            Refresh
          </button>
        </div>
      </div>

      <div className="flex gap-2">
        <div className="relative">
          <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#6B6B6B]" />
          <input
            type="search"
            placeholder="Search logs..."
            className="w-80 pl-9 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent"
          />
        </div>
        <button className="px-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-[#A1A1AA] hover:bg-[#3A2E4F] hover:text-white transition-colors">
          <Filter className="w-4 h-4 mr-2" />
          Level
        </button>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full text-sm">
            <thead>
              <tr>
                <th>Time</th>
                <th>Level</th>
                <th>Source</th>
                <th>Message</th>
              </tr>
            </thead>
            <tbody>
              {logs.map((log) => (
                <tr key={`${log.time}-${log.message}`} className="border-b border-[#2A1F3F]/50">
                  <td className="text-[#6B6B6B] font-mono">{log.time}</td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', levelColors[log.level] || 'text-[#A1A1AA]')}>
                      {log.level}
                    </span>
                  </td>
                  <td><span className="text-sm text-[#A1A1AA] font-mono">{log.source}</span></td>
                  <td className="text-sm text-white">{log.message}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
