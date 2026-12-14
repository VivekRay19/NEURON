import { useEffect, useState } from 'react'
import {
  Loader2,
  Zap,
  Cpu,
  MemoryStick,
  AlertTriangle,
  CheckCircle,
  HelpCircle,
  Layers,
  BarChart2,
  TrendingUp,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import {
  getPotentialLabel,
} from '../lib/workloadUtils'

export function WorkloadIntelligence() {
  const {
    GetWorkloadCompatibility,
    GetDecompositionPlan,
    GetOffloadBenefitEstimate,
    GetCompatibleWorkers,
    GetDiscoveredApplications,
  } = useAppStore()

  const [applications, setApplications] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [selectedApp, setSelectedApp] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [activeTab, setActiveTab] = useState<'compatibility' | 'decomposition' | 'benefits' | 'readiness'>('compatibility')

  useEffect(() => {
    loadApplications()
  }, [])

  useEffect(() => {
    if (selectedApp) {
      loadCompatibilityData(selectedApp)
    }
  }, [selectedApp])

  const loadApplications = async () => {
    try {
      const apps = await GetDiscoveredApplications()
      if (apps && apps.length > 0) {
        setApplications(apps)
        const firstPotential = apps.find(a => a.workloadPotential === 'ready' || a.workloadPotential === 'potential')
        if (firstPotential) {
          setSelectedApp(firstPotential.id)
        } else if (apps.length > 0) {
          setSelectedApp(apps[0].id)
        }
      }
    } catch (err) {
      console.error('Failed to load applications:', err)
      setError('Failed to load applications')
    } finally {
      setLoading(false)
    }
  }

  const loadCompatibilityData = async (appId: string) => {
    setError(null)
    try {
      await Promise.all([
        GetWorkloadCompatibility(appId),
        GetDecompositionPlan(appId),
        GetOffloadBenefitEstimate(appId),
        GetCompatibleWorkers(appId),
      ])
    } catch (err) {
      console.error('Failed to load compatibility data:', err)
      setError('Failed to load compatibility data')
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  const selectedApplication = applications.find(a => a.id === selectedApp)

  return (
    <div className="space-y-6 animate-in">
      <div className="flex items-center justify-between flex-wrap gap-4">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Workload Intelligence</h1>
          <p className="text-surface-500 mt-1">
            Analyze application compatibility, decomposition strategies, and offloading benefits
          </p>
        </div>
        <div className="flex items-center gap-2">
          <select
            value={selectedApp || ''}
            onChange={(e) => setSelectedApp(e.target.value || null)}
            className="px-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
          >
            <option value="">Select Application</option>
            {applications.map(app => (
              <option key={app.id} value={app.id}>
                {app.displayName || app.name} ({getPotentialLabel(app.workloadPotential)})
              </option>
            ))}
          </select>
        </div>
      </div>

      {error && (
        <div className="flex items-center gap-2 px-4 py-3 bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-300 rounded-lg">
          <AlertTriangle className="w-5 h-5" />
          {error}
        </div>
      )}

      {selectedApplication && (
        <div className="card p-6">
          <div className="flex items-center gap-4">
            <div className="p-4 rounded-xl flex-shrink-0 bg-surface-100 dark:bg-surface-800">
              <Zap className="w-8 h-8 text-yellow-600" />
            </div>
            <div className="flex-1 min-w-0">
              <h3 className="font-semibold text-surface-900 dark:text-white truncate">
                {selectedApplication.displayName || selectedApplication.name}
              </h3>
              <p className="text-sm text-surface-500 font-mono truncate mt-1">{selectedApplication.executablePath}</p>
              <div className="flex items-center gap-4 mt-2 text-sm text-surface-500">
                <span className="flex items-center gap-1">
                  <Cpu className="w-3.5 h-3.5" />
                  {selectedApplication.cpuPercent?.toFixed(1) || '0'}% CPU
                </span>
                <span className="flex items-center gap-1">
                  <MemoryStick className="w-3.5 h-3.5" />
                  {selectedApplication.memoryPercent?.toFixed(1) || '0'}% RAM
                </span>
                <span className="flex items-center gap-1">
                  {selectedApplication.processCount} process{selectedApplication.processCount !== 1 ? 'es' : ''}
                </span>
              </div>
            </div>
          </div>
          </div>
        )}

      <div className="card">
        <div className="border-b border-surface-200 dark:border-surface-700">
          <nav className="flex gap-1 px-4" role="tablist">
            {[
              { id: 'compatibility', label: 'Compatibility', icon: CheckCircle },
              { id: 'decomposition', label: 'Decomposition', icon: Layers },
              { id: 'benefits', label: 'Benefit Estimate', icon: BarChart2 },
              { id: 'readiness', label: 'Execution Readiness', icon: TrendingUp },
            ].map(tab => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id as any)}
                role="tab"
                aria-selected={activeTab === tab.id}
                className="flex items-center gap-2 px-4 py-3 text-sm font-medium rounded-t-lg transition-colors border-b-2 -mb-px border-transparent text-surface-500 hover:text-surface-700 dark:hover:text-surface-300"
              >
                <tab.icon className="w-4 h-4" />
                {tab.label}
              </button>
            ))}
          </nav>
        </div>

        <div className="p-6">
          <div className="text-center py-12 text-surface-500">
            <HelpCircle className="w-12 h-12 mx-auto mb-4" />
            <p>Select a tab to view {activeTab} analysis</p>
          </div>
        </div>
      </div>
    </div>
  )
}

export default WorkloadIntelligence