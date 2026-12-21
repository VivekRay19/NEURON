import { useState } from 'react'
import { Plus, Search as SearchIcon, Filter, MoreHorizontal, Play, Download, Trash2 } from 'lucide-react'
import { cn } from '../lib/utils'

export function Workloads() {
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('all')

  const workloads = [
    { id: 'wl-001', name: 'Monte Carlo Pi Simulation', type: 'monte_carlo_pi', status: 'completed', progress: 100, workers: 4, duration: '12m 34s' },
    { id: 'wl-002', name: 'Mandelbrot Render', type: 'mandelbrot', status: 'running', progress: 73, workers: 2, duration: '8m 12s' },
    { id: 'wl-003', name: 'Text Analysis Batch', type: 'batch-text-analysis-task', status: 'queued', progress: 0, workers: 0, duration: '-' },
    { id: 'wl-004', name: 'FFmpeg Video Transcode', type: 'ffmpeg_transcode', status: 'failed', progress: 45, workers: 1, duration: '15m 22s' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Workloads</h1>
          <p className="text-[#A1A1AA]">Manage and monitor submitted workloads</p>
        </div>
        <button className="btn-primary flex items-center gap-2">
          <Plus className="w-4 h-4" />
          Submit Workload
        </button>
      </div>

      <div className="flex gap-2">
        <div className="relative">
          <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#6B6B6B]" />
          <input
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search workloads..."
            className="w-64 pl-9 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent"
          />
        </div>
        <button className="px-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-[#A1A1AA] hover:bg-[#3A2E4F] hover:text-white transition-colors">
          <Filter className="w-4 h-4 mr-2" />
          Filter
        </button>
        <button className="px-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-[#A1A1AA] hover:bg-[#3A2E4F] hover:text-white transition-colors">
          <MoreHorizontal className="w-4 h-4" />
        </button>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Workload</th>
                <th>Type</th>
                <th>Status</th>
                <th>Progress</th>
                <th>Workers</th>
                <th>Duration</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {workloads.map((w) => (
                <tr key={w.id}>
                  <td className="font-medium text-white">{w.name}</td>
                  <td><span className="text-xs text-[#A1A1AA] font-mono">{w.type}</span></td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', w.status === 'completed' ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : w.status === 'running' ? 'bg-[#A855F7]/20 text-[#A855F7] border border-[#A855F7]/20' : w.status === 'queued' ? 'bg-[#EAB308]/20 text-[#EAB308] border border-[#EAB308]/20' : 'bg-[#EF4444]/20 text-[#EF4444] border border-[#EF4444]/20')}>
                      {w.status}
                    </span>
                  </td>
                  <td>
                    <div className="w-32 bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full" style={{ width: `${w.progress}%` }} />
                    </div>
                    <span className="text-xs text-[#A1A1AA] block mt-1">{w.progress}%</span>
                  </td>
                  <td><span className="text-sm text-white">{w.workers}</span></td>
                  <td><span className="text-sm text-[#A1A1AA]">{w.duration}</span></td>
                  <td>
                    <div className="flex gap-1">
                      <button className="p-1.5 bg-[#2A1F3F] hover:bg-[#3A2E4F] text-[#A1A1AA] hover:text-white rounded-lg transition-colors" title="View details">
                        <Play className="w-3 h-3" />
                      </button>
                      {w.status === 'running' && (
                        <button className="p-1.5 bg-[#2A1F3F] hover:bg-[#EF4444]/20 hover:text-[#EF4444] text-[#A1A1AA] rounded-lg transition-colors" title="Cancel">
                          <Download className="w-3 h-3" />
                        </button>
                      )}
                    </div>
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
