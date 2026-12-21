import { Play, CheckCircle, AlertTriangle, Clock, Search as SearchIcon } from 'lucide-react'
import { cn } from '../lib/utils'

export function Tasks() {
  const tasks = [
    { id: 't-001', workload: 'Monte Carlo Pi', type: 'compute', status: 'running', worker: 'DESKTOP-ALPHA', progress: 73, elapsed: '4m 32s' },
    { id: 't-002', workload: 'Mandelbrot Render', type: 'render', status: 'queued', worker: '-', progress: 0, elapsed: '-' },
    { id: 't-003', workload: 'Text Analysis', type: 'analysis', status: 'completed', worker: 'DESKTOP-BETA', progress: 100, elapsed: '12m 34s' },
    { id: 't-004', workload: 'FFmpeg Transcode', type: 'transcode', status: 'failed', worker: 'DESKTOP-ALPHA', progress: 45, elapsed: '15m 22s' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Tasks</h1>
          <p className="text-[#A1A1AA]">Monitor live task execution across the cluster</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-ghost flex items-center gap-2">
            <Play className="w-4 h-4" />
            Retry Failed
          </button>
        </div>
      </div>

      <div className="relative">
        <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#6B6B6B]" />
        <input
          type="search"
          placeholder="Search tasks..."
          className="w-80 pl-9 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent"
        />
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Task</th>
                <th>Workload</th>
                <th>Type</th>
                <th>Status</th>
                <th>Worker</th>
                <th>Progress</th>
                <th>Elapsed</th>
              </tr>
            </thead>
            <tbody>
              {tasks.map((t) => (
                <tr key={t.id}>
                  <td className="font-medium text-white">{t.id}</td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.workload}</span></td>
                  <td><span className="text-xs text-[#A1A1AA] font-mono">{t.type}</span></td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', t.status === 'running' ? 'bg-[#A855F7]/20 text-[#A855F7] border border-[#A855F7]/20' : t.status === 'queued' ? 'bg-[#EAB308]/20 text-[#EAB308] border border-[#EAB308]/20' : t.status === 'completed' ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#EF4444]/20 text-[#EF4444] border border-[#EF4444]/20')}>
                      {t.status}
                    </span>
                  </td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.worker}</span></td>
                  <td>
                    <div className="w-24 bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full" style={{ width: `${t.progress}%` }} />
                    </div>
                    <span className="text-xs text-[#A1A1AA] block mt-1">{t.progress}%</span>
                  </td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.elapsed}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
