import { useEffect, useState } from 'react'
import {
  Server,
  Globe,
  Shield,
  Loader2,
  Copy,
  CheckCircle2,
  Users,
  Play,
  Square,
  Plus,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

export function HostSetup() {
  const {
    GetClusterStatus,
    StartHostWorker,
    StopHostWorker,
    CreateCluster,
    addNotification,
  } = useAppStore()

  const [status, setStatus] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [starting, setStarting] = useState(false)
  const [stopping, setStopping] = useState(false)
  const [copied, setCopied] = useState(false)
  const [showPairingCode, setShowPairingCode] = useState(false)
  const [clusterName, setClusterName] = useState('')
  const [showCreateDialog, setShowCreateDialog] = useState(false)

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 10000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      const clusterStatus = await GetClusterStatus()
      setStatus(clusterStatus || null)
    } catch (error) {
      console.error('Failed to load cluster data:', error)
      setStatus(null)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const handleCreateCluster = async () => {
    if (!clusterName.trim()) {
      addNotification({
        type: 'error',
        title: 'Invalid Name',
        message: 'Please enter a cluster name',
      })
      return
    }
    setStarting(true)
    try {
      await CreateCluster(clusterName)
      addNotification({
        type: 'success',
        title: 'Cluster Created',
        message: `Cluster "${clusterName}" has been created`,
      })
      setShowCreateDialog(false)
      setClusterName('')
      loadData()
    } catch (error: any) {
      setStarting(false)
      addNotification({
        type: 'error',
        title: 'Create Cluster Failed',
        message: error?.message || 'Unknown error',
      })
    }
  }

  const handleStartHosting = async () => {
    setStarting(true)
    try {
      await StartHostWorker()
      addNotification({
        type: 'success',
        title: 'Host Started',
        message: 'Cluster is now accepting worker connections',
      })
      loadData()
    } catch (error: any) {
      addNotification({
        type: 'error',
        title: 'Start Failed',
        message: error?.message || 'Could not start host',
      })
    } finally {
      setStarting(false)
    }
  }

  const handleStopHosting = async () => {
    setStopping(true)
    try {
      await StopHostWorker()
      addNotification({
        type: 'info',
        title: 'Host Stopped',
        message: 'Cluster is no longer accepting connections',
      })
      loadData()
    } catch (error: any) {
      addNotification({
        type: 'error',
        title: 'Stop Failed',
        message: error?.message || 'Could not stop host',
      })
    } finally {
      setStopping(false)
    }
  }

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch (err) {
      console.error('Failed to copy:', err)
    }
  }

  const hostAddress = status?.coordinator_address || '192.168.1.10:50051'
  const isHostActive = status?.coordinatorState === 'Running'
  const workerCount = status?.onlineWorkers || 0
  const pairingCode = status?.pairing_code || ''

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 bg-gradient-to-br from-primary to-primary-dark rounded-xl flex items-center justify-center">
            <Loader2 className="w-6 h-6 text-white animate-spin" />
          </div>
          <p className="text-text-secondary">Loading host setup...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-primary">Host Setup</h1>
          <p className="text-text-secondary mt-1">Configure and manage your cluster coordinator</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
          {!status?.coordinator_name && (
            <button onClick={() => setShowCreateDialog(true)} className="btn-primary">
              <Plus className="w-4 h-4" />
              Create Cluster
            </button>
          )}
        </div>
      </div>

      {/* Main Two-Panel Layout */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left Panel - Host Address & Connection Info */}
        <div className="lg:col-span-1">
          <div className="card p-6 h-full">
            <div className="flex items-center gap-3 mb-6">
              <div className="w-12 h-12 bg-primary/20 rounded-xl flex items-center justify-center">
                <Server className="w-6 h-6 text-primary" />
              </div>
              <div>
                <h2 className="text-xl font-semibold text-text-primary">Host Address</h2>
                <p className="text-text-secondary text-sm">Share this with workers to connect</p>
              </div>
            </div>

            {/* Address Card */}
            <div className="bg-surface rounded-xl border border-border p-6 mb-6">
              <div className="flex items-center gap-3 mb-4">
                <span className="text-sm font-medium text-text-secondary">Coordinator Address</span>
                <div className="flex-1" />
                <button
                  onClick={() => copyToClipboard(hostAddress)}
                  className="btn-ghost p-2"
                  aria-label="Copy address"
                >
                  {copied ? <CheckCircle2 className="w-5 h-5 text-green-500" /> : <Copy className="w-5 h-5" />}
                </button>
              </div>
              <div className="font-mono text-lg text-text-primary bg-input rounded-lg p-4 break-all select-all">
                {hostAddress}
              </div>
            </div>

            {/* Pairing Code */}
            <div className="bg-surface rounded-xl border border-border p-6 mb-6">
              <div className="flex items-center justify-between mb-4">
                <span className="text-sm font-medium text-text-secondary">Pairing Code</span>
                <button
                  onClick={() => setShowPairingCode(!showPairingCode)}
                  className="btn-ghost text-sm px-3 py-1.5"
                >
                  {showPairingCode ? 'Hide' : 'Show'}
                </button>
              </div>
              {showPairingCode && pairingCode ? (
                <div className="flex items-center gap-3">
                  <div className="flex-1 font-mono text-lg text-text-primary bg-input rounded-lg p-4 break-word select-all">
                    {pairingCode}
                  </div>
                  <button
                    onClick={() => copyToClipboard(pairingCode)}
                    className="btn-ghost p-2"
                    aria-label="Copy pairing code"
                  >
                    {copied ? <CheckCircle2 className="w-5 h-5 text-green-500" /> : <Copy className="w-5 h-5" />}
                  </button>
                </div>
              ) : (
                <div className="font-mono text-lg text-text-muted bg-input rounded-lg p-4">
                  <span className="opacity-50">••••-••••-••••-••••</span>
                </div>
              )}
            </div>

            {/* Connection Instructions */}
            <div className="bg-surface rounded-xl border border-border p-6 mb-6">
              <h3 className="font-medium text-text-primary mb-4">Connection Instructions</h3>
              <ol className="space-y-3 text-sm text-text-secondary">
                <li className="flex items-start gap-3">
                  <span className="w-6 h-6 rounded-full bg-primary/20 text-primary flex items-center justify-center text-xs font-medium flex-shrink-0">1</span>
                  <span>On the worker machine, open NEURON and select "Worker" role</span>
                </li>
                <li className="flex items-start gap-3">
                  <span className="w-6 h-6 rounded-full bg-primary/20 text-primary flex items-center justify-center text-xs font-medium flex-shrink-0">2</span>
                  <span>Enter the Coordinator Address: <code className="bg-input px-1.5 py-0.5 rounded text-text-primary">{hostAddress}</code></span>
                </li>
                <li className="flex items-start gap-3">
                  <span className="w-6 h-6 rounded-full bg-primary/20 text-primary flex items-center justify-center text-xs font-medium flex-shrink-0">3</span>
                  <span>Enter the Pairing Code shown above</span>
                </li>
                <li className="flex items-start gap-3">
                  <span className="w-6 h-6 rounded-full bg-primary/20 text-primary flex items-center justify-center text-xs font-medium flex-shrink-0">4</span>
                  <span>Click Connect - the worker will appear here once connected</span>
                </li>
              </ol>
            </div>

            {/* Network Discovery */}
            <div className="bg-surface rounded-xl border border-border p-6 mb-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="font-medium text-text-primary">Network Discovery</h3>
                <span className="text-xs text-text-muted">mDNS enabled</span>
              </div>
              <p className="text-sm text-text-secondary mb-4">
                Workers on the same network can discover this cluster automatically.
              </p>
              <div className="flex items-center gap-3 p-3 bg-input rounded-lg">
                <Globe className="w-5 h-5 text-text-secondary" />
                <span className="text-sm text-text-secondary">Advertising as <code className="text-text-primary">neuron._tcp.local</code></span>
              </div>
            </div>
          </div>
        </div>

        {/* Right Panel - Cluster Status & Controls */}
        <div className="lg:col-span-1">
          <div className="card p-6 h-full flex flex-col">
            {/* Cluster Status */}
            <div className="mb-6">
              <div className="flex items-center justify-between mb-4">
                <h2 className="text-xl font-semibold text-text-primary">Cluster Status</h2>
                <div className="flex items-center gap-2">
                  <div className={cn(
                    'w-2 h-2 rounded-full',
                    isHostActive ? 'bg-green-500' : 'bg-text-muted'
                  )} style={isHostActive ? { boxShadow: '0 0 8px rgba(34, 197, 94, 0.5)' } : {}} />
                  <span className="text-sm font-medium" style={{ color: isHostActive ? '#22C55E' : '#A1A1AA' }}>
                    {isHostActive ? 'Active' : 'Inactive'}
                  </span>
                </div>
              </div>

              <div className="space-y-4">
                <div className="p-4 bg-surface rounded-xl border border-border">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 bg-primary/20 rounded-lg flex items-center justify-center">
                        <Users className="w-5 h-5 text-primary" />
                      </div>
                      <div>
                        <p className="text-sm text-text-secondary">Connected Workers</p>
                        <p className="text-2xl font-bold text-text-primary">{workerCount}</p>
                      </div>
                    </div>
                  </div>

                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 bg-green-500/20 rounded-lg flex items-center justify-center">
                          <Shield className="w-5 h-5 text-green-500" />
                        </div>
                        <div>
                          <p className="text-sm text-text-secondary">Security</p>
                          <p className="text-lg font-bold text-green-500">TLS/mTLS Enabled</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <div className="p-4 bg-surface rounded-xl border border-border">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 bg-blue-500/20 rounded-lg flex items-center justify-center">
                          <Globe className="w-5 h-5 text-blue-500" />
                        </div>
                        <div>
                          <p className="text-sm text-text-secondary">Port</p>
                          <p className="text-lg font-bold text-text-primary">50051 (gRPC)</p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            {/* Host Worker Controls */}
            <div className="border-t border-border pt-6 mt-auto">
              <h3 className="font-medium text-text-primary mb-4">Host Worker</h3>
              <p className="text-sm text-text-secondary mb-4">
                Run a worker on this machine to contribute compute resources to the cluster
              </p>

              <div className="space-y-3">
                {isHostActive ? (
                  <button
                    onClick={handleStopHosting}
                    disabled={stopping}
                    className="btn-secondary w-full py-3"
                  >
                    <Square className="w-4 h-4 mr-2" />
                    {stopping ? 'Stopping...' : 'Stop Hosting'}
                  </button>
                ) : (
                  <button
                    onClick={handleStartHosting}
                    disabled={starting || !status?.coordinator_name}
                    className="btn-primary w-full py-3"
                  >
                    <Play className="w-4 h-4 mr-2" />
                    {starting ? 'Starting...' : 'Start Hosting'}
                  </button>
                )}
                {!isHostActive && !status?.coordinator_name && (
                  <div className="p-3 bg-surface rounded-lg border border-border text-sm text-text-secondary">
                    <p>Create a cluster first, then start hosting.</p>
                  </div>
                )}
                <div className="p-3 bg-surface rounded-lg border border-border text-sm text-text-secondary">
                  <p>When active, this machine will execute tasks alongside connected workers.</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Cluster Creation Dialog */}
      {showCreateDialog && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm">
          <div className="bg-surface rounded-2xl shadow-2xl p-6 md:p-8 max-w-md w-full mx-4">
            <h2 className="text-xl font-semibold text-text-primary">Create New Cluster</h2>
            <div className="space-y-4">
              <div>
                <label className="label">Cluster Name</label>
                <input
                  type="text"
                  value={clusterName}
                  onChange={(e) => setClusterName(e.target.value)}
                  className="input"
                  placeholder="My NEURON Cluster"
                />
              </div>
              <div className="flex gap-2">
                <button
                  onClick={() => setShowCreateDialog(false)}
                  className="btn-secondary flex-1"
                >
                  Cancel
                </button>
                <button
                  onClick={handleCreateCluster}
                  disabled={starting}
                  className="btn-primary flex-1"
                >
                  {starting ? 'Creating...' : 'Create'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default HostSetup