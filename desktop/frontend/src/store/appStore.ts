import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import * as wails from '../../wailsjs/go/desktop/App'

// Discovery types
export interface DiscoveredProcess {
  pid: number
  name: string
  exePath: string
  cmdLine: string
  ppid: number
  cpuPercent: number
  memoryPercent: number
  createTime: number
  status: string
  username: string
  priority: number
  numThreads: number
}

export interface AdapterMatch {
  adapterId: string
  adapterName: string
  adapterVersion: string
  trusted: boolean
  compatible: boolean
  requiredCaps: string[]
  availableCaps: string[]
  matchConfidence: number
  matchReason: string
}

export type WorkloadPotential = 'not_supported' | 'potential' | 'ready' | 'active' | 'unknown'

export interface DiscoveredApplication {
  id: string
  name: string
  displayName: string
  category: string
  executablePath: string
  categoryLabel: string
  workloadPotential: WorkloadPotential
  adapterMatch: AdapterMatch | null
  processCount: number
  cpuPercent: number
  memoryPercent: number
  lastSeen: string
  assessment?: {
    workloadPotential: WorkloadPotential
    confidence: number
    recommendedAdapters: AdapterInfo[]
    resourceEstimate: ResourceEstimate
    offloadBenefits: OffloadBenefits
    constraints: string[]
    assessedAt: string
  }
}

export interface AdapterInfo {
  id: string
  name: string
  version: string
  description: string
  publisher: string
  enabled: boolean
  supportsDiscovery: boolean
  supportsAggregation: boolean
  supportsCheckpointing: boolean
  supportedWorkloadTypes: string[]
  requiredCapabilities: string[]
  trusted: boolean
}

export interface ResourceEstimate {
  estimatedCpuPercent: number
  estimatedMemoryMB: number
  estimatedGpuMemoryMB: number
  estimatedDiskMB: number
  estimatedNetworkMBps: number
  estimatedDurationSec: number
  parallelizability: number
  checkpointable: boolean
  preferredWorkerCount: number
}

export interface OffloadBenefits {
  estimatedSpeedup: number
  estimatedTimeSavedSec: number
  localResourceFreed: string
  costEstimate: number
  confidence: number
}

export interface DiscoveryStatus {
  started: boolean
  started_at: string
  uptime: string
  config: any
  process_discovery: any
  app_registry: any
  workload_intelligence: any
}

export interface AppState {
  isInitialized: boolean
  isFirstRun: boolean
  currentView: string
  sidebarCollapsed: boolean
  theme: 'light' | 'dark' | 'system'
  notifications: Notification[]
  clusterStatus: ClusterStatus | null
  workers: Worker[]
  jobs: Job[]
  adapters: Adapter[]
  securityStatus: SecurityStatus | null
  settings: AppSettings
  notificationsEnabled: boolean
  unreadNotifications: number
  config: AppConfig | null
  // Discovery
  discoveredApplications: DiscoveredApplication[]
  discoveryStatus: DiscoveryStatus | null
  offloadRecommendations: DiscoveredApplication[]
  discoveryLoading: boolean
  discoveryError: string | null
  // M17: Workload Intelligence
  workloadCompatibility: any | null
  decompositionPlan: any | null
  benefitEstimate: any | null
  clusterCapacity: any | null
  compatibleWorkers: any[]
}

export interface Notification {
  id: string
  type: 'info' | 'success' | 'warning' | 'error'
  title: string
  message: string
  timestamp: number
  read: boolean
  action?: {
    label: string
    handler: () => void
  }
}

export interface ClusterStatus {
  clusterName: string
  coordinatorState: string
  onlineWorkers: number
  offlineWorkers: number
  totalSlots: number
  availableSlots: number
  activeJobs: number
  completedJobs: number
  failedJobs: number
}

export interface Worker {
  workerId: string
  hostname: string
  cpuCores: number
  maxConcurrentTasks: number
  status: 'ONLINE' | 'SUSPECT' | 'OFFLINE'
  lastHeartbeat: number
  availableSlots: number
  activeTasks: number
  cpuUtilization: number
  memoryUtilization: number
  registeredAt: number
  isHostWorker: boolean
}

