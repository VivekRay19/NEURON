import { Play, CheckCircle, Clock, Search as SearchIcon } from 'lucide-react'
import { formatRelativeTime } from '../lib/utils'
import { cn } from '../lib/utils'

export function MyTasks() {
  const tasks = [
    { id: 'mt-001', workload: 'Monte Carlo Pi', status: 'running', progress: 73, worker: 'This Device', elapsed: '4m 32s', estimated: '2m 14s' },
    { id: 'mt-002', workload: 'Text Analysis', status: 'completed', progress: 100, worker: 'This Device', elapsed: '12m 34s', estimated: '-' },
    { id: 'mt-003', workload: 'Mandelbrot Render', status: 'queued', progress: 0, worker: '-', elapsed: '-', estimated: '5m 0s' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">My Tasks</h1>
          <p className="text-[#A1A1AA]">Tasks assigned to this worker</p>
        </div>
        <button className="btn-ghost flex items-center gap-2">
          <Play className="w-4 h-4" />
          Accept Work
        </button>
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
                <th>Status</th>
                <th>Progress</th>
                <th>Worker</th>
                <th>Elapsed</th>
                <th>ETA</th>
              </tr>
            </thead>
            <tbody>
              {tasks.map((t) => (
                <tr key={t.id}>
                  <td className="font-medium text-white">{t.id}</td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.workload}</span></td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', t.status === 'running' ? 'bg-[#A855F7]/20 text-[#A855F7] border border-[#A855F7]/20' : t.status === 'queued' ? 'bg-[#EAB308]/20 text-[#EAB308] border border-[#EAB308]/20' : 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20')}>
                      {t.status}
                    </span>
                  </td>
                  <td>
                    <div className="w-32 bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full" style={{ width: `${t.progress}%` }} />
                    </div>
                    <span className="text-xs text-[#A1A1AA] block mt-1">{t.progress}%</span>
                  </td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.worker}</span></td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.elapsed}</span></td>
                  <td><span className="text-sm text-[#A1A1AA]">{t.estimated}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
