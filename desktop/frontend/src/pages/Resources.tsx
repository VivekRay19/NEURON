import { Monitor, HardDrive, Smartphone, Activity, TrendingUp, LayoutGrid } from 'lucide-react'
import { cn } from '../lib/utils'

export function Resources() {
  const resources = [
    { name: 'CPU', icon: Monitor, value: '45%', unit: 'utilization', color: 'text-[#A855F7]', details: '2.1 cores / 4.0 cores' },
    { name: 'Memory', icon: HardDrive, value: '62%', unit: 'utilization', color: 'text-[#22C55E]', details: '8.4 GB / 13.5 GB' },
    { name: 'Disk', icon: HardDrive, value: '28%', unit: 'utilization', color: 'text-[#3B82F6]', details: '140 GB / 500 GB' },
    { name: 'Network', icon: Activity, value: '12.4 Mbps', unit: 'throughput', color: 'text-[#A855F7]', details: 'Upload: 3.2 Mbps' },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">Resources</h1>
        <p className="text-[#A1A1AA]">Monitor local device resource utilization</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {resources.map((r) => (
          <div key={r.name} className="card p-6">
            <div className="flex items-center justify-between mb-4">
              <div className="w-10 h-10 rounded-xl bg-[#1A1A2E] flex items-center justify-center">
                <r.icon className="w-5 h-5" className={cn(r.color)} />
              </div>
              <span className="text-xs font-semibold text-white uppercase tracking-wider">{r.unit}</span>
            </div>
            <div className="flex items-baseline gap-1 mb-3">
              <span className="text-3xl font-bold text-white">{r.value}</span>
            </div>
            <div className="w-full bg-[#2A1F3F] h-3 rounded-full overflow-hidden mb-3">
              <div className="h-full bg-gradient-to-r from-[#A855F7] to-[#7C3AED] rounded-full" style={{ width: r.value }} />
            </div>
            <p className="text-sm text-[#A1A1AA]">{r.details}</p>
          </div>
        ))}
      </div>

      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Resource History</h2>
        <div className="h-64 bg-[#2A1F3F] rounded-xl border border-[#2A1F3F]/50 flex items-center justify-center">
          <span className="text-[#6B6B6B] text-sm">Resource usage chart would be displayed here</span>
        </div>
      </div>
    </div>
  )
}
