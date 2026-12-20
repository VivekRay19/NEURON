import { useEffect, useState } from 'react'
import {
  Settings as SettingsIcon,
  Loader2,
  RefreshCw,
  Shield,
  AlertTriangle,
  CheckCircle,
  Moon,
  Sun,
  Monitor,
  Bell,
  Globe,
  Palette,
  Terminal,
  RotateCcw,
  Save,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

export function Settings() {
  const {  } = useAppStore()

  const [localSettings, setLocalSettings] = useState<Record<string, any>>({})
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [activeTab, setActiveTab] = useState<'general' | 'appearance' | 'cluster' | 'security' | 'notifications' | 'updates' | 'advanced'>('general')

  useEffect(() => {
    loadSettings()
  }, [])

  const loadSettings = async () => {
    setLoading(true)
    try {
      const mockSettings = {
        theme: 'system',
        startMinimized: false,
        autoStart: false,
        closeToTray: true,
        notifications: true,
        checkUpdates: true,
        updateChannel: 'stable',
        hostWorkerEnabled: true,
        hostWorkerSlots: 2,
        hostWorkerTaskTypes: 'monte_carlo_pi,mandelbrot,batch-text-analysis-task',
        hostWorkerCpuPercent: 50,
        requireMtls: true,
        insecureDevMode: false,
      }
      setLocalSettings(mockSettings)
      setSaved(false)
    } catch (error) {
      console.error('Failed to load settings:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleSave = async () => {
    setSaving(true)
    setSaved(false)
    try {
      await new Promise(resolve => setTimeout(resolve, 500))
      setSaved(true)
      setTimeout(() => setSaved(false), 3000)
    } catch (error) {
      console.error('Failed to save settings:', error)
    } finally {
      setSaving(false)
    }
  }

  const handleChange = (key: string, value: any) => {
    setLocalSettings((prev: Record<string, any>) => ({ ...prev, [key]: value }))
  }

  const tabs = [
    { id: 'general', label: 'General', icon: SettingsIcon },
    { id: 'appearance', label: 'Appearance', icon: Palette },
    { id: 'cluster', label: 'Cluster', icon: Globe },
    { id: 'security', label: 'Security', icon: Shield },
    { id: 'notifications', label: 'Notifications', icon: Bell },
    { id: 'updates', label: 'Updates', icon: RefreshCw },
    { id: 'advanced', label: 'Advanced', icon: Terminal },
  ]

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  return (
    <div className="max-w-4xl mx-auto space-y-6 animate-in">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Settings</h1>
          <p className="text-surface-500 mt-1">Configure NEURON desktop application</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={handleSave}
            disabled={saving}
            className={cn('btn-primary', saved && 'bg-green-600 hover:bg-green-700')}
          >
            {saving ? (
              <>
                <Loader2 className="w-4 h-4 animate-spin mr-2" />
                Saving...
              </>
            ) : saved ? (
              <>
                <CheckCircle className="w-4 h-4 mr-2" />
                Saved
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

      {saved && (
        <div className="fixed bottom-4 right-4 z-50 animate-in bg-green-100 dark:bg-green-900/30 border border-green-300 dark:border-green-700 text-green-800 dark:text-green-200 px-4 py-3 rounded-lg shadow-lg flex items-center gap-2">
          <CheckCircle className="w-5 h-5" />
          <span>Settings saved successfully</span>
        </div>
      )}

      <div className="border-b border-surface-200 dark:border-surface-700">
        <nav className="flex gap-1 px-1 overflow-x-auto" aria-label="Settings tabs">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id as any)}
              className={cn(
                'flex items-center gap-2 px-4 py-3 text-sm font-medium rounded-lg transition-colors border-b-2 -mb-px whitespace-nowrap',
                activeTab === tab.id
                  ? 'border-primary-600 text-primary-600 dark:text-primary-400'
                  : 'text-surface-500 hover:text-surface-700 hover:bg-surface-50 dark:hover:bg-surface-800'
              )}
            >
              <tab.icon className="w-5 h-5" />
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      <div className="animate-in">
        {activeTab === 'general' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Application</h3>
              <div className="space-y-4">
                <div>
                  <label className="label">Application Theme</label>
                  <select
                    value={localSettings.theme}
                    onChange={(e) => handleChange('theme', e.target.value)}
                    className="input"
                  >
                    <option value="system">System</option>
                    <option value="light">Light</option>
                    <option value="dark">Dark</option>
                  </select>
                </div>
                <div>
                  <label className="label">Default Data Directory</label>
                  <input type="text" className="input" value="~/.config/neuron" readOnly />
                  <p className="text-sm text-surface-500 mt-1">Data directory cannot be changed after first run</p>
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Start Minimized to Tray</label>
                    <p className="text-sm text-surface-500">Start the application minimized to system tray</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.startMinimized}
                    onChange={(e) => handleChange('startMinimized', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Close to Tray</label>
                    <p className="text-sm text-surface-500">Minimize to tray when closing the window instead of quitting</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.closeToTray}
                    onChange={(e) => handleChange('closeToTray', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
              </div>
            </div>

            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Host Worker</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Enable Host Worker</label>
                    <p className="text-sm text-surface-500">Run a worker on this machine to contribute compute resources</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.hostWorkerEnabled}
                    onChange={(e) => handleChange('hostWorkerEnabled', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="label">Execution Slots</label>
                    <input
                      type="number"
                      min="1"
                      max="64"
                      value={localSettings.hostWorkerSlots}
                      onChange={(e) => handleChange('hostWorkerSlots', parseInt(e.target.value) || 1)}
                      className="input"
                    />
                  </div>
                  <div>
                    <label className="label">Max CPU Usage (%)</label>
                    <input
                      type="number"
                      min="10"
                      max="100"
                      value={localSettings.hostWorkerCpuPercent}
                      onChange={(e) => handleChange('hostWorkerCpuPercent', parseInt(e.target.value) || 50)}
                      className="input"
                    />
                  </div>
                </div>
                <div>
                  <label className="label">Supported Task Types</label>
                  <input
                    type="text"
                    value={localSettings.hostWorkerTaskTypes}
                    onChange={(e) => handleChange('hostWorkerTaskTypes', e.target.value)}
                    className="input"
                    placeholder="Comma-separated task types"
                  />
                  <p className="text-sm text-surface-500 mt-1">Comma-separated list of task types this worker can execute</p>
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'appearance' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Theme</h3>
              <div className="grid grid-cols-3 gap-4">
                {[
                  { value: 'light', label: 'Light', icon: Sun },
                  { value: 'dark', label: 'Dark', icon: Moon },
                  { value: 'system', label: 'System', icon: Monitor },
                ].map((theme) => (
                  <button
                    key={theme.value}
                    onClick={() => handleChange('theme', theme.value)}
                    className={cn(
                      'p-6 rounded-xl border-2 transition-all',
                      localSettings.theme === theme.value
                        ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/30'
                        : 'border-surface-200 dark:border-surface-700 hover:border-primary-300'
                    )}
                  >
                    <theme.icon className="w-8 h-8 mx-auto mb-3 text-surface-600 dark:text-surface-400" />
                    <p className="font-medium text-surface-900 dark:text-white">{theme.label}</p>
                  </button>
                ))}
              </div>
            </div>
          </div>
        )}

        {activeTab === 'cluster' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Cluster Configuration</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="label">Cluster Name</label>
                  <input type="text" className="input" value="Local Cluster" readOnly />
                </div>
                <div>
                  <label className="label">Coordinator Address</label>
                  <input type="text" className="input" value="127.0.0.1:50051" readOnly />
                </div>
                <div>
                  <label className="label">gRPC Port</label>
                  <input type="number" className="input" value={50051} readOnly />
                </div>
                <div>
                  <label className="label">HTTP Port</label>
                  <input type="number" className="input" value={8080} readOnly />
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'security' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">TLS / mTLS</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Require Mutual TLS</label>
                    <p className="text-sm text-surface-500">Require client certificates for all worker connections</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.requireMtls}
                    onChange={(e) => handleChange('requireMtls', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Insecure Development Mode</label>
                    <p className="text-sm text-surface-500">Allow plaintext connections (NOT for production)</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.insecureDevMode}
                    onChange={(e) => handleChange('insecureDevMode', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="p-4 bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg">
                  <div className="flex items-start gap-3">
                    <AlertTriangle className="w-5 h-5 text-yellow-600 mt-0.5" />
                    <div>
                      <p className="font-medium text-yellow-800 dark:text-yellow-200">Warning: Insecure Dev Mode</p>
                      <p className="text-sm text-yellow-700 dark:text-yellow-300 mt-1">
                        Enabling insecure dev mode disables TLS encryption and mutual authentication.
                        This should only be used for local development and testing.
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'notifications' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Notifications</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Enable Notifications</label>
                    <p className="text-sm text-surface-500">Show native system notifications for job completion, worker events, etc.</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.notifications}
                    onChange={(e) => handleChange('notifications', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Job Completion</label>
                    <p className="text-sm text-surface-500">Notify when jobs complete</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={true}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Job Failures</label>
                    <p className="text-sm text-surface-500">Notify when jobs fail</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={true}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Worker Events</label>
                    <p className="text-sm text-surface-500">Notify when workers join or disconnect</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={true}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Security Alerts</label>
                    <p className="text-sm text-surface-500">Notify about security events and authentication failures</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={true}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'updates' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Application Updates</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Check for Updates</label>
                    <p className="text-sm text-surface-500">Automatically check for application updates</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={localSettings.checkUpdates}
                    onChange={(e) => handleChange('checkUpdates', e.target.checked)}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Update Channel</label>
                    <p className="text-sm text-surface-500">Choose which release channel to track</p>
                  </div>
                  <select
                    value={localSettings.updateChannel}
                    onChange={(e) => handleChange('updateChannel', e.target.value)}
                    className="input w-auto"
                  >
                    <option value="stable">Stable</option>
                    <option value="beta">Beta</option>
                    <option value="nightly">Nightly</option>
                  </select>
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Auto Install Updates</label>
                    <p className="text-sm text-surface-500">Automatically download and install updates</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={false}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
              </div>
            </div>

            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Current Version</h3>
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-lg font-semibold text-surface-900 dark:text-white">0.13.0</p>
                  <p className="text-sm text-surface-500">Current version</p>
                </div>
                <button className="btn-primary">
                  <RotateCcw className="w-4 h-4 mr-2" />
                  Check for Updates
                </button>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'advanced' && (
          <div className="space-y-6">
            <div className="card p-6">
              <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Advanced Settings</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Enable Debug Logging</label>
                    <p className="text-sm text-surface-500">Enable verbose debug logging</p>
                  </div>
                  <input
                    type="checkbox"
                    checked={false}
                    onChange={() => {}}
                    className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                  />
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Log Level</label>
                    <p className="text-sm text-surface-500">Minimum log level to record</p>
                  </div>
                  <select className="input w-auto">
                    <option value="debug">Debug</option>
                    <option value="info">Info</option>
                    <option value="warn">Warn</option>
                    <option value="error">Error</option>
                  </select>
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <label className="label">Max Log File Size</label>
                    <p className="text-sm text-surface-500">Maximum size of log files before rotation</p>
                  </div>
                  <input type="number" className="input w-24" value={100} /> MB
                </div>
              </div>
            </div>

            <div className="card p-6 border border-red-200 dark:border-red-800">
              <h3 className="text-lg font-semibold text-red-800 dark:text-red-200 mb-4">Danger Zone</h3>
              <div className="space-y-4">
                <div className="flex items-center justify-between p-4 bg-red-50 dark:bg-red-900/20 rounded-lg">
                  <div>
                    <p className="font-medium text-red-800 dark:text-red-200">Reset Application Data</p>
                    <p className="text-sm text-red-700 dark:text-red-300">Delete all configuration, databases, and certificates. This action cannot be undone.</p>
                  </div>
                  <button className="btn-danger">Reset All Data</button>
                </div>
                <div className="flex items-center justify-between p-4 bg-red-50 dark:bg-red-900/20 rounded-lg">
                  <div>
                    <p className="font-medium text-red-800 dark:text-red-200">Uninstall NEURON</p>
                    <p className="text-sm text-red-700 dark:text-red-300">Remove the application and all data from this computer.</p>
                  </div>
                  <button className="btn-danger">Uninstall</button>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default Settings
