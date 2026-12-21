import { FileText, Clock, Search as SearchIcon, Trash2, RefreshCw } from 'lucide-react'
import { formatRelativeTime } from '../lib/utils'
import { cn } from '../lib/utils'

export function ExecutionHistory() {
  const history = [
    { id: 'eh-001', workload: 'Monte Carlo Pi', status: 'completed', workers: 4, tasks: 100, duration: '12m 34s', completedAt: '2h ago' },
    { id: 'eh-002', workload: 'Mandelbrot Render', status: 'completed', workers: 2, tasks: 50, duration: '8m 12s', completedAt: '5h ago' },
    { id: 'eh-003', workload: 'Text Analysis Batch', status: 'completed', workers: 3, tasks: 75, duration: '6m 45s', completedAt: '1d ago' },
    { id: 'eh-004', workload: 'FFmpeg Transcode', status: 'failed', workers: 1, tasks: 10, duration: '15m 22s', completedAt: '2d ago' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Execution History</h1>
          <p className="text-[#A1A1AA]">View past workload executions and results</p>
        </div>
        <button className="btn-ghost flex items-center gap-2">
          <Trash2 className="w-4 h-4" />
          Clear History
        </button>
      </div>

      <div className="relative">
        <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#6B6B6B]" />
        <input
          type="search"
          placeholder="Search execution history..."
          className="w-80 pl-9 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent"
        />
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Workload</th>
                <th>Status</th>
                <th>Workers</th>
                <th>Tasks</th>
                <th>Duration</th>
                <th>Completed</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {history.map((h) => (
                <tr key={h.id}>
                  <td className="font-medium text-white">{h.workload}</td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', h.status === 'completed' ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#EF4444]/20 text-[#EF4444] border border-[#EF4444]/20')}>
                      {h.status}
                    </span>
                  </td>
                  <td><span className="text-sm text-white">{h.workers}</span></td>
                  <td><span className="text-sm text-white">{h.tasks}</span></td>
                  <td><span className="text-sm text-[#A1A1AA]">{h.duration}</span></td>
                  <td><span className="text-xs text-[#6B6B6B]">{h.completedAt}</span></td>
                  <td>
                    <button className="p-1.5 bg-[#2A1F3F] hover:bg-[#3A2E4F] text-[#A1A1AA] hover:text-white rounded-lg transition-colors" title="View details">
                      <FileText className="w-3 h-3" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
