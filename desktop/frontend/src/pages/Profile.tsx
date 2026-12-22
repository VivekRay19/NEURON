import { useEffect, useState } from 'react'
import { NavLink } from 'react-router-dom'
import {
  User,
  Monitor,
  Settings,
  Shield,
  HelpCircle,
  ArrowRight,
  Sparkles,
  Zap,
  Loader2,
  ExternalLink,
  Cpu,
  MemoryStick,
  HardDrive,
  Wifi,
  CheckCircle2,
  Copy,
  Mail,
  Key,
  Save,
  Activity,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

export function Profile() {
  const {
    GetSettings,
    GetPlatform,
    GetVersion,
    GetDataDir,
    SaveSettings,
  } = useAppStore()

  const [settings, setSettings] = useState<any>(null)
  const [platform, setPlatform] = useState('')
  const [version, setVersion] = useState('')
  const [dataDir, setDataDir] = useState('')
  const [loading, setLoading] = useState(true)
  const [activeTab, setActiveTab] = useState<'profile' | 'device' | 'utility'>('profile')
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [copied, setCopied] = useState<string | null>(null)

  useEffect(() => {
    loadData()
  }, [])

  const loadData = async () => {
    setLoading(true)
    try {
      const [s, p, v, d] = await Promise.all([
        GetSettings(),
        GetPlatform(),
        GetVersion(),
        GetDataDir(),
      ])
      setSettings(s)
      setPlatform(p)
      setVersion(v)
      setDataDir(d)
    } catch (error) {
      console.error('Failed to load profile data:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleSave = async () => {
    if (!settings) return
    setSaving(true)
    setSaved(false)
    try {
      await SaveSettings(settings)
      setSaved(true)
      setTimeout(() => setSaved(false), 3000)
    } catch (error) {
      console.error('Failed to save settings:', error)
    } finally {
      setSaving(false)
    }
  }

  const copyToClipboard = async (text: string, label: string) => {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(label)
      setTimeout(() => setCopied(null), 2000)
    } catch (err) {
      console.error('Failed to copy:', err)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 bg-gradient-to-br from-primary to-primary-dark rounded-xl flex items-center justify-center">
            <Loader2 className="w-6 h-6 text-white animate-spin" />
          </div>
          <p className="text-text-secondary">Loading profile...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Profile & Device</h1>
          <p className="text-text-secondary mt-1">Manage your profile, device info, and utilities</p>
        </div>
        <div className="flex items-center gap-2">
          {saved && (
            <span className="text-sm text-green-500 flex items-center gap-1">
              <CheckCircle2 className="w-4 h-4" />
              Saved
            </span>
          )}
          <button
            onClick={handleSave}
            disabled={saving}
            className="btn-primary"
          >
            {saving ? (
              <>
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
                Saving...
              </>
            ) : (
              <>
                <Save className="w-4 h-4 mr-2" />
                Save Changes
              </>
            )}
          </button>
        </div>
      </div>

      {/* Tab Navigation */}
      <div className="card p-2">
        <div className="flex gap-1">
          <button
            onClick={() => setActiveTab('profile')}
            className={cn(
              'flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-xl text-sm font-medium transition-all duration-150',
              activeTab === 'profile'
                ? 'bg-primary text-white shadow-lg'
                : 'text-text-secondary hover:bg-hover-bg hover:text-text-primary'
            )}
          >
            <User className="w-4 h-4" />
            Profile
          </button>
          <button
            onClick={() => setActiveTab('device')}
            className={cn(
              'flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-xl text-sm font-medium transition-all duration-150',
              activeTab === 'device'
                ? 'bg-primary text-white shadow-lg'
                : 'text-text-secondary hover:bg-hover-bg hover:text-text-primary'
            )}
          >
            <Monitor className="w-4 h-4" />
            Device
          </button>
          <button
            onClick={() => setActiveTab('utility')}
            className={cn(
              'flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-xl text-sm font-medium transition-all duration-150',
              activeTab === 'utility'
                ? 'bg-primary text-white shadow-lg'
                : 'text-text-secondary hover:bg-hover-bg hover:text-text-primary'
            )}
          >
            <Settings className="w-4 h-4" />
            Utilities
          </button>
        </div>
      </div>

      {/* Profile Tab */}
      {activeTab === 'profile' && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Profile Card */}
          <div className="lg:col-span-1 space-y-6">
            <div className="card p-6 text-center">
              <div className="w-24 h-24 mx-auto mb-4 bg-primary/20 rounded-2xl flex items-center justify-center">
                <User className="w-10 h-10 text-primary" />
              </div>
              <h2 className="text-xl font-semibold text-text-primary">
                {settings?.display_name || 'NEURON User'}
              </h2>
              <p className="text-text-secondary mt-1">
                {settings?.role === 'host' ? 'Cluster Host' : 'Cluster Worker'}
              </p>
              <div className="flex items-center justify-center gap-2 mt-4">
                <span className={cn(
                  'px-3 py-1 rounded-full text-xs font-medium',
                  settings?.role === 'host'
                    ? 'bg-primary/20 text-primary'
                    : 'bg-green-500/20 text-green-500'
                )}>
                  {settings?.role === 'host' ? 'Host Coordinator' : 'Worker Node'}
                </span>
              </div>

              {/* Account Info */}
              <div className="mt-6 p-4 bg-surface rounded-xl border border-border text-left">
                <h4 className="font-medium text-text-primary mb-3">Account</h4>
                <div className="space-y-3">
                  <div className="flex items-center gap-3 p-3 bg-input rounded-lg">
                    <Mail className="w-5 h-5 text-text-secondary" />
                    <div>
                      <p className="text-xs text-text-secondary">Email</p>
                      <p className="font-mono text-sm text-text-primary">{settings?.email || 'Not configured'}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3 p-3 bg-input rounded-lg">
                    <Key className="w-5 h-5 text-text-secondary" />
                    <div>
                      <p className="text-xs text-text-secondary">API Key</p>
                      <div className="flex items-center gap-2">
                        <p className="font-mono text-sm text-text-primary">
                          {settings?.api_key ? '••••••••••••••••' : 'Not generated'}
                        </p>
                        {settings?.api_key && (
                          <button
                            onClick={() => copyToClipboard(settings.api_key, 'api_key')}
                            className="btn-ghost p-1.5"
                          >
                            {copied === 'api_key' ? <CheckCircle2 className="w-4 h-4 text-green-500" /> : <Copy className="w-4 h-4" />}
                          </button>
                        )}
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <button className="btn-secondary w-full mt-4">
                <Settings className="w-4 h-4 mr-2" />
                Edit Profile
              </button>
            </div>

            {/* Interactive Tutorial */}
            <div className="card p-6 bg-gradient-to-br from-primary/10 to-primary-dark/10 border-primary/30">
              <div className="flex items-start gap-4">
                <div className="w-12 h-12 bg-primary/20 rounded-xl flex items-center justify-center flex-shrink-0">
                  <Sparkles className="w-6 h-6 text-primary" />
                </div>
                <div className="flex-1">
                  <h3 className="font-semibold text-text-primary mb-1">New to NEURON?</h3>
                  <p className="text-text-secondary text-sm mb-4">
                    Take an interactive tour to learn the basics of distributed computing with NEURON.
                  </p>
                  <button className="btn-primary w-full">
                    <Zap className="w-4 h-4 mr-2" />
                    Start Tutorial
                  </button>
                </div>
              </div>
            </div>
          </div>

          {/* Right Column - Device Info & Utility Navigation */}
          <div className="lg:col-span-2 space-y-6">
            {/* This Device Card */}
            <div className="card p-6">
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-4">
                  <div className="w-14 h-14 bg-primary/20 rounded-xl flex items-center justify-center">
                    <Monitor className="w-7 h-7 text-primary" />
                  </div>
                  <div>
                    <h2 className="text-xl font-semibold text-text-primary">This Device</h2>
                    <p className="text-text-secondary">{platform || 'Loading...'}</p>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <div className="w-2 h-2 rounded-full bg-green-500" />
                  <span className="text-sm font-medium text-green-500">Connected</span>
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="p-4 bg-surface rounded-xl border border-border">
                  <p className="text-sm text-text-secondary mb-1">Device Name</p>
                  <p className="font-mono text-text-primary">{platform || 'Unknown'}</p>
                </div>
                <div className="p-4 bg-surface rounded-xl border border-border">
                  <p className="text-sm text-text-secondary mb-1">Connection State</p>
                  <p className="font-mono text-text-primary">Connected</p>
                </div>
              </div>
            </div>

            {/* Device Information */}
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-text-primary mb-4">Device Information</h3>
              <div className="space-y-3">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">Operating System</p>
                    <p className="font-mono text-text-primary">{platform || 'Loading...'}</p>
                  </div>
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">NEURON Version</p>
                    <p className="font-mono text-text-primary">{version || 'Loading...'}</p>
                  </div>
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">Processor</p>
                    <p className="font-mono text-text-primary">{navigator.hardwareConcurrency || 'Unknown'} cores</p>
                  </div>
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">Memory</p>
                    <p className="font-mono text-text-primary">
                      {((navigator as any).deviceMemory || 0).toFixed(1)} GB
                    </p>
                  </div>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">Data Directory</p>
                    <div className="flex items-center gap-2">
                      <p className="font-mono text-text-primary truncate flex-1">{dataDir || 'Loading...'}</p>
                      <button
                        onClick={() => copyToClipboard(dataDir, 'data_dir')}
                        className="btn-ghost p-1.5"
                      >
                        {copied === 'data_dir' ? <CheckCircle2 className="w-4 h-4 text-green-500" /> : <Copy className="w-4 h-4" />}
                      </button>
                    </div>
                  </div>
                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <p className="text-sm text-text-secondary mb-1">Platform</p>
                    <p className="font-mono text-text-primary">{navigator.platform}</p>
                  </div>
                </div>
                <div className="p-4 bg-surface rounded-xl border border-border">
                  <p className="text-sm text-text-secondary mb-1">User Agent</p>
                  <p className="font-mono text-xs text-text-primary truncate">{navigator.userAgent}</p>
                </div>
              </div>
            </div>

            {/* Utility Navigation */}
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-text-primary mb-4">Utilities</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                <NavLink to="/updates" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-primary/20 rounded-xl flex items-center justify-center group-hover:bg-primary/30 transition-colors">
                    <ArrowRight className="w-5 h-5 text-primary" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Update Centre</p>
                    <p className="text-sm text-text-secondary">Check for updates and manage releases</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <NavLink to="/help" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-blue-500/20 rounded-xl flex items-center justify-center group-hover:bg-blue-500/30 transition-colors">
                    <HelpCircle className="w-5 h-5 text-blue-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Help & Support</p>
                    <p className="text-sm text-text-secondary">Documentation and community support</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <NavLink to="/about" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-purple-500/20 rounded-xl flex items-center justify-center group-hover:bg-purple-500/30 transition-colors">
                    <Shield className="w-5 h-5 text-purple-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">About NEURON</p>
                    <p className="text-sm text-text-secondary">Version info and licensing</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <button className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-primary/20 rounded-xl flex items-center justify-center group-hover:bg-primary/30 transition-colors">
                    <Zap className="w-5 h-5 text-primary" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Interactive Tutorial</p>
                    <p className="text-sm text-text-secondary">Learn NEURON with guided walkthrough</p>
                  </div>
                  <ArrowRight className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Device Tab */}
      {activeTab === 'device' && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Device Overview */}
          <div className="lg:col-span-1 space-y-6">
            <div className="card p-6">
              <div className="flex items-center gap-4 mb-6">
                <div className="w-16 h-16 bg-green-500/20 rounded-xl flex items-center justify-center">
                  <Monitor className="w-8 h-8 text-green-500" />
                </div>
                <div>
                  <h2 className="text-xl font-semibold text-text-primary">This Device</h2>
                  <p className="text-text-secondary">{platform}</p>
                </div>
              </div>

              <div className="space-y-3">
                <div className="flex items-center justify-between p-3 bg-surface rounded-lg border border-border">
                  <span className="text-text-secondary">Status</span>
                  <span className="badge bg-green-500/20 text-green-500">Online</span>
                </div>
                <div className="flex items-center justify-between p-3 bg-surface rounded-lg border border-border">
                  <span className="text-text-secondary">Role</span>
                  <span className={cn(
                    'badge',
                    settings?.role === 'host' ? 'bg-primary/20 text-primary' : 'bg-green-500/20 text-green-500'
                  )}>
                    {settings?.role === 'host' ? 'Host Coordinator' : 'Worker Node'}
                  </span>
                </div>
                <div className="flex items-center justify-between p-3 bg-surface rounded-lg border border-border">
                  <span className="text-text-secondary">Worker ID</span>
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-text-primary">{settings?.worker_id || 'Not registered'}</span>
                    <button
                      onClick={() => copyToClipboard(settings?.worker_id || '', 'worker_id')}
                      className="btn-ghost p-1.5"
                    >
                      {copied === 'worker_id' ? <CheckCircle2 className="w-4 h-4 text-green-500" /> : <Copy className="w-4 h-4" />}
                    </button>
                  </div>
                </div>
              </div>
            </div>

            {/* Host Worker Config */}
            {settings?.hostWorkerEnabled && (
              <div className="card p-6">
                <h3 className="font-semibold text-text-primary mb-4">Host Worker Configuration</h3>
                <div className="space-y-3">
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Execution Slots</p>
                    <p className="font-mono text-text-primary">{settings?.hostWorkerSlots || 2}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Max CPU Usage</p>
                    <p className="font-mono text-text-primary">{settings?.hostWorkerCpuPercent || 50}%</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Task Types</p>
                    <p className="font-mono text-xs text-text-primary truncate">{settings?.hostWorkerTaskTypes || 'monte_carlo_pi,mandelbrot,batch-text-analysis-task'}</p>
                  </div>
                </div>
              </div>
            )}

            {/* Quick Actions */}
            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">Quick Actions</h3>
              <div className="space-y-2">
                <button className="w-full btn-secondary justify-start">
                  <Monitor className="w-4 h-4 mr-2" />
                  Open Resource Monitor
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Activity className="w-4 h-4 mr-2" />
                  View Logs
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Settings className="w-4 h-4 mr-2" />
                  Worker Preferences
                </button>
              </div>
            </div>
          </div>

          {/* System Resources */}
          <div className="lg:col-span-2 space-y-6">
            {/* Resource Cards */}
            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
              <div className="card p-4 text-center">
                <Cpu className="w-10 h-10 text-primary mx-auto mb-2" />
                <p className="text-sm text-text-secondary">CPU Cores</p>
                <p className="text-3xl font-bold text-text-primary">{navigator.hardwareConcurrency || '?'}</p>
              </div>
              <div className="card p-4 text-center">
                <MemoryStick className="w-10 h-10 text-green-500 mx-auto mb-2" />
                <p className="text-sm text-text-secondary">Memory</p>
                <p className="text-3xl font-bold text-text-primary">
                  {((navigator as any).deviceMemory || 0).toFixed(1)} GB
                </p>
              </div>
              <div className="card p-4 text-center">
                <HardDrive className="w-10 h-10 text-yellow-500 mx-auto mb-2" />
                <p className="text-sm text-text-secondary">Storage</p>
                <p className="text-3xl font-bold text-text-primary">
                  {navigator.storage ? 'Available' : 'N/A'}
                </p>
              </div>
              <div className="card p-4 text-center">
                <Wifi className="w-10 h-10 text-blue-500 mx-auto mb-2" />
                <p className="text-sm text-text-secondary">Network</p>
                <p className="text-3xl font-bold text-text-primary">Online</p>
              </div>
            </div>

            {/* Browser/Platform Info */}
            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">Platform Details</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-3">
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">User Agent</p>
                    <p className="font-mono text-xs text-text-primary truncate">{navigator.userAgent}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Platform</p>
                    <p className="font-mono text-text-primary">{navigator.platform}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Language</p>
                    <p className="font-mono text-text-primary">{navigator.language}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Cookies Enabled</p>
                    <p className="font-mono text-text-primary">{navigator.cookieEnabled ? 'Yes' : 'No'}</p>
                  </div>
                </div>
                <div className="space-y-3">
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Online</p>
                    <p className="font-mono text-text-primary">{navigator.onLine ? 'Yes' : 'No'}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Do Not Track</p>
                    <p className="font-mono text-text-primary">{navigator.doNotTrack === '1' ? 'Enabled' : 'Disabled'}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Hardware Concurrency</p>
                    <p className="font-mono text-text-primary">{navigator.hardwareConcurrency}</p>
                  </div>
                  <div className="p-3 bg-surface rounded-lg border border-border">
                    <p className="text-sm text-text-secondary">Device Memory</p>
                    <p className="font-mono text-text-primary">
                      {((navigator as any).deviceMemory || 0).toFixed(1)} GB
                    </p>
                  </div>
                </div>
              </div>
            </div>

            {/* NEURON Runtime Info */}
            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">NEURON Runtime</h3>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="p-4 bg-surface rounded-lg border border-border">
                  <p className="text-sm text-text-secondary">Version</p>
                  <p className="font-mono text-text-primary">{version}</p>
                </div>
                <div className="p-4 bg-surface rounded-lg border border-border">
                  <p className="text-sm text-text-secondary">Data Directory</p>
                  <div className="flex items-center gap-2 mt-1">
                    <p className="font-mono text-sm text-text-primary truncate flex-1">{dataDir}</p>
                    <button
                      onClick={() => copyToClipboard(dataDir, 'data_dir')}
                      className="btn-ghost p-1.5"
                    >
                      {copied === 'data_dir' ? <CheckCircle2 className="w-4 h-4 text-green-500" /> : <Copy className="w-4 h-4" />}
                    </button>
                  </div>
                </div>
                <div className="p-4 bg-surface rounded-lg border border-border">
                  <p className="text-sm text-text-secondary">Config Path</p>
                  <p className="font-mono text-sm text-text-primary truncate">{dataDir}/config.yaml</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Utility Tab */}
      {activeTab === 'utility' && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <div className="space-y-6">
            <div className="card p-6 bg-gradient-to-br from-primary/10 to-primary-dark/10 border-primary/30">
              <div className="flex items-start gap-4">
                <div className="w-12 h-12 bg-primary/20 rounded-xl flex items-center justify-center flex-shrink-0">
                  <Sparkles className="w-6 h-6 text-primary" />
                </div>
                <div className="flex-1">
                  <h3 className="font-semibold text-text-primary mb-1">Interactive Tutorial</h3>
                  <p className="text-text-secondary text-sm mb-4">
                    Learn NEURON with a guided walkthrough. Covers cluster setup, workload submission, and monitoring.
                  </p>
                  <button className="btn-primary">
                    <Zap className="w-4 h-4 mr-2" />
                    Start Tutorial
                  </button>
                </div>
              </div>
            </div>

            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">System Utilities</h3>
              <div className="space-y-3">
                <NavLink to="/updates" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-primary/20 rounded-xl flex items-center justify-center group-hover:bg-primary/30 transition-colors">
                    <ArrowRight className="w-5 h-5 text-primary" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Update Centre</p>
                    <p className="text-sm text-text-secondary">Check for updates and manage releases</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <NavLink to="/help" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-blue-500/20 rounded-xl flex items-center justify-center group-hover:bg-blue-500/30 transition-colors">
                    <HelpCircle className="w-5 h-5 text-blue-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Help & Support</p>
                    <p className="text-sm text-text-secondary">Documentation and community support</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <NavLink to="/about" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-purple-500/20 rounded-xl flex items-center justify-center group-hover:bg-purple-500/30 transition-colors">
                    <Shield className="w-5 h-5 text-purple-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">About NEURON</p>
                    <p className="text-sm text-text-secondary">Version info and licensing</p>
                  </div>
                  <ExternalLink className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <button className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-primary/20 rounded-xl flex items-center justify-center group-hover:bg-primary/30 transition-colors">
                    <Zap className="w-5 h-5 text-primary" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Interactive Tutorial</p>
                    <p className="text-sm text-text-secondary">Learn NEURON with guided walkthrough</p>
                  </div>
                  <ArrowRight className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </button>
                <NavLink to="/security" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-green-500/20 rounded-xl flex items-center justify-center group-hover:bg-green-500/30 transition-colors">
                    <Shield className="w-5 h-5 text-green-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Security Centre</p>
                    <p className="text-sm text-text-secondary">Manage certificates and TLS settings</p>
                  </div>
                  <ArrowRight className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
                <NavLink to="/runtimes" className="card-hover p-4 flex items-center gap-3 group">
                  <div className="w-10 h-10 bg-orange-500/20 rounded-xl flex items-center justify-center group-hover:bg-orange-500/30 transition-colors">
                    <Cpu className="w-5 h-5 text-orange-500" />
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-text-primary">Runtime Manager</p>
                    <p className="text-sm text-text-secondary">Configure Python, Docker, and WASM runtimes</p>
                  </div>
                  <ArrowRight className="w-4 h-4 text-text-secondary group-hover:text-primary transition-colors" />
                </NavLink>
              </div>
            </div>
          </div>

          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">Diagnostics</h3>
              <div className="space-y-3">
                <button className="w-full btn-secondary justify-start">
                  <Activity className="w-4 h-4 mr-2" />
                  Export Logs
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Wifi className="w-4 h-4 mr-2" />
                  Network Diagnostics
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Cpu className="w-4 h-4 mr-2" />
                  Performance Profile
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Shield className="w-4 h-4 mr-2" />
                  Security Audit
                </button>
              </div>
            </div>

            <div className="card p-6">
              <h3 className="font-semibold text-text-primary mb-4">Developer Tools</h3>
              <div className="space-y-3">
                <button className="w-full btn-secondary justify-start">
                  <Activity className="w-4 h-4 mr-2" />
                  Open DevTools
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Activity className="w-4 h-4 mr-2" />
                  View Application State
                </button>
                <button className="w-full btn-secondary justify-start">
                  <Cpu className="w-4 h-4 mr-2" />
                  Memory Heap Snapshot
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default Profile