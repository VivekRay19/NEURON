import { useState } from 'react'
import {
  User,
  Settings as SettingsIcon,
  Monitor,
  HardDrive,
  Smartphone,
  HelpCircle,
  BookOpen,
  GraduationCap,
  RefreshCw,
  ArrowRight,
  LayoutGrid,
  Server,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { formatBytes } from '../lib/utils'
import { cn } from '../lib/utils'

export function ProfileDevice() {
  const { settings, updateSettings, clusterStatus } = useAppStore()
  const [editMode, setEditMode] = useState(false)
  const [profileName, setProfileName] = useState('NEURON User')

  const systemInfo = {
    os: 'Windows 11 Pro',
    processor: 'Intel Core i7-12700K (12 cores, 20 threads)',
    memory: '13.5 GB DDR4',
    storage: '500 GB NVMe SSD',
    localIP: '192.168.1.45',
    architecture: 'x86_64',
  }

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Profile & Device</h1>
          <p className="text-[#A1A1AA]">Manage your profile and view device information</p>
        </div>
        <button
          onClick={() => setEditMode(!editMode)}
          className="btn-ghost flex items-center gap-2"
        >
          {editMode ? <RefreshCw className="w-4 h-4" /> : <User className="w-4 h-4" />}
          {editMode ? 'Cancel' : 'Edit Profile'}
        </button>
      </div>

      {/* Profile Section */}
      <div className="card p-6">
        <div className="flex items-center gap-4 mb-6">
          <div className="w-16 h-16 bg-gradient-to-br from-[#A855F7] to-[#7C3AED] rounded-2xl flex items-center justify-center shadow-lg shadow-[#A855F7]/40">
            <User className="w-8 h-8 text-white" />
          </div>
          <div>
            <h2 className="text-xl font-bold text-white">
              {editMode ? (
                <input
                  type="text"
                  value={profileName}
                  onChange={(e) => setProfileName(e.target.value)}
                  className="bg-transparent border-none text-white font-bold focus:ring-0 w-full"
                  autoFocus
                />
              ) : (
                profileName
              )}
            </h2>
            <p className="text-[#A1A1AA] text-sm">Cluster {clusterStatus?.coordinatorState !== 'Offline' ? 'Host' : 'Member'}</p>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">Application Role</p>
            <div className="flex items-center gap-2">
              <div className={cn('w-2 h-2 rounded-full', clusterStatus?.coordinatorState !== 'Offline' ? 'bg-[#A855F7]' : 'bg-[#22C55E]')}></div>
              <span className="text-sm text-white">{clusterStatus?.coordinatorState !== 'Offline' ? 'Host (Coordinator)' : 'Worker (Member)'}</span>
            </div>
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">Theme</p>
            <div className="flex items-center gap-2">
              <span className="text-sm text-[#A1A1AA]">{settings?.theme || 'system'}</span>
            </div>
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
            <p className="text-xs text-[#6B6B6B] uppercase tracking-wider mb-3">Auto-start</p>
            <span className="text-sm text-white">{settings?.autoStart ? 'Enabled' : 'Disabled'}</span>
          </div>
        </div>
      </div>

      {/* Device Information */}
      <div className="card p-6">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-lg font-bold text-white">This Device</h2>
          <span className={cn('px-2 py-1 rounded text-xs font-medium', 'bg-[#22C55E]/20 text-[#22C55E] border border-[#22C55E]/20')}>
            Online
          </span>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          {[
            { label: 'Operating System', value: systemInfo.os, icon: Smartphone },
            { label: 'Processor', value: systemInfo.processor, icon: Monitor },
            { label: 'Memory', value: systemInfo.memory, icon: HardDrive },
            { label: 'Storage', value: systemInfo.storage, icon: HardDrive },
            { label: 'Local IP', value: systemInfo.localIP, icon: Server },
            { label: 'Architecture', value: systemInfo.architecture, icon: LayoutGrid },
          ].map((item, idx) => (
            <div key={idx} className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50">
              <div className="flex items-center gap-3 mb-3">
                <div className="w-8 h-8 rounded-lg bg-[#1A1A2E] flex items-center justify-center">
                  <item.icon className="w-4 h-4 text-[#A855F7]" />
                </div>
                <p className="text-xs text-[#6B6B6B] uppercase tracking-wider">{item.label}</p>
              </div>
              <p className="text-sm text-white font-mono break-words">{item.value}</p>
            </div>
          ))}
        </div>
      </div>

      {/* Settings */}
      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Application Settings</h2>
        <div className="space-y-4">
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Start Minimized</p>
              <p className="text-xs text-[#6B6B6B]">Start NEURON minimized to system tray</p>
            </div>
            <input
              type="checkbox"
              checked={settings?.startMinimized || false}
              onChange={() => updateSettings({ startMinimized: !(settings?.startMinimized || false) })}
              className="rounded border-[#2A1F3F] text-[#A855F7] focus:ring-[#A855F7]"
            />
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Auto-start on Login</p>
              <p className="text-xs text-[#6B6B6B]">Launch NEURON when you log into Windows</p>
            </div>
            <input
              type="checkbox"
              checked={settings?.autoStart || false}
              onChange={() => updateSettings({ autoStart: !(settings?.autoStart || false) })}
              className="rounded border-[#2A1F3F] text-[#A855F7] focus:ring-[#A855F7]"
            />
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Close to Tray</p>
              <p className="text-xs text-[#6B6B6B]">Keep NEURON running when window is closed</p>
            </div>
            <input
              type="checkbox"
              checked={settings?.closeToTray || false}
              onChange={() => updateSettings({ closeToTray: !(settings?.closeToTray || false) })}
              className="rounded border-[#2A1F3F] text-[#A855F7] focus:ring-[#A855F7]"
            />
          </div>
          <div className="p-4 rounded-xl bg-[#2A1F3F] border border-[#2A1F3F]/50 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-white">Check for Updates</p>
              <p className="text-xs text-[#6B6B6B]">Automatically check for NEURON updates</p>
            </div>
            <input
              type="checkbox"
              checked={settings?.checkUpdates || false}
              onChange={() => updateSettings({ checkUpdates: !(settings?.checkUpdates || false) })}
              className="rounded border-[#2A1F3F] text-[#A855F7] focus:ring-[#A855F7]"
            />
          </div>
        </div>
      </div>

      {/* Quick Links */}
      <div className="card p-6">
        <h2 className="text-lg font-bold text-white mb-6">Quick Links</h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <button className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[#2A1F3F] hover:bg-[#3A2E4F] border border-[#3A2E4F] text-left transition-colors">
            <BookOpen className="w-4 h-4 text-[#A855F7]" />
            <span className="text-sm text-white">Interactive Tutorial</span>
          </button>
          <button className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[#2A1F3F] hover:bg-[#3A2E4F] border border-[#3A2E4F] text-left transition-colors">
            <HelpCircle className="w-4 h-4 text-[#A855F7]" />
            <span className="text-sm text-white">Help & Support</span>
          </button>
          <button className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[#2A1F3F] hover:bg-[#3A2E4F] border border-[#3A2E4F] text-left transition-colors">
            <GraduationCap className="w-4 h-4 text-[#A855F7]" />
            <span className="text-sm text-white">About NEURON</span>
          </button>
          <button className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[#2A1F3F] hover:bg-[#3A2E4F] border border-[#3A2E4F] text-left transition-colors">
            <ArrowRight className="w-4 h-4 text-[#A855F7]" />
            <span className="text-sm text-white">Update Centre</span>
          </button>
        </div>
      </div>
    </div>
  )
}
