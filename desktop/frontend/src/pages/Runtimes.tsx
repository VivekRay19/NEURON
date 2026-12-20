import { useEffect, useState } from 'react'
import {
  Loader2,
  CheckCircle,
  XCircle,
  Cpu,
  FileCode,
  Film,
  Brain,
  Settings,
  Play,
  X,
  ArrowRight,
  Monitor,
  AlertTriangle,
} from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

// Runtime types
interface RuntimeInfo {
  id: string
  name: string
  icon: React.ReactNode
  color: string
  bgColor: string
  description: string
  workloadTypes: string[]
  requiredCapabilities: string[]
  available: boolean
  version?: string
  executablePath?: string
  supportedOS: string[]
  supportedArch: string[]
  resourceRequirements: {
    cpuCores: number
    memoryBytes: number
    diskBytes: number
    gpuCount: number
  }
  adapterId?: string
  adapterVersion?: string
}

interface RuntimeHealth {
  runtimeId: string
  status: 'healthy' | 'degraded' | 'unavailable'
  circuitBreaker: 'closed' | 'open' | 'half-open'
  lastSuccessfulExecution?: string
  recentFailures: number
  totalExecutions: number
  averageDurationMs?: number
}

interface WorkerCompatibility {
  workerId: string
  hostname: string
  status: string
  cpuCores: number
  memoryUtilization: number
  cpuUtilization: number
  compatible: boolean
  supportedRuntimes: string[]
  gpuInfo?: Array<{
    deviceId: number
    name: string
    vramMb: number
    computeCapability: string
    driverVersion: string
    cudaVersion: string
    utilizationPct: number
  }>
  totalMemoryBytes?: number
  availableMemoryBytes?: number
  totalDiskBytes?: number
  availableDiskBytes?: number
  os?: string
  arch?: string
  supportedWorkloadTypes?: string[]
  runtimeCapabilities?: Array<{
    runtimeId: string
    version: string
    executablePath: string
    supportedDevices: string[]
    supportedWorkloads: string[]
    minCpuCores: number
    minMemoryBytes: number
    minDiskBytes: number
    gpuRequired: boolean
    minGpuVramMb: number
    properties: Record<string, string>
  }>
}

interface WorkloadFormData {
  workloadType: string
  config: Record<string, any>
}

interface RecoveryEvent {
  taskId: string
  runtimeId: string
  workerId: string
  failureCategory: string
  recoveryLevel: string
  recoveryAction: string
  outcome: 'recovered' | 'failed'
  timestamp: string
}

