import { Wifi, Server, Shield, Play, Pause, RefreshCw } from 'lucide-react'
import { cn } from '../lib/utils'

export function Preferences() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">Preferences</h1>
        <p className="text-[#A1A1AA]">Configure worker availability and task preferences</p>
      </div>

      {/* Availability */}
      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Availability</h2>
        <div className="space-y-4">
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Accept Work</p>
              <p className="text-xs text-[#6B6B6B]">Allow this worker to receive and execute tasks</p>
            </div>
            <button className="w-10 h-5 rounded-full bg-[#22C55E] relative transition-colors" role="switch" aria-checked="true">
              <span className="block w-3 h-3 rounded-full bg-white absolute left-1 top-[2px]"></span>
            </button>
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Background Processing</p>
              <p className="text-xs text-[#6B6B6B]">Run tasks when device is idle or in background</p>
            </div>
            <button className="w-10 h-5 rounded-full bg-[#22C55E] relative transition-colors" role="switch" aria-checked="true">
              <span className="block w-3 h-3 rounded-full bg-white absolute left-1 top-[2px]"></span>
            </button>
          </div>
        </div>
      </div>

      {/* Resource Limits */}
      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Resource Limits</h2>
        <div className="space-y-4">
          <div>
            <div className="flex justify-between text-sm mb-1">
              <span className="text-[#A1A1AA]">Max CPU Usage</span>
              <span className="text-white">50%</span>
            </div>
            <div className="w-full bg-[#2A1F3F] h-3 rounded-full overflow-hidden">
              <div className="h-full bg-[#A855F7] rounded-full" style={{ width: '50%' }} />
            </div>
          </div>
          <div>
            <div className="flex justify-between text-sm mb-1">
              <span className="text-[#A1A1AA]">Max Concurrent Tasks</span>
              <span className="text-white">2</span>
            </div>
            <div className="w-full bg-[#2A1F3F] h-3 rounded-full overflow-hidden">
              <div className="h-full bg-[#A855F7] rounded-full" style={{ width: '40%' }} />
            </div>
          </div>
          <div>
            <div className="flex justify-between text-sm mb-1">
              <span className="text-[#A1A1AA]">Memory Limit</span>
              <span className="text-white">8 GB</span>
            </div>
            <div className="w-full bg-[#2A1F3F] h-3 rounded-full overflow-hidden">
              <div className="h-full bg-[#A855F7] rounded-full" style={{ width: '60%' }} />
            </div>
          </div>
        </div>
      </div>

      {/* Supported Task Types */}
      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Supported Task Types</h2>
        <div className="space-y-2">
          {[
            'monte_carlo_pi',
            'mandelbrot',
            'batch-text-analysis-task',
            'ffmpeg_transcode',
          ].map((type) => (
            <div key={type} className="flex items-center justify-between px-4 py-3 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
              <span className="text-sm text-white">{type.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase())}</span>
              <button className="w-5 h-5 rounded-full bg-[#1A1A2E] flex items-center justify-center">
                <RefreshCw className="w-3 h-3 text-[#A1A1AA]" />
              </button>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