export interface Job {
  jobId: string
  jobType: string
  status: string
  priority: number
  totalTasks: number
  completedTasks: number
  failedTasks: number
  createdAt: number
  completedAt?: number
}

export interface Adapter {
  id: string
  name: string
  version: string
  description: string
  publisher: string
  enabled: boolean
  supportsDiscovery: boolean
  supportsAggregation: boolean
  supportsCheckpointing: boolean
  supportedWorkloadTypes: string[]
  requiredCapabilities: string[]
  registeredAt: number
}

export interface SecurityStatus {
  tls: {
    enabled: boolean
    mtls: boolean
    devMode: boolean
  }
  workers: Array<{
    workerId: string
    status: string
    certVerified: boolean
  }>
  adapters: Array<{
    id: string
    version: string
    trusted: boolean
    permissions: string[]
  }>
  auditEnabled: boolean
}

export interface AppSettings {
  theme: 'light' | 'dark' | 'system'
  startMinimized: boolean
  autoStart: boolean
  closeToTray: boolean
  notifications: boolean
  checkUpdates: boolean
  updateChannel: string
  hostWorkerEnabled: boolean
  hostWorkerSlots: number
  hostWorkerTaskTypes: string
  hostWorkerCpuPercent: number
  requireMtls: boolean
  insecureDevMode: boolean
}

export interface AppConfig {
  DataDir: string
}

interface AppStore extends AppState {
  initialize: () => Promise<void>
  setCurrentView: (view: string) => void
  toggleSidebar: () => void
  setTheme: (theme: 'light' | 'dark' | 'system') => void
  addNotification: (notification: Omit<Notification, 'id' | 'timestamp' | 'read'>) => void
  markNotificationRead: (id: string) => void
  clearNotifications: () => void
  setClusterStatus: (status: ClusterStatus) => void
  setWorkers: (workers: Worker[]) => void
  setJobs: (jobs: Job[]) => void
  setAdapters: (adapters: Adapter[]) => void
  setSecurityStatus: (status: SecurityStatus) => void
  updateSettings: (settings: Partial<AppSettings>) => void
  setSidebarCollapsed: (collapsed: boolean) => void
  // Async backend methods
  GetApplicationStatus: () => Promise<any>
  GetClusterStatus: () => Promise<any>
  GetWorkers: () => Promise<any[]>
  GetJobs: () => Promise<any[]>
  GetJob: (jobID: string) => Promise<any> // Returns JobDTO | boolean
  GetJobTasks: (jobID: string) => Promise<any[]>
  SubmitJob: (jobType: string, config: any, taskBatchSize: number) => Promise<string>
  CancelJob: (jobID: string) => Promise<void>
  GetAdapters: () => Promise<any[]>
  GetSecurityStatus: () => Promise<any>
  GetAuditEvents: (limit: number) => Promise<any[]>
  GetActivity: (limit: number) => Promise<any[]>
  StartCoordinator: (config: any) => Promise<any>
  StopCoordinator: () => Promise<void>
  StartHostWorker: () => Promise<any>
  StopHostWorker: () => Promise<void>
  GetSettings: () => Promise<any>
  SaveSettings: (settings: any) => Promise<void>
  CheckForUpdates: () => Promise<any>
  GetDiscoveredCoordinators: () => Promise<any[]>
  JoinCluster: (address: string, pairingCode: string) => Promise<void>
  CreateCluster: (name: string) => Promise<void>
  GetDataDir: () => Promise<any> // Returns StringResponse
  GetConfigPath: () => Promise<any> // Returns StringResponse
  GetRuntimeDir: () => Promise<any> // Returns StringResponse
  GetVersion: () => Promise<any> // Returns VersionInfoDTO
  GetPlatform: () => Promise<any> // Returns StringResponse
  // Discovery methods
  GetDiscoveredApplications: () => Promise<any[]>
  GetApplicationDetail: (exePath: string) => Promise<any>
  GetDiscoveryStatus: () => Promise<any>
  StartDiscovery: () => Promise<void>
  StopDiscovery: () => Promise<void>
  GetOffloadRecommendations: () => Promise<any[]>
  // M17: Workload Intelligence methods
  GetWorkloadCompatibility: (appID: string) => Promise<any>
  GetDecompositionPlan: (appID: string) => Promise<any>
  GetOffloadBenefitEstimate: (appID: string) => Promise<any>
  GetClusterCapacity: () => Promise<any>
  GetCompatibleWorkers: (appID: string) => Promise<any[]>
  setDiscoveredApplications: (apps: DiscoveredApplication[]) => void
  setDiscoveryStatus: (status: DiscoveryStatus) => void
  setOffloadRecommendations: (recs: DiscoveredApplication[]) => void
  setDiscoveryLoading: (loading: boolean) => void
  setDiscoveryError: (error: string | null) => void
  setWorkloadCompatibility: (compat: any) => void
  setDecompositionPlan: (plan: any) => void
  setBenefitEstimate: (estimate: any) => void
  setClusterCapacity: (capacity: any) => void
  setCompatibleWorkers: (workers: any[]) => void
}