export function Runtimes() {
  const {
    GetAdapters,
    GetWorkers,
    SubmitWorkload,
    setAdapters,
    setWorkers,
  } = useAppStore()
  
  const navigate = useNavigate()

  const [runtimes, setRuntimes] = useState<RuntimeInfo[]>([])
  const [runtimeHealth, setRuntimeHealth] = useState<RuntimeHealth[]>([])
  const [workers, setWorkersState] = useState<WorkerCompatibility[]>([])
  const [recoveryEvents, setRecoveryEvents] = useState<RecoveryEvent[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [selectedRuntime, setSelectedRuntime] = useState<RuntimeInfo | null>(null)
  const [showSubmitModal, setShowSubmitModal] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [workloadForm, setWorkloadForm] = useState<WorkloadFormData>({
    workloadType: '',
    config: {}
  })

  // Load data on mount and periodically
  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 60000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      const [adapters, workersData] = await Promise.all([
        GetAdapters(),
        GetWorkers(),
      ])

      // Fetch runtime health from dashboard API
      let healthData: RuntimeHealth[] = []
      try {
        const healthResp = await fetch('/api/runtimes')
        if (healthResp.ok) {
          const healthJson = await healthResp.json()
          const runtimesList = healthJson.runtimes || []
          healthData = runtimesList.map((rt: any) => {
            const total = rt.total_workers || 0
            const healthy = rt.healthy_workers || 0
            const status = total === 0 ? 'unavailable' : (healthy === total ? 'healthy' : healthy > 0 ? 'degraded' : 'unavailable')
            return {
              runtimeId: rt.runtime_id,
              status,
              circuitBreaker: healthy === total ? 'closed' : (healthy > 0 ? 'half-open' : 'open'),
              lastSuccessfulExecution: undefined,
              recentFailures: total - healthy,
              totalExecutions: total,
              averageDurationMs: undefined,
            }
          })
        }
      } catch (e) {
        // Dashboard API may not be available in all modes
        console.debug('Runtime health API unavailable:', e)
      }

      // Fetch recovery events from dashboard API
      let recoveryData: RecoveryEvent[] = []
      try {
        const recoveryResp = await fetch('/api/recovery-events?limit=50')
        if (recoveryResp.ok) {
          const recoveryJson = await recoveryResp.json()
          const events = recoveryJson.events || []
          recoveryData = events.map((e: any) => ({
            taskId: e.task_id,
            runtimeId: e.runtime_id || 'unknown',
            workerId: e.worker_id || 'unknown',
            failureCategory: e.event_category || 'unknown',
            recoveryLevel: 'unknown',
            recoveryAction: e.recovery_action || 'unknown',
            outcome: e.result === 'recovered' ? 'recovered' : 'failed',
            timestamp: new Date(e.timestamp).toISOString(),
          }))
        }
      } catch (e) {
        console.debug('Recovery events API unavailable:', e)
      }

      if (adapters) {
        setAdapters(adapters)
        // Transform adapters to runtime info
        const runtimeData = transformAdaptersToRuntimes(adapters)
        setRuntimes(runtimeData)
      }

      if (workersData) {
        setWorkers(workersData)
        const workerCompat = transformWorkersToCompatibility(workersData, runtimes)
        setWorkersState(workerCompat)
      }

      setRuntimeHealth(healthData)
      setRecoveryEvents(recoveryData)
    } catch (error) {
      console.error('Failed to load runtimes:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  // Transform adapters to runtime info
  const transformAdaptersToRuntimes = (adapters: any[]): RuntimeInfo[] => {
    const runtimeMap: Record<string, Partial<RuntimeInfo>> = {
      'com.neuron.blender': {
        name: 'Blender',
        icon: <Monitor className="w-6 h-6" />,
        color: 'text-orange-600 dark:text-orange-400',
        bgColor: 'bg-orange-100 dark:bg-orange-900/30',
        description: '3D rendering and animation',
        workloadTypes: ['blender_render'],
        requiredCapabilities: ['blender_render'],
        supportedOS: ['windows', 'linux', 'darwin'],
        supportedArch: ['amd64'],
        resourceRequirements: {
          cpuCores: 2,
          memoryBytes: 4 * 1024 * 1024 * 1024,
          diskBytes: 10 * 1024 * 1024 * 1024,
          gpuCount: 1,
        },
      },
      'com.neuron.ffmpeg': {
        name: 'FFmpeg',
        icon: <Film className="w-6 h-6" />,
        color: 'text-blue-600 dark:text-blue-400',
        bgColor: 'bg-blue-100 dark:bg-blue-900/30',
        description: 'Video/audio processing and transcoding',
        workloadTypes: ['ffmpeg_transcode', 'ffmpeg_video_segment', 'ffmpeg_audio_process', 'ffmpeg_probe'],
        requiredCapabilities: ['ffmpeg_transcode', 'ffmpeg_video_segment', 'ffmpeg_audio_process', 'ffmpeg_probe'],
        supportedOS: ['windows', 'linux', 'darwin'],
        supportedArch: ['amd64', 'arm64'],
        resourceRequirements: {
          cpuCores: 2,
          memoryBytes: 2 * 1024 * 1024 * 1024,
          diskBytes: 5 * 1024 * 1024 * 1024,
          gpuCount: 0,
        },
      },
      'com.neuron.python': {
        name: 'Python',
        icon: <Brain className="w-6 h-6" />,
        color: 'text-green-600 dark:text-green-400',
        bgColor: 'bg-green-100 dark:bg-green-900/30',
        description: 'Python execution and AI/ML workloads',
        workloadTypes: ['python_script', 'python_batch', 'python_ai_inference', 'python_ml_train', 'python_data_processing'],
        requiredCapabilities: ['python_script', 'python_batch', 'python_ai_inference', 'python_ml_train', 'python_data_processing'],
        supportedOS: ['windows', 'linux', 'darwin'],
        supportedArch: ['amd64', 'arm64'],
        resourceRequirements: {
          cpuCores: 1,
          memoryBytes: 1 * 1024 * 1024 * 1024,
          diskBytes: 2 * 1024 * 1024 * 1024,
          gpuCount: 0,
        },
      },
    }

    return adapters.map(adapter => {
      const runtimeInfo = runtimeMap[adapter.id] || {}
      return {
        id: adapter.id,
        name: adapter.name,
        icon: runtimeInfo.icon || <FileCode className="w-6 h-6" />,
        color: runtimeInfo.color || 'text-primary-600 dark:text-primary-400',
        bgColor: runtimeInfo.bgColor || 'bg-primary-100 dark:bg-primary-900/30',
        description: adapter.description,
        workloadTypes: adapter.supportedWorkloadTypes || [],
        requiredCapabilities: adapter.requiredCapabilities || [],
        available: adapter.enabled,
        version: adapter.version,
        adapterId: adapter.id,
        adapterVersion: adapter.version,
        supportedOS: runtimeInfo.supportedOS || [],
        supportedArch: runtimeInfo.supportedArch || [],
        resourceRequirements: runtimeInfo.resourceRequirements || { cpuCores: 1, memoryBytes: 1024 * 1024 * 1024, diskBytes: 1024 * 1024 * 1024, gpuCount: 0 },
      }
    })
  }

  // Transform workers to compatibility info
  const transformWorkersToCompatibility = (workersData: any[], runtimes: RuntimeInfo[]): WorkerCompatibility[] => {
    return workersData.map(worker => {
      const availableRuntimes = runtimes.filter(rt => rt.available)
      
      // Check compatibility for each available runtime based on worker capabilities
      const supportedRuntimes: string[] = []
      const incompatibleRuntimes: string[] = []
      
      for (const rt of availableRuntimes) {
        let isCompatible = true
        
        // Check if worker supports the required workload types
        const workerWorkloadTypes = worker.supportedWorkloadTypes || []
        const requiredCapabilities = rt.requiredCapabilities || []
        const hasAllCapabilities = requiredCapabilities.every(cap => workerWorkloadTypes.includes(cap))
        
        if (!hasAllCapabilities) {
          isCompatible = false
        }
        
        // Check resource requirements
        const requiredCpu = rt.resourceRequirements?.cpuCores || 1
        const requiredMemory = rt.resourceRequirements?.memoryBytes || 0
        const requiredDisk = rt.resourceRequirements?.diskBytes || 0
        const requiredGpuCount = rt.resourceRequirements?.gpuCount || 0
        
        if (worker.cpuCores < requiredCpu) {
          isCompatible = false
        }
        
        if (worker.totalMemoryBytes && worker.availableMemoryBytes < requiredMemory) {
          isCompatible = false
        }
        
        if (worker.totalDiskBytes && worker.availableDiskBytes < requiredDisk) {
          isCompatible = false
        }
        
        // Check GPU requirements
        if (requiredGpuCount > 0) {
          const workerGpus = worker.gpuInfo || []
          if (workerGpus.length < requiredGpuCount) {
            isCompatible = false
          }
        }
        
        // Check runtime capabilities if available
        const runtimeCaps = worker.runtimeCapabilities || []
        const matchingCap = runtimeCaps.find((rc: { runtimeId: string }) => rc.runtimeId === rt.id)
        if (matchingCap) {
          if (matchingCap.minCpuCores > 0 && worker.cpuCores < matchingCap.minCpuCores) {
            isCompatible = false
          }
          if (matchingCap.minMemoryBytes > 0 && worker.availableMemoryBytes && worker.availableMemoryBytes < matchingCap.minMemoryBytes) {
            isCompatible = false
          }
          if (matchingCap.minDiskBytes > 0 && worker.availableDiskBytes && worker.availableDiskBytes < matchingCap.minDiskBytes) {
            isCompatible = false
          }
          if (matchingCap.gpuRequired && (worker.gpuInfo || []).length === 0) {
            isCompatible = false
          }
          if (matchingCap.minGpuVramMb > 0) {
            const hasSufficientVram = (worker.gpuInfo || []).some((gpu: { vramMb: number }) => gpu.vramMb >= matchingCap.minGpuVramMb)
            if (!hasSufficientVram) {
              isCompatible = false
            }
          }
        }
        
        if (isCompatible) {
          supportedRuntimes.push(rt.id)
        } else {
          incompatibleRuntimes.push(rt.id)
        }
      }
      
      // Overall compatibility - compatible if at least one runtime is supported
      const compatible = supportedRuntimes.length > 0

      return {
        workerId: worker.workerId,
        hostname: worker.hostname,
        status: worker.status,
        cpuCores: worker.cpuCores,
        memoryUtilization: worker.memoryUtilization,
        cpuUtilization: worker.cpuUtilization,
        compatible,
        supportedRuntimes,
        gpuInfo: worker.gpuInfo || [],
        totalMemoryBytes: worker.totalMemoryBytes,
        availableMemoryBytes: worker.availableMemoryBytes,
        totalDiskBytes: worker.totalDiskBytes,
        availableDiskBytes: worker.availableDiskBytes,
        os: worker.os,
        arch: worker.arch,
        supportedWorkloadTypes: worker.supportedWorkloadTypes,
        runtimeCapabilities: worker.runtimeCapabilities,
      }
    })
  }

  const handleRuntimeClick = (runtime: RuntimeInfo) => {
    setSelectedRuntime(runtime)
    setWorkloadForm({
      workloadType: runtime.workloadTypes[0] || '',
      config: {}
    })
    setShowSubmitModal(true)
  }

  const handleSubmitWorkload = async () => {
    if (!selectedRuntime) return

    setSubmitting(true)
    setSubmitError(null)

    try {
      const request = new (await import('../../wailsjs/go/models')).desktop.SubmitWorkloadRequest({
        workload_type: workloadForm.workloadType,
        priority: 5,
        share_weight: 5,
        config: workloadForm.config,
        execution_constraints: workloadForm.config.executionConstraints,
        metadata: workloadForm.config.metadata,
      })
      await SubmitWorkload(request)
      
      setShowSubmitModal(false)
      setSubmitError(null)
      navigate(`/jobs`)
    } catch (error) {
      setSubmitError(`Failed to submit workload: ${String(error)}`)
    } finally {
      setSubmitting(false)
    }
  }

  const getStatusBadge = (available: boolean) => {
    if (available) {
      return (
        <span className={cn('badge', 'badge-success')}>
          <CheckCircle className="w-3 h-3 mr-1" />
          Available
        </span>
      )
    }
    return (
      <span className={cn('badge', 'badge-neutral')}>
        <XCircle className="w-3 h-3 mr-1" />
        Unavailable
      </span>
    )
  }

  const getHealthBadge = (health: RuntimeHealth | undefined) => {
    if (!health) {
      return (
        <span className={cn('badge', 'badge-neutral')}>
          <Monitor className="w-3 h-3 mr-1" />
          Unknown
        </span>
      )
    }
    const config: Record<string, { label: string; color: string }> = {
      healthy: { label: 'Healthy', color: 'badge-success' },
      degraded: { label: 'Degraded', color: 'badge-warning' },
      unavailable: { label: 'Unavailable', color: 'badge-destructive' },
    }
    const c = config[health.status] || config.unavailable
    const icon = health.status === 'healthy' ? <CheckCircle className="w-3 h-3 mr-1" /> : health.status === 'degraded' ? <AlertTriangle className="w-3 h-3 mr-1" /> : <XCircle className="w-3 h-3 mr-1" />
    return (
      <span className={cn('badge', c.color)}>
        {icon}
        {c.label}
      </span>
    )
  }

  const getCircuitBreakerBadge = (health: RuntimeHealth | undefined) => {
    if (!health) {
      return (
        <span className={cn('badge', 'badge-neutral', 'text-xs')}>
          Unknown
        </span>
      )
    }
    const config: Record<string, { label: string; color: string }> = {
      closed: { label: 'Closed', color: 'badge-success' },
      open: { label: 'Open', color: 'badge-destructive' },
      'half-open': { label: 'Half-Open', color: 'badge-warning' },
    }
    const c = config[health.circuitBreaker] || config.closed
    return (
      <span className={cn('badge', c.color, 'text-xs', 'ml-2')}>
        {c.label}
      </span>
    )
  }

  const getWorkloadTypeBadge = (type: string) => {
    const icons: Record<string, React.ReactNode> = {
      'blender_render': <Monitor className="w-3 h-3" />,
      'ffmpeg_transcode': <Film className="w-3 h-3" />,
      'ffmpeg_video_segment': <Film className="w-3 h-3" />,
      'ffmpeg_audio_process': <Film className="w-3 h-3" />,
      'ffmpeg_probe': <Film className="w-3 h-3" />,
      'python_script': <FileCode className="w-3 h-3" />,
      'python_batch': <FileCode className="w-3 h-3" />,
      'python_ai_inference': <Brain className="w-3 h-3" />,
      'python_ml_train': <Brain className="w-3 h-3" />,
      'python_data_processing': <Brain className="w-3 h-3" />,
    }

    const colors: Record<string, string> = {
      'blender_render': 'badge-warning',
      'ffmpeg_transcode': 'badge-info',
      'ffmpeg_video_segment': 'badge-info',
      'ffmpeg_audio_process': 'badge-info',
      'ffmpeg_probe': 'badge-info',
      'python_script': 'badge-success',
      'python_batch': 'badge-success',
      'python_ai_inference': 'badge-primary',
      'python_ml_train': 'badge-primary',
      'python_data_processing': 'badge-primary',
    }

    return (
      <span className={cn('badge text-xs flex items-center gap-1', colors[type] || 'badge-neutral')}>
        {icons[type] || <FileCode className="w-3 h-3" />}
        {type}
      </span>
    )
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  return (
    <div className="space-y-6 animate-in">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Runtime Integrations</h1>
          <p className="text-surface-500 mt-1">
            Manage Blender, FFmpeg, and Python runtime workloads across your cluster
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
        </div>
      </div>

      {/* Runtime Overview Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {runtimes.map((runtime) => (
          <div
            key={runtime.id}
            onClick={() => handleRuntimeClick(runtime)}
            className={cn(
              'card-hover p-6 cursor-pointer transition-all',
              'border-l-4',
              runtime.available ? 'border-green-500' : 'border-surface-300 dark:border-surface-600'
            )}
          >
            <div className="flex items-start justify-between mb-4">
              <div className={cn('p-3 rounded-xl', runtime.bgColor)}>
                {runtime.icon}
              </div>
              <div className="flex items-center gap-1">
                {getStatusBadge(runtime.available)}
                {getHealthBadge(runtimeHealth.find(h => h.runtimeId === runtime.id))}
                {getCircuitBreakerBadge(runtimeHealth.find(h => h.runtimeId === runtime.id))}
              </div>
            </div>

            <h3 className="font-semibold text-surface-900 dark:text-white mb-1">{runtime.name}</h3>
            <p className="text-sm text-surface-500 mb-4 line-clamp-2">{runtime.description}</p>

            <div className="flex flex-wrap gap-2 mb-4">
              {runtime.workloadTypes.map((type) => (
                <span key={type}>{getWorkloadTypeBadge(type)}</span>
              ))}
            </div>

            <div className="border-t border-surface-200 dark:border-surface-700 pt-4 space-y-2">
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Version</span>
                <span className="font-mono text-surface-900 dark:text-white">{runtime.version || 'Unknown'}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Adapter ID</span>
                <span className="font-mono text-surface-900 dark:text-white truncate max-w-[150px]">{runtime.adapterId || 'N/A'}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Adapter Version</span>
                <span className="font-mono text-surface-900 dark:text-white">{runtime.adapterVersion || 'N/A'}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Supported OS</span>
                <span className="font-medium">{runtime.supportedOS.join(', ')}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Architecture</span>
                <span className="font-medium">{runtime.supportedArch.join(', ')}</span>
              </div>
            </div>

            <div className="flex items-center gap-2 pt-4 border-t border-surface-200 dark:border-surface-700 text-sm text-primary-600 dark:text-primary-400">
              <ArrowRight className="w-4 h-4" />
              <span>Click to submit workload</span>
            </div>
          </div>
        ))}

        {runtimes.length === 0 && (
          <div className="col-span-full card-hover p-12 text-center">
            <Settings className="w-12 h-12 text-surface-400 mx-auto mb-4" />
            <h3 className="text-lg font-medium text-surface-900 dark:text-white mb-2">No runtimes available</h3>
            <p className="text-surface-500">
              Register adapters to enable Blender, FFmpeg, and Python workloads
            </p>
          </div>
        )}
      </div>

      {/* Worker Compatibility */}
      <div className="card p-6">
        <h2 className="text-lg font-semibold text-surface-900 dark:text-white mb-4 flex items-center gap-2">
          <Cpu className="w-5 h-5" />
          Worker Compatibility
        </h2>

        {workers.length === 0 ? (
          <div className="text-center py-8 text-surface-500">
            <Monitor className="w-12 h-12 mx-auto text-surface-400 mb-4" />
            <p>No workers connected</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="table">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-surface-400 border-b border-surface-200 dark:border-surface-700">
                  <th className="py-2 pr-3 font-medium">Worker</th>
                  <th className="py-2 px-3 font-medium">Status</th>
                  <th className="py-2 px-3 font-medium">CPU / RAM</th>
                  <th className="py-2 px-3 font-medium">GPU</th>
                  <th className="py-2 px-3 font-medium">Supported Runtimes</th>
                  <th className="py-2 px-3 font-medium">Compatibility</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100 dark:divide-surface-800">
                {workers.map((worker) => (
                  <tr key={worker.workerId}>
                    <td className="py-3 pr-3">
                      <div className="font-medium text-surface-900 dark:text-white">{worker.hostname}</div>
                      <div className="text-xs text-surface-500 font-mono">{worker.workerId}</div>
                    </td>
                    <td className="py-3 px-3">
                      <span className={cn('badge', worker.status === 'ONLINE' ? 'badge-success' : worker.status === 'SUSPECT' ? 'badge-warning' : 'badge-neutral')}>
                        {worker.status}
                      </span>
                    </td>
                    <td className="py-3 px-3 text-sm text-surface-600">
                      {worker.cpuUtilization.toFixed(1)}% / {worker.memoryUtilization.toFixed(1)}%
                    </td>
                    <td className="py-3 px-3">
                      {worker.gpuInfo && worker.gpuInfo.length > 0 ? (
                        <div className="space-y-1">
                          {worker.gpuInfo.map((gpu) => (
                            <span key={gpu.deviceId} className="badge badge-info text-xs">
                              {gpu.name} ({gpu.vramMb} MB)
                            </span>
                          ))}
                        </div>
                      ) : (
                        <span className="text-surface-400 text-sm">No GPU</span>
                      )}
                    </td>
                    <td className="py-3 px-3">
                      <div className="flex flex-wrap gap-1">
                        {worker.supportedRuntimes.map((rtId) => {
                          const rt = runtimes.find(r => r.id === rtId)
                          return (
                            <span key={rtId} className={cn('badge text-xs', rt?.bgColor?.replace('bg-', 'bg-') || 'badge-neutral')}>
                              {rt?.name || rtId}
                            </span>
                          )
                        })}
                      </div>
                    </td>
                    <td className="py-3 px-3">
                      <span className={cn('badge', worker.compatible ? 'badge-success' : 'badge-neutral')}>
                        {worker.compatible ? 'Compatible' : 'Incompatible'}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Workload Submission Modal */}
      {showSubmitModal && selectedRuntime && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
          <div className="bg-white dark:bg-surface-900 rounded-xl shadow-xl max-w-2xl w-full mx-4 max-h-[90vh] overflow-y-auto">
            <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className={cn('p-2 rounded-lg', selectedRuntime.bgColor)}>
                  {selectedRuntime.icon}
                </div>
                <div>
                  <h3 className="font-semibold text-surface-900 dark:text-white">Submit {selectedRuntime.name} Workload</h3>
                  <p className="text-sm text-surface-500">{selectedRuntime.description}</p>
                </div>
              </div>
              <button
                onClick={() => setShowSubmitModal(false)}
                className="p-2 rounded-lg hover:bg-surface-100 dark:hover:bg-surface-800"
              >
                <X className="w-5 h-5 text-surface-500" />
              </button>
            </div>

            <div className="p-6 space-y-6">
              {/* Workload Type Selection */}
              <div>
                <label className="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-2">
                  Workload Type
                </label>
                <select
                  value={workloadForm.workloadType}
                  onChange={(e) => setWorkloadForm({ ...workloadForm, workloadType: e.target.value })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                >
                  {selectedRuntime.workloadTypes.map((type) => (
                    <option key={type} value={type}>{type}</option>
                  ))}
                </select>
              </div>

              {/* Runtime-specific Configuration */}
              <div>
                <label className="block text-sm font-medium text-surface-700 dark:text-surface-300 mb-2">
                  Configuration
                </label>
                <div className="bg-surface-50 dark:bg-surface-800/50 rounded-lg p-4 space-y-4">
                  {getWorkloadConfigFields(selectedRuntime.id, workloadForm.workloadType).map((field) => (
                    <div key={field.key}>
                      <label className="block text-sm text-surface-600 dark:text-surface-400 mb-1">
                        {field.label} {field.required && <span className="text-red-500">*</span>}
                      </label>
                      {field.type === 'select' ? (
                        <select
                          value={workloadForm.config[field.key] || field.default || ''}
                          onChange={(e) => setWorkloadForm({
                            ...workloadForm,
                            config: { ...workloadForm.config, [field.key]: e.target.value }
                          })}
                          className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                        >
                          {field.options?.map((opt: string) => (
                            <option key={opt} value={opt}>{opt}</option>
                          ))}
                        </select>
                      ) : field.type === 'number' ? (
                        <input
                          type="number"
                          value={workloadForm.config[field.key] || field.default || ''}
                          onChange={(e) => setWorkloadForm({
                            ...workloadForm,
                            config: { ...workloadForm.config, [field.key]: parseFloat(e.target.value) || 0 }
                          })}
                          min={field.min}
                          max={field.max}
                          step={field.step}
                          className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                        />
                      ) : field.type === 'textarea' ? (
                        <textarea
                          value={workloadForm.config[field.key] || ''}
                          onChange={(e) => setWorkloadForm({
                            ...workloadForm,
                            config: { ...workloadForm.config, [field.key]: e.target.value }
                          })}
                          rows={3}
                          className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                          placeholder={field.placeholder}
                        />
                      ) : (
                        <input
                          type="text"
                          value={workloadForm.config[field.key] || ''}
                          onChange={(e) => setWorkloadForm({
                            ...workloadForm,
                            config: { ...workloadForm.config, [field.key]: e.target.value }
                          })}
                          className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                          placeholder={field.placeholder}
                        />
                      )}
                      {field.help && <p className="text-xs text-surface-500 mt-1">{field.help}</p>}
                    </div>
                  ))}
                </div>
              </div>

              {/* Error Display */}
              {submitError && (
                <div className="p-3 rounded-lg bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-900/50 text-red-700 dark:text-red-300 text-sm">
                  {submitError}
                </div>
              )}

              {/* Action Buttons */}
              <div className="flex justify-end gap-3 pt-4 border-t border-surface-200 dark:border-surface-700">
                <button
                  onClick={() => setShowSubmitModal(false)}
                  className="px-4 py-2 rounded-lg border border-surface-200 dark:border-surface-700 text-sm"
                >
                  Cancel
                </button>
                <button
                  onClick={handleSubmitWorkload}
                  disabled={submitting}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary-600 text-white text-sm hover:bg-primary-700 disabled:opacity-50"
                >
                  {submitting ? (
                    <Loader2 className="w-4 h-4 animate-spin" />
                  ) : (
                    <Play className="w-4 h-4" />
                  )}
                  Submit Workload
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Recovery Timeline */}
      <div className="card p-6">
        <h2 className="text-lg font-semibold text-surface-900 dark:text-white mb-4 flex items-center gap-2">
          <AlertTriangle className="w-5 h-5" />
          Recovery Timeline
        </h2>
        <p className="text-sm text-surface-500 mb-4">
          Runtime failures, recovery actions, and outcomes across the cluster.
        </p>
        <div className="space-y-3">
          {recoveryEvents.length === 0 ? (
            <div className="text-center py-8 text-surface-500">
              <Monitor className="w-12 h-12 mx-auto text-surface-400 mb-4" />
              <p>No recovery events recorded</p>
              <p className="text-xs text-surface-400 mt-2">
                Recovery events appear when tasks fail and are recovered via
                circuit breakers, worker failover, or runtime failover.
              </p>
            </div>
          ) : (
            <div className="space-y-4">
              {recoveryEvents.map((event) => (
                <div key={event.taskId} className="border-l-2 border-l-blue-500 pl-4 py-2 bg-surface-50 dark:bg-surface-800/50 rounded-r-lg">
                  <div className="flex items-center justify-between text-sm mb-1">
                    <span className="font-medium text-surface-900 dark:text-white">
                      {event.taskId}
                    </span>
                    <span
                      className={cn(
                        'badge text-xs px-2 py-1',
                        event.outcome === 'recovered'
                          ? 'badge-success'
                          : 'badge-destructive'
                      )}
                    >
                      {event.outcome === 'recovered' ? 'Recovered' : 'Failed'}
                    </span>
                  </div>
                  <div className="flex items-center gap-2 text-xs text-surface-600 dark:text-surface-400 mb-1">
                    <span className="font-mono">{event.runtimeId}</span>
                    <span className="font-mono">{event.workerId}</span>
                    <span className="font-mono">{event.failureCategory}</span>
                    <span className="font-mono">{event.recoveryLevel}</span>
                    <span>{event.recoveryAction}</span>
                  </div>
                  <div className="text-xs text-surface-500 font-mono">
                    {event.timestamp}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

// Helper function to get workload-specific configuration fields
function getWorkloadConfigFields(runtimeId: string, workloadType: string): Array<{
  key: string
  label: string
  type: 'text' | 'number' | 'select' | 'textarea'
  required: boolean
  default?: any
  options?: string[]
  min?: number
  max?: number
  step?: number
  placeholder?: string
  help?: string
}> {
  const commonFields = [
    {
      key: 'priority',
      label: 'Priority (0-10)',
      type: 'number' as const,
      required: false,
      default: 5,
      min: 0,
      max: 10,
      help: 'Job priority from 0 (lowest) to 10 (highest)'
    },
    {
      key: 'shareWeight',
      label: 'Share Weight (1-10)',
      type: 'number' as const,
      required: false,
      default: 5,
      min: 1,
      max: 10,
      help: 'Fair-share weight for scheduling'
    }
  ]

  switch (runtimeId) {
    case 'com.neuron.blender':
      if (workloadType === 'blender_render') {
        return [
          ...commonFields,
          { key: 'scene_file', label: 'Scene File (.blend)', type: 'text' as const, required: true, placeholder: '/path/to/scene.blend', help: 'Path to the Blender scene file' },
          { key: 'frame_start', label: 'Start Frame', type: 'number' as const, required: false, default: 1, min: 1 },
          { key: 'frame_end', label: 'End Frame', type: 'number' as const, required: false, default: 100, min: 1 },
          { key: 'frame_step', label: 'Frame Step', type: 'number' as const, required: false, default: 1, min: 1 },
          { key: 'render_engine', label: 'Render Engine', type: 'select' as const, required: false, default: 'CYCLES', options: ['CYCLES', 'EEVEE', 'WORKBENCH'] },
          { key: 'device_type', label: 'Device Type', type: 'select' as const, required: false, default: 'CPU', options: ['CPU', 'CUDA', 'OPTIX', 'HIP', 'METAL'] },
          { key: 'resolution_x', label: 'Resolution X', type: 'number' as const, required: false, default: 1920, min: 1 },
          { key: 'resolution_y', label: 'Resolution Y', type: 'number' as const, required: false, default: 1080, min: 1 },
          { key: 'output_format', label: 'Output Format', type: 'select' as const, required: false, default: 'PNG', options: ['PNG', 'JPEG', 'OPENEXR', 'TIFF'] },
        ]
      }
      break

    case 'com.neuron.ffmpeg':
      if (workloadType === 'ffmpeg_transcode') {
        return [
          ...commonFields,
          { key: 'input_file', label: 'Input File', type: 'text' as const, required: true, placeholder: '/path/to/input.mp4' },
          { key: 'output_file', label: 'Output File', type: 'text' as const, required: true, placeholder: '/path/to/output.mp4' },
          { key: 'video_codec', label: 'Video Codec', type: 'select' as const, required: false, default: 'libx264', options: ['libx264', 'libx265', 'libvpx-vp9', 'libaom-av1', 'h264_nvenc', 'hevc_nvenc'] },
          { key: 'audio_codec', label: 'Audio Codec', type: 'select' as const, required: false, default: 'aac', options: ['aac', 'mp3', 'opus', 'flac', 'copy'] },
          { key: 'resolution', label: 'Resolution (e.g., 1920x1080)', type: 'text' as const, required: false, placeholder: '1920x1080' },
          { key: 'bitrate', label: 'Video Bitrate (e.g., 5M)', type: 'text' as const, required: false, placeholder: '5M' },
          { key: 'framerate', label: 'Frame Rate', type: 'text' as const, required: false, placeholder: '30' },
          { key: 'preset', label: 'Preset', type: 'select' as const, required: false, default: 'medium', options: ['ultrafast', 'superfast', 'veryfast', 'faster', 'fast', 'medium', 'slow', 'slower', 'veryslow'] },
        ]
      }
      if (workloadType === 'ffmpeg_video_segment') {
        return [
          ...commonFields,
          { key: 'input_file', label: 'Input File', type: 'text' as const, required: true, placeholder: '/path/to/input.mp4' },
          { key: 'output_dir', label: 'Output Directory', type: 'text' as const, required: true, placeholder: '/path/to/output' },
          { key: 'segment_duration', label: 'Segment Duration (seconds)', type: 'number' as const, required: false, default: 60, min: 1 },
          { key: 'video_codec', label: 'Video Codec', type: 'select' as const, required: false, default: 'libx264', options: ['libx264', 'libx265', 'copy'] },
          { key: 'audio_codec', label: 'Audio Codec', type: 'select' as const, required: false, default: 'aac', options: ['aac', 'copy'] },
        ]
      }
      if (workloadType === 'ffmpeg_audio_process') {
        return [
          ...commonFields,
          { key: 'input_file', label: 'Input File', type: 'text' as const, required: true, placeholder: '/path/to/input.wav' },
          { key: 'output_file', label: 'Output File', type: 'text' as const, required: true, placeholder: '/path/to/output.mp3' },
          { key: 'audio_codec', label: 'Audio Codec', type: 'select' as const, required: false, default: 'aac', options: ['aac', 'mp3', 'opus', 'flac', 'libmp3lame'] },
          { key: 'bitrate', label: 'Audio Bitrate (e.g., 128k)', type: 'text' as const, required: false, placeholder: '128k' },
          { key: 'sample_rate', label: 'Sample Rate', type: 'select' as const, required: false, default: '44100', options: ['44100', '48000', '96000', '192000'] },
          { key: 'channels', label: 'Channels', type: 'select' as const, required: false, default: '2', options: ['1', '2', '6'] },
        ]
      }
      if (workloadType === 'ffmpeg_probe') {
        return [
          ...commonFields,
          { key: 'input_file', label: 'Input File', type: 'text' as const, required: true, placeholder: '/path/to/media.mp4' },
        ]
      }
      break

    case 'com.neuron.python':
      if (workloadType === 'python_script') {
        return [
          ...commonFields,
          { key: 'script_file', label: 'Python Script', type: 'text' as const, required: true, placeholder: '/path/to/script.py' },
          { key: 'args', label: 'Script Arguments', type: 'textarea' as const, required: false, placeholder: '--input data.csv --output results.json', help: 'One argument per line' },
          { key: 'requirements_file', label: 'Requirements File', type: 'text' as const, required: false, placeholder: '/path/to/requirements.txt', help: 'Optional requirements.txt for virtual environment' },
          { key: 'min_python_version', label: 'Min Python Version', type: 'text' as const, required: false, placeholder: '3.10' },
          { key: 'virtual_env', label: 'Use Virtual Environment', type: 'select' as const, required: false, default: 'true', options: ['true', 'false'] },
        ]
      }
      if (workloadType === 'python_batch') {
        return [
          ...commonFields,
          { key: 'script_file', label: 'Python Script', type: 'text' as const, required: true, placeholder: '/path/to/script.py' },
          { key: 'input_files', label: 'Input Files (comma separated)', type: 'textarea' as const, required: true, placeholder: '/data/file1.csv,/data/file2.csv', help: 'One file per line' },
          { key: 'arg_template', label: 'Argument Template', type: 'text' as const, required: false, placeholder: '--input {input} --output {input}.out', help: 'Use {input} placeholder for each input file' },
          { key: 'requirements_file', label: 'Requirements File', type: 'text' as const, required: false, placeholder: '/path/to/requirements.txt' },
        ]
      }
      if (workloadType === 'python_ai_inference') {
        return [
          ...commonFields,
          { key: 'model_file', label: 'Model File', type: 'text' as const, required: true, placeholder: '/path/to/model.onnx' },
          { key: 'input_file', label: 'Input Data File', type: 'text' as const, required: true, placeholder: '/path/to/input.npy' },
          { key: 'output_file', label: 'Output File', type: 'text' as const, required: false, placeholder: '/path/to/output.npy' },
          { key: 'framework', label: 'Framework', type: 'select' as const, required: false, default: 'auto', options: ['auto', 'pytorch', 'tensorflow', 'onnxruntime', 'sklearn'] },
          { key: 'device', label: 'Device', type: 'select' as const, required: false, default: 'cpu', options: ['cpu', 'cuda', 'mps'] },
          { key: 'batch_size', label: 'Batch Size', type: 'number' as const, required: false, default: 1, min: 1 },
          { key: 'requirements_file', label: 'Requirements File', type: 'text' as const, required: false, placeholder: '/path/to/requirements.txt' },
        ]
      }
      if (workloadType === 'python_ml_train') {
        return [
          ...commonFields,
          { key: 'script_file', label: 'Training Script', type: 'text' as const, required: true, placeholder: '/path/to/train.py' },
          { key: 'train_data_file', label: 'Training Data', type: 'text' as const, required: false, placeholder: '/path/to/train.csv' },
          { key: 'val_data_file', label: 'Validation Data', type: 'text' as const, required: false, placeholder: '/path/to/val.csv' },
          { key: 'model_output_file', label: 'Model Output', type: 'text' as const, required: false, placeholder: '/path/to/model.pth' },
          { key: 'framework', label: 'Framework', type: 'select' as const, required: false, default: 'auto', options: ['auto', 'pytorch', 'tensorflow', 'sklearn'] },
          { key: 'device', label: 'Device', type: 'select' as const, required: false, default: 'cpu', options: ['cpu', 'cuda', 'mps'] },
          { key: 'epochs', label: 'Epochs', type: 'number' as const, required: false, default: 10, min: 1 },
          { key: 'batch_size', label: 'Batch Size', type: 'number' as const, required: false, default: 32, min: 1 },
          { key: 'learning_rate', label: 'Learning Rate', type: 'number' as const, required: false, default: 0.001, step: 0.0001 },
        ]
      }
      if (workloadType === 'python_data_processing') {
        return [
          ...commonFields,
          { key: 'script_file', label: 'Processing Script', type: 'text' as const, required: true, placeholder: '/path/to/process.py' },
          { key: 'input_files', label: 'Input Files (comma separated)', type: 'textarea' as const, required: false, placeholder: '/data/file1.csv,/data/file2.csv' },
          { key: 'output_file', label: 'Output File', type: 'text' as const, required: false, placeholder: '/path/to/output.csv' },
          { key: 'requirements_file', label: 'Requirements File', type: 'text' as const, required: false, placeholder: '/path/to/requirements.txt' },
        ]
      }
      break
  }

  return commonFields
}

export default Runtimes
