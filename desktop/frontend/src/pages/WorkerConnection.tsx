import { useState, useEffect } from 'react'
import {
  Wifi,
  WifiOff,
  Loader2,
  CheckCircle,
  AlertCircle,
  Server,
  Cpu,
  MemoryStick,
  RefreshCw,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

type ConnectionState = 'idle' | 'connecting' | 'connected' | 'error' | 'waiting_for_host'

export function WorkerConnection() {
  const {
    GetClusterStatus,
    JoinCluster,
    GetWorkers,
    GetSettings,
    SaveSettings,
    addNotification,
  } = useAppStore()

  const [connectionState, setConnectionState] = useState<ConnectionState>('idle')
  const [error, setError] = useState<string | null>(null)
  const [hostAddress, setHostAddress] = useState('')
  const [pairingCode, setPairingCode] = useState('')
  const [loading, setLoading] = useState(false)
  const [connectedWorker, setConnectedWorker] = useState<any>(null)
  const [discoveredHosts, setDiscoveredHosts] = useState<any[]>([])
  const [scanning, setScanning] = useState(false)

  // Check if already connected on mount
  useEffect(() => {
    checkExistingConnection()
  }, [])

  const checkExistingConnection = async () => {
    try {
      const status = await GetClusterStatus()
      if (status?.coordinatorState && status.coordinatorState !== 'Offline') {
        // Already connected as worker or host
        const workers = await GetWorkers()
        const currentWorker = workers?.find((w: any) => w.is_host_worker === false)
        if (currentWorker) {
          setConnectedWorker(currentWorker)
          setConnectionState('connected')
        }
      }
    } catch (err) {
      console.error('Failed to check connection:', err)
    }
  }

  const handleScan = async () => {
    setScanning(true)
    setError(null)
    try {
      // This would call a backend discovery method
      // For now, simulate discovery
      await new Promise(resolve => setTimeout(resolve, 2000))
      // In real implementation, this would call GetDiscoveredCoordinators()
      setDiscoveredHosts([
        { address: '192.168.1.10:50051', name: 'NEURON Cluster', version: '0.13.0' },
      ])
    } catch (err) {
      console.error('Scan failed:', err)
    } finally {
      setScanning(false)
    }
  }

  const handleConnect = async () => {
    if (!hostAddress || !pairingCode) {
      setError('Please enter both host address and pairing code')
      return
    }

    setConnectionState('connecting')
    setError(null)
    setLoading(true)

    try {
      await JoinCluster(hostAddress, pairingCode)

      // Save connection info for future auto-connect
      const settings = await GetSettings()
      await SaveSettings({
        ...settings,
        lastConnectedHost: hostAddress,
      })

      // Wait a moment for connection to establish
      await new Promise(resolve => setTimeout(resolve, 1500))

      const workers = await GetWorkers()
      const currentWorker = workers?.find((w: any) => w.is_host_worker === false)
      if (currentWorker) {
        setConnectedWorker(currentWorker)
        setConnectionState('connected')
        addNotification({
          type: 'success',
          title: 'Connected',
          message: 'Successfully connected to the cluster',
        })
      } else {
        setConnectionState('waiting_for_host')
      }
    } catch (err: any) {
      setConnectionState('error')
      setError(err?.message || 'Connection failed. Please check the address and pairing code.')
    } finally {
      setLoading(false)
    }
  }

  const handleDisconnect = async () => {
    // In a real implementation, this would call a LeaveCluster or similar method
    setConnectedWorker(null)
    setConnectionState('idle')
    setHostAddress('')
    setPairingCode('')
    addNotification({
      type: 'info',
      title: 'Disconnected',
      message: 'You have been disconnected from the cluster',
    })
  }

  return (
    <div className="min-h-screen bg-background flex flex-col">
      {/* Background decorative elements */}
      <div className="absolute inset-0 -z-10 opacity-30 pointer-events-none">
        <div className="absolute top-0 left-1/4 w-96 h-96 bg-primary/20 rounded-full blur-3xl" />
        <div className="absolute bottom-0 right-1/4 w-96 h-96 bg-primary-dark/20 rounded-full blur-3xl" />
        {/* Network lines */}
        <svg className="absolute inset-0 w-full h-full opacity-10" viewBox="0 0 1440 900" preserveAspectRatio="none">
          <defs>
            <linearGradient id="workerNeuralGradient" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#22C55E" stopOpacity="0.5"/>
              <stop offset="100%" stopColor="#16A34A" stopOpacity="0.3"/>
            </linearGradient>
          </defs>
          <path d="M200,400 Q400,200 600,400 Q800,600 1000,400 Q1200,200 1400,400" stroke="url(#workerNeuralGradient)" strokeWidth="1.5" fill="none" strokeLinecap="round" strokeLinejoin="round"/>
          <path d="M100,600 Q300,500 500,600 Q700,700 900,600 Q1100,500 1300,600" stroke="url(#workerNeuralGradient)" strokeWidth="1" fill="none" strokeLinecap="round" strokeLinejoin="round" opacity="0.5"/>
        </svg>
      </div>

      <div className="flex-1 flex items-center justify-center p-4 md:p-8">
        <div className="w-full max-w-4xl">
          {/* Header */}
          <div className="text-center mb-8">
            <div className="w-20 h-20 mx-auto mb-6 bg-green-500/20 rounded-2xl flex items-center justify-center">
              {connectionState === 'connected' ? (
                <CheckCircle className="w-10 h-10 text-green-500" />
              ) : connectionState === 'connecting' || connectionState === 'waiting_for_host' ? (
                <Loader2 className="w-10 h-10 text-green-500 animate-spin" />
              ) : connectionState === 'error' ? (
                <AlertCircle className="w-10 h-10 text-red-500" />
              ) : (
                <Wifi className="w-10 h-10 text-green-500" />
              )}
            </div>
            <h1 className="text-3xl font-bold text-text-primary">
              {connectionState === 'connected' ? 'Connected to Cluster' :
               connectionState === 'connecting' ? 'Connecting...' :
               connectionState === 'waiting_for_host' ? 'Waiting for Host Approval' :
               connectionState === 'error' ? 'Connection Failed' : 'Worker Connection'}
            </h1>
            <p className="text-text-secondary mt-2 max-w-md mx-auto">
              {connectionState === 'connected' ? 'You are now connected and ready to execute tasks.' :
               connectionState === 'connecting' ? 'Establishing secure connection to the coordinator...' :
               connectionState === 'waiting_for_host' ? 'The host needs to approve your connection request.' :
               connectionState === 'error' ? 'Unable to connect. Please verify your credentials and try again.' :
               'Enter the host coordinator address and pairing code to join a cluster.'}
            </p>
          </div>

          {/* Connection Form - Idle State */}
          {connectionState === 'idle' && (
            <div className="card p-6 md:p-8">
              <div className="space-y-6">
                <div>
                  <label className="label">Coordinator Address</label>
                  <div className="relative">
                    <input
                      type="text"
                      value={hostAddress}
                      onChange={(e) => setHostAddress(e.target.value)}
                      className="input pl-12"
                      placeholder="192.168.1.10:50051"
                    />
                    <Wifi className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-text-muted" />
                  </div>
                </div>

                <div>
                  <label className="label">Pairing Code</label>
                  <input
                    type="text"
                    value={pairingCode}
                    onChange={(e) => setPairingCode(e.target.value)}
                    className="input"
                    placeholder="A1B2-C3D4-E5F6-G7H8"
                    style={{ textTransform: 'uppercase' }}
                  />
                  <p className="text-sm text-text-secondary mt-1">Get this code from the cluster administrator</p>
                </div>

                {error && (
                  <div className="p-4 rounded-lg bg-red-900/20 border border-red-500/30">
                    <div className="flex items-start gap-3">
                      <AlertCircle className="w-5 h-5 text-red-500 mt-0.5" />
                      <div>
                        <h4 className="font-medium text-red-400">Connection Error</h4>
                        <p className="text-sm text-red-300 mt-1">{error}</p>
                      </div>
                    </div>
                  </div>
                )}

                <div className="flex items-center gap-4 pt-4 border-t border-border">
                  <button
                    onClick={handleScan}
                    disabled={scanning}
                    className="btn-secondary flex-1"
                  >
                    <RefreshCw className={cn('w-4 h-4 mr-2', scanning && 'animate-spin')} />
                    {scanning ? 'Scanning...' : 'Scan Network'}
                  </button>
                  <button
                    onClick={handleConnect}
                    disabled={loading || !hostAddress || !pairingCode}
                    className="btn-primary flex-1"
                  >
                    {loading ? (
                      <>
                        <Loader2 className="w-4 h-4 animate-spin mr-2" />
                        Connecting...
                      </>
                    ) : (
                      <>
                        <Wifi className="w-4 h-4 mr-2" />
                        Connect
                      </>
                    )}
                  </button>
                </div>

                {/* Discovered Hosts */}
                {discoveredHosts.length > 0 && (
                  <div className="pt-4 border-t border-border">
                    <h3 className="font-medium text-text-primary mb-3">Discovered Clusters</h3>
                    <div className="space-y-2">
                      {discoveredHosts.map((host) => (
                        <button
                          key={host.address}
                          onClick={() => {
                            setHostAddress(host.address)
                          }}
                          className="w-full p-3 rounded-xl bg-surface border border-border text-left hover:border-primary hover:bg-hover-bg transition-colors"
                        >
                          <div className="flex items-center justify-between">
                            <div className="flex items-center gap-3">
                              <div className="w-8 h-8 bg-green-500/20 rounded-lg flex items-center justify-center">
                                <Server className="w-4 h-4 text-green-500" />
                              </div>
                              <div>
                                <p className="font-medium text-text-primary">{host.name}</p>
                                <p className="text-sm text-text-secondary font-mono">{host.address}</p>
                              </div>
                            </div>
                            <Wifi className="w-5 h-5 text-primary" />
                          </div>
                        </button>
                      ))}
                    </div>
                  </div>
                )}

                {/* Manual Entry Help */}
                <div className="pt-4 border-t border-border">
                  <p className="text-sm text-text-secondary text-center">
                    Don't see your cluster? <span className="text-primary font-medium">Enter manually above</span>
                  </p>
                </div>
              </div>
            </div>
          )}

          {/* Connecting State */}
          {(connectionState === 'connecting' || connectionState === 'waiting_for_host') && (
            <div className="card p-8 text-center">
              <div className="w-24 h-24 mx-auto mb-6 bg-primary/20 rounded-full flex items-center justify-center">
                <Loader2 className="w-12 h-12 text-primary animate-spin" />
              </div>
              <h2 className="text-xl font-semibold text-text-primary mb-2">
                {connectionState === 'connecting' ? 'Establishing Connection' : 'Waiting for Host Approval'}
              </h2>
              <p className="text-text-secondary max-w-md mx-auto mb-6">
                {connectionState === 'connecting'
                  ? 'Setting up secure TLS connection and registering with the coordinator...'
                  : 'Your connection request has been sent. The host administrator needs to approve it.'}
              </p>
              <div className="space-y-3 text-sm text-text-secondary max-w-md mx-auto">
                <div className="flex items-center justify-center gap-2">
                  <div className="w-2 h-2 rounded-full bg-primary animate-pulse" />
                  <span>Handshake</span>
                </div>
                <div className="flex items-center justify-center gap-2">
                  <div className="w-2 h-2 rounded-full bg-primary/50" />
                  <span>Authentication</span>
                </div>
                <div className="flex items-center justify-center gap-2">
                  <div className="w-2 h-2 rounded-full bg-primary/30" />
                  <span>Registration</span>
                </div>
              </div>
              {connectionState === 'waiting_for_host' && (
                <div className="mt-6 p-4 bg-surface rounded-xl border border-border">
                  <p className="text-sm text-text-secondary">
                    Pairing code: <code className="font-mono text-text-primary ml-2">{pairingCode}</code>
                  </p>
                </div>
              )}
            </div>
          )}

          {/* Connected State */}
          {connectionState === 'connected' && connectedWorker && (
            <div className="space-y-6">
              {/* Worker Status Card */}
              <div className="card p-6 bg-gradient-to-br from-green-500/10 to-green-600/10 border-green-500/30">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-4">
                    <div className="w-16 h-16 bg-green-500/20 rounded-xl flex items-center justify-center">
                      <CheckCircle className="w-8 h-8 text-green-500" />
                    </div>
                    <div>
                      <h2 className="text-xl font-semibold text-text-primary">Worker Active</h2>
                      <p className="text-text-secondary">{connectedWorker.worker_id}</p>
                    </div>
                  </div>
                  <button
                    onClick={handleDisconnect}
                    className="btn-secondary"
                  >
                    <WifiOff className="w-4 h-4 mr-2" />
                    Disconnect
                  </button>
                </div>
              </div>

              {/* Resource Info */}
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="card p-4 text-center">
                  <Cpu className="w-8 h-8 text-primary mx-auto mb-2" />
                  <p className="text-sm text-text-secondary">CPU Cores</p>
                  <p className="text-2xl font-bold text-text-primary">{connectedWorker.cpu_cores}</p>
                </div>
                <div className="card p-4 text-center">
                  <MemoryStick className="w-8 h-8 text-green-500 mx-auto mb-2" />
                  <p className="text-sm text-text-secondary">Memory</p>
                  <p className="text-2xl font-bold text-text-primary">
                    {connectedWorker.total_memory_bytes
                      ? `${(connectedWorker.total_memory_bytes / 1024 / 1024 / 1024).toFixed(1)} GB`
                      : 'N/A'}
                  </p>
                </div>
                <div className="card p-4 text-center">
                  <Server className="w-8 h-8 text-blue-500 mx-auto mb-2" />
                  <p className="text-sm text-text-secondary">Execution Slots</p>
                  <p className="text-2xl font-bold text-text-primary">
                    {connectedWorker.available_slots}/{connectedWorker.max_concurrent_tasks}
                  </p>
                </div>
              </div>

              {/* Supported Workloads */}
              {connectedWorker.supportedWorkloadTypes && connectedWorker.supportedWorkloadTypes.length > 0 && (
                <div className="card p-6">
                  <h3 className="font-semibold text-text-primary mb-4">Supported Workload Types</h3>
                  <div className="flex flex-wrap gap-2">
                    {connectedWorker.supportedWorkloadTypes.map((type: string) => (
                      <span key={type} className="badge bg-primary/20 text-primary">{type}</span>
                    ))}
                  </div>
                </div>
              )}

              {/* GPU Info */}
              {connectedWorker.gpus && connectedWorker.gpus.length > 0 && (
                <div className="card p-6">
                  <h3 className="font-semibold text-text-primary mb-4">GPU Resources</h3>
                  <div className="space-y-2">
                    {connectedWorker.gpus.map((gpu: any, idx: number) => (
                      <div key={idx} className="p-3 bg-surface rounded-lg border border-border">
                        <div className="flex items-center justify-between">
                          <div className="flex items-center gap-3">
                            <Cpu className="w-5 h-5 text-primary" />
                            <div>
                              <p className="font-medium text-text-primary">{gpu.name}</p>
                              <p className="text-sm text-text-secondary">{gpu.vram_mb} MB VRAM</p>
                            </div>
                          </div>
                          <span className="badge bg-green-500/20 text-green-500">
                            {gpu.utilization_pct?.toFixed(1) || 0}% utilized
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Error State */}
          {connectionState === 'error' && (
            <div className="card p-8 text-center">
              <div className="w-20 h-20 mx-auto mb-6 bg-red-500/20 rounded-full flex items-center justify-center">
                <AlertCircle className="w-10 h-10 text-red-500" />
              </div>
              <h2 className="text-xl font-semibold text-text-primary mb-2">Connection Failed</h2>
              <p className="text-text-secondary max-w-md mx-auto mb-6">
                {error || 'Unable to connect to the cluster. Please verify the address and pairing code.'}
              </p>
              <div className="flex items-center justify-center gap-4">
                <button onClick={() => setConnectionState('idle')} className="btn-primary">
                  <Wifi className="w-4 h-4 mr-2" />
                  Try Again
                </button>
                <button onClick={() => { setConnectionState('idle'); setHostAddress(''); setPairingCode(''); }} className="btn-secondary">
                  Change Address
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

export default WorkerConnection