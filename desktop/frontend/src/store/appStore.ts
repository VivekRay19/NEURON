import { create } from 'zustand'
import { persist } from 'zustand/middleware'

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
  GetJob: (jobID: string) => Promise<{data: any, found: boolean}>
  GetJobTasks: (jobID: string) => Promise<any[]>
  SubmitJob: (jobType: string, config: any, taskBatchSize: number) => Promise<string>
  CancelJob: (jobID: string) => Promise<string>
  GetAdapters: () => Promise<any[]>
  GetSecurityStatus: () => Promise<any>
  GetAuditEvents: (limit: number) => Promise<any[]>
  GetActivity: (limit: number) => Promise<any[]>
  StartCoordinator: (config: any) => Promise<any>
  StopCoordinator: () => Promise<string>
  StartHostWorker: () => Promise<any>
  StopHostWorker: () => Promise<string>
  GetSettings: () => Promise<any>
  SaveSettings: (settings: any) => Promise<string>
  CheckForUpdates: () => Promise<any>
  GetDiscoveredCoordinators: () => Promise<any[]>
  JoinCluster: (address: string, pairingCode: string) => Promise<string>
  CreateCluster: (name: string) => Promise<string>
  GetDataDir: () => Promise<string>
  GetConfigPath: () => Promise<string>
  GetRuntimeDir: () => Promise<string>
  GetVersion: () => Promise<string>
  GetPlatform: () => Promise<string>
}

const mockAsyncMethod = async <T,>(_name: string): Promise<T> => {
  console.warn('Mock backend method called - implement Wails binding')
  return undefined as unknown as T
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

      // Mock async backend methods - these will be replaced by Wails bindings
      GetApplicationStatus: () => mockAsyncMethod('GetApplicationStatus'),
      GetClusterStatus: () => mockAsyncMethod('GetClusterStatus'),
      GetWorkers: () => mockAsyncMethod('GetWorkers'),
      GetJobs: () => mockAsyncMethod('GetJobs'),
      GetJob: (jobID: string) => mockAsyncMethod(`GetJob:${jobID}`),
      GetJobTasks: (jobID: string) => mockAsyncMethod(`GetJobTasks:${jobID}`),
      SubmitJob: (jobType: string, _config: any, _taskBatchSize: number) => mockAsyncMethod(`SubmitJob:${jobType}`),
      CancelJob: (jobID: string) => mockAsyncMethod(`CancelJob:${jobID}`),
      GetAdapters: () => mockAsyncMethod('GetAdapters'),
      GetSecurityStatus: () => mockAsyncMethod('GetSecurityStatus'),
      GetAuditEvents: (limit: number) => mockAsyncMethod(`GetAuditEvents:${limit}`),
      GetActivity: (limit: number) => mockAsyncMethod(`GetActivity:${limit}`),
      StartCoordinator: (_config: any) => mockAsyncMethod('StartCoordinator'),
      StopCoordinator: () => mockAsyncMethod('StopCoordinator'),
      StartHostWorker: () => mockAsyncMethod('StartHostWorker'),
      StopHostWorker: () => mockAsyncMethod('StopHostWorker'),
      GetSettings: () => mockAsyncMethod('GetSettings'),
      SaveSettings: (_settings: any) => mockAsyncMethod('SaveSettings'),
      CheckForUpdates: () => mockAsyncMethod('CheckForUpdates'),
      GetDiscoveredCoordinators: () => mockAsyncMethod('GetDiscoveredCoordinators'),
      JoinCluster: (address: string, _pairingCode: string) => mockAsyncMethod(`JoinCluster:${address}`),
      CreateCluster: (name: string) => mockAsyncMethod(`CreateCluster:${name}`),
      GetDataDir: () => mockAsyncMethod('GetDataDir'),
      GetConfigPath: () => mockAsyncMethod('GetConfigPath'),
      GetRuntimeDir: () => mockAsyncMethod('GetRuntimeDir'),
      GetVersion: () => mockAsyncMethod('GetVersion'),
      GetPlatform: () => mockAsyncMethod('GetPlatform'),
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