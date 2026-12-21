import { Search as SearchIcon, Plus, User, Monitor, Wifi, AlertTriangle } from 'lucide-react'
import { cn } from '../lib/utils'

export function Workers() {
  const workers = [
    { id: 'w-001', hostname: 'DESKTOP-ALPHA', os: 'Windows 11', status: 'ONLINE', cpu: 45, memory: 62, slots: 4, activeTasks: 2, lastSeen: 'Just now' },
    { id: 'w-002', hostname: 'DESKTOP-BETA', os: 'Windows 10', status: 'ONLINE', cpu: 23, memory: 38, slots: 2, activeTasks: 1, lastSeen: '2m ago' },
    { id: 'w-003', hostname: 'LAPTOP-GAMMA', os: 'macOS', status: 'OFFLINE', cpu: 0, memory: 0, slots: 2, activeTasks: 0, lastSeen: '4h ago' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Workers</h1>
          <p className="text-[#A1A1AA]">Manage cluster workers and their resources</p>
        </div>
        <button className="btn-ghost flex items-center gap-2">
          <Plus className="w-4 h-4" />
          Add Worker
        </button>
      </div>

      <div className="relative">
        <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[#6B6B6B]" />
        <input
          type="search"
          placeholder="Search workers..."
          className="w-80 pl-9 pr-4 py-2 bg-[#2A1F3F] border border-[#3A2E4F] rounded-lg text-sm text-white placeholder-[#6B6B6B] focus:outline-none focus:ring-2 focus-ring:#A855F7 focus:border-transparent"
        />
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="table w-full">
            <thead>
              <tr>
                <th>Worker</th>
                <th>OS</th>
                <th>Status</th>
                <th>CPU</th>
                <th>Memory</th>
                <th>Slots</th>
                <th>Active Tasks</th>
                <th>Last Seen</th>
              </tr>
            </thead>
            <tbody>
              {workers.map((w) => (
                <tr key={w.id}>
                  <td className="font-medium text-white">{w.hostname}</td>
                  <td><span className="text-sm text-[#A1A1AA]">{w.os}</span></td>
                  <td>
                    <span className={cn('px-2 py-1 rounded text-xs font-medium', w.status === 'ONLINE' ? 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20' : 'bg-[#6B6B6B]/20 text-[#6B6B6B] border border-[#6B6B6B]/20')}>
                      {w.status}
                    </span>
                  </td>
                  <td>
                    <div className="w-24 bg-[#2A1F3F] h-2 rounded-full overflow-hidden">
                      <div className="h-full bg-[#A855F7] rounded-full" style={{ width: `${w.cpu}%` }} />
                    </div>
                    <span className="text-xs text-[#A1A1AA] block mt-1">{w.cpu}%</span>
                  </td>
                  <td><span className="text-sm text-[#A1A1AA]">{w.memory}%</span></td>
                  <td><span className="text-sm text-white">{w.slots}</span></td>
                  <td><span className="text-sm text-white">{w.activeTasks}</span></td>
                  <td><span className="text-xs text-[#6B6B6B]">{w.lastSeen}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