export const useAppStore = create<AppStore>()(
  persist(
    (set: (partial: AppStore | Partial<AppStore> | ((state: AppStore) => AppStore | Partial<AppStore>)) => void, get: () => AppStore) => ({
      isInitialized: false,
      isFirstRun: true,
      currentView: 'overview',
      sidebarCollapsed: false,
      theme: 'system',
      notifications: [],
      clusterStatus: null,
      workers: [],
      jobs: [],
      adapters: [],
      securityStatus: null,
      settings: {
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
      },
      config: null,
      notificationsEnabled: true,
      unreadNotifications: 0,
      // Discovery state
      discoveredApplications: [],
      discoveryStatus: null,
      offloadRecommendations: [],
      discoveryLoading: false,
      discoveryError: null,
      // M17: Workload Intelligence
      workloadCompatibility: null,
      decompositionPlan: null,
      benefitEstimate: null,
      clusterCapacity: null,
      compatibleWorkers: [],

      initialize: async () => {
        try {
          set({ isInitialized: true })
        } catch (error) {
          console.error('Failed to initialize:', error)
          set({ isInitialized: true })
        }
      },

      setCurrentView: (view: string) => set({ currentView: view }),

      toggleSidebar: () => set((state: AppStore) => ({ sidebarCollapsed: !state.sidebarCollapsed })),

      setTheme: (theme: 'light' | 'dark' | 'system') => {
        set({ theme })
        document.documentElement.classList.remove('light', 'dark')
        if (theme === 'dark' || (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
          document.documentElement.classList.add('dark')
        } else {
          document.documentElement.classList.add('light')
        }
      },

      addNotification: (notification: Omit<Notification, 'id' | 'timestamp' | 'read'>) => {
        const id = crypto.randomUUID()
        const newNotification: Notification = {
          ...notification,
          id,
          timestamp: Date.now(),
          read: false,
        }
        set((state: AppStore) => ({
          notifications: [newNotification, ...state.notifications].slice(0, 50),
          unreadNotifications: state.unreadNotifications + 1,
        }))

        if (get().notificationsEnabled && window.runtime) {
        }
      },

      markNotificationRead: (id: string) => {
        set((state: AppStore) => ({
          notifications: state.notifications.map((n: Notification) =>
            n.id === id ? { ...n, read: true } : n
          ),
          unreadNotifications: Math.max(0, state.unreadNotifications - 1),
        }))
      },

      clearNotifications: () => set({ notifications: [], unreadNotifications: 0 }),

      setClusterStatus: (status: ClusterStatus) => set({ clusterStatus: status }),

      setWorkers: (workers: Worker[]) => set({ workers }),

      setJobs: (jobs: Job[]) => set({ jobs }),

      setAdapters: (adapters: Adapter[]) => set({ adapters }),

      setSecurityStatus: (status: SecurityStatus) => set({ securityStatus: status }),

      updateSettings: (settings: Partial<AppSettings>) => {
        set((state: AppStore) => ({
          settings: { ...state.settings, ...settings },
        }))
      },

      setSidebarCollapsed: (collapsed: boolean) => set({ sidebarCollapsed: collapsed }),

      // Discovery actions
      setDiscoveredApplications: (apps: DiscoveredApplication[]) => set({ discoveredApplications: apps }),
      setDiscoveryStatus: (status: DiscoveryStatus) => set({ discoveryStatus: status }),
      setOffloadRecommendations: (recs: DiscoveredApplication[]) => set({ offloadRecommendations: recs }),
      setDiscoveryLoading: (loading: boolean) => set({ discoveryLoading: loading }),
      setDiscoveryError: (error: string | null) => set({ discoveryError: error }),

      // Real Wails bindings - replace mock methods
      GetApplicationStatus: () => wails.GetApplicationStatus(),
      GetClusterStatus: () => wails.GetClusterStatus(),
      GetWorkers: () => wails.GetWorkers(),
      GetJobs: () => wails.GetJobs(),
      GetJob: (jobID: string) => wails.GetJob(jobID),
      GetJobTasks: (jobID: string) => wails.GetJobTasks(jobID),
      SubmitJob: (jobType: string, config: any, taskBatchSize: number) => wails.SubmitJob(jobType, config, taskBatchSize),
      CancelJob: (jobID: string) => wails.CancelJob(jobID),
      GetAdapters: () => wails.GetAdapters(),
      GetSecurityStatus: () => wails.GetSecurityStatus(),
      GetAuditEvents: (limit: number) => wails.GetAuditEvents(limit),
      GetActivity: (limit: number) => wails.GetActivity(limit),
      StartCoordinator: (config: any) => wails.StartCoordinator(config),
      StopCoordinator: () => wails.StopCoordinator(),
      StartHostWorker: () => wails.StartHostWorker(),
      StopHostWorker: () => wails.StopHostWorker(),
      GetSettings: () => wails.GetSettings(),
      SaveSettings: (settings: any) => wails.SaveSettings(settings),
      CheckForUpdates: () => wails.CheckForUpdates(),
      GetDiscoveredCoordinators: () => wails.GetDiscoveredCoordinators(),
      JoinCluster: (address: string, pairingCode: string) => wails.JoinCluster(address, pairingCode),
      CreateCluster: (name: string) => wails.CreateCluster(name),
      GetDataDir: () => wails.GetDataDir(),
      GetConfigPath: () => wails.GetConfigPath(),
      GetRuntimeDir: () => wails.GetRuntimeDir(),
      GetVersion: () => wails.GetVersion(),
      GetPlatform: () => wails.GetPlatform(),
      // Discovery methods
      GetDiscoveredApplications: () => wails.GetDiscoveredApplications(),
      GetApplicationDetail: (exePath: string) => wails.GetApplicationDetail(exePath),
      GetDiscoveryStatus: () => wails.GetDiscoveryStatus(),
      StartDiscovery: () => wails.StartDiscovery(),
      StopDiscovery: () => wails.StopDiscovery(),
      GetOffloadRecommendations: () => wails.GetOffloadRecommendations(),
      // M17: Workload Intelligence methods
      GetWorkloadCompatibility: (appID: string) => wails.GetWorkloadCompatibility(appID),
      GetDecompositionPlan: (appID: string) => wails.GetDecompositionPlan(appID),
      GetOffloadBenefitEstimate: (appID: string) => wails.GetOffloadBenefitEstimate(appID),
      GetClusterCapacity: () => wails.GetClusterCapacity(),
      GetCompatibleWorkers: (appID: string) => wails.GetCompatibleWorkers(appID),
      setWorkloadCompatibility: (compat: any) => set({ workloadCompatibility: compat }),
      setDecompositionPlan: (plan: any) => set({ decompositionPlan: plan }),
      setBenefitEstimate: (estimate: any) => set({ benefitEstimate: estimate }),
      setClusterCapacity: (capacity: any) => set({ clusterCapacity: capacity }),
      setCompatibleWorkers: (workers: any[]) => set({ compatibleWorkers: workers }),
    }),
    {
      name: 'nexus-desktop-store',
      partialize: (state: AppStore) => ({
        theme: state.theme,
        sidebarCollapsed: state.sidebarCollapsed,
        settings: state.settings,
        notificationsEnabled: state.notificationsEnabled,
      }),
    }
  )
)