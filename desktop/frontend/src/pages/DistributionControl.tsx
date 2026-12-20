import { useEffect, useMemo, useState } from 'react'
import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  Cpu,
  Gauge,
  Loader2,
  MemoryStick,
  Network,
  RefreshCw,
  Save,
  Server,
  Shield,
  Trash2,
  XCircle,
  Zap,
} from 'lucide-react'
import {
  useAppStore,
  type DistributionDecisionInfo,
  type DistributionMode,
  type DistributionPolicyInfo,
  type HostResourceProtectionInfo,
  type ResourceAllocationInfo,
} from '../store/appStore'
import { cn } from '../lib/utils'

const MODE_OPTIONS: Array<{ value: DistributionMode; label: string; description: string }> = [
  {
    value: 'manual',
    label: 'Manual',
    description: 'NEURON evaluates policies and surfaces recommendations, but never acts without an explicit approval.',
  },
  {
    value: 'automatic',
    label: 'Automatic',
    description: 'Eligible workloads and rebalance plans are executed automatically when safety checks pass.',
  },
  {
    value: 'hybrid',
    label: 'Hybrid',
    description: 'Safe actions run automatically; plans flagged as requiring approval wait for you.',
  },
]

const DEFAULT_ALLOCATION: ResourceAllocationInfo = {
  cpu_percent: 50,
  memory_mb: 4096,
  disk_mb: 10240,
  gpu_count: 0,
  max_concurrent_tasks: 2,
}

function newPolicy(applicationID: string): DistributionPolicyInfo {
  return {
    application_id: applicationID,
    mode: 'manual',
    enabled: false,
    require_approval: true,
    allowed_workload_types: [],
    approved_adapter_ids: [],
    min_compatibility_confidence: 0.7,
    min_benefit_threshold: 1.2,
    max_resource_allocation: { ...DEFAULT_ALLOCATION },
    network_constraints: {
      max_latency_ms: 100,
      min_bandwidth_mbps: 10,
      allowed_worker_ids: [],
      excluded_worker_ids: [],
    },
    local_execution_preference: false,
    priority: 0,
    created_at: '',
    updated_at: '',
  }
}

function clonePolicy(policy: DistributionPolicyInfo): DistributionPolicyInfo {
  return JSON.parse(JSON.stringify(policy)) as DistributionPolicyInfo
}

function percent(value: number | undefined): string {
  if (value === undefined || value === null || value < 0) return 'Unavailable'
  return `${value.toFixed(1)}%`
}

function barWidth(value: number | undefined): string {
  if (value === undefined || value === null || value < 0) return '0%'
  return `${Math.min(100, Math.max(0, value))}%`
}

function formatTimestamp(timestamp: number): string {
  if (!timestamp) return 'â€”'
  return new Date(timestamp).toLocaleString()
}

function parseList(value: string): string[] {
  return value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
}

interface SectionProps {
  icon: React.ReactNode
  title: string
  description: string
  children: React.ReactNode
  action?: React.ReactNode
}

function Section({ icon, title, description, children, action }: SectionProps) {
  return (
    <section className="bg-white dark:bg-surface-900 rounded-xl border border-surface-200 dark:border-surface-700 p-5">
      <div className="flex items-start justify-between gap-4 mb-4">
        <div className="flex items-start gap-3">
          <div className="w-9 h-9 rounded-lg bg-primary-50 dark:bg-primary-900/30 text-primary-600 dark:text-primary-300 flex items-center justify-center shrink-0">
            {icon}
          </div>
          <div>
            <h2 className="text-base font-semibold text-surface-900 dark:text-white">{title}</h2>
            <p className="text-sm text-surface-500 dark:text-surface-400 mt-0.5">{description}</p>
          </div>
        </div>
        {action}
      </div>
      {children}
    </section>
  )
}

export function DistributionControl() {
  const {
    distributionMode,
    distributionPolicies,
    hostResourceProtection,
    networkHealth,
    rebalancePlan,
    distributionActivity,
    GetDistributionMode,
    SetDistributionMode,
    GetDistributionPolicies,
    UpdateDistributionPolicy,
    DeleteDistributionPolicy,
    EvaluateDistributionPolicy,
    GetHostResourceProtection,
    UpdateHostResourceProtection,
    GetNetworkHealth,
    GetRebalanceStatus,
    EvaluateRebalance,
    ApproveRebalancePlan,
    CancelRebalancePlan,
    GetDistributionActivity,
    GetDiscoveredApplications,
    GetWorkers,
    setDistributionMode,
    setDistributionPolicies,
    setHostResourceProtection,
    setNetworkHealth,
    setRebalancePlan,
    setDistributionActivity,
  } = useAppStore()

  const [applications, setApplications] = useState<any[]>([])
  const [workers, setWorkers] = useState<any[]>([])
  const [hostForm, setHostForm] = useState<HostResourceProtectionInfo | null>(null)
  const [hostDirty, setHostDirty] = useState(false)
  const [policyDraft, setPolicyDraft] = useState<DistributionPolicyInfo | null>(null)
  const [decision, setDecision] = useState<DistributionDecisionInfo | null>(null)
  const [decisionApp, setDecisionApp] = useState<string>('')
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [savingMode, setSavingMode] = useState<DistributionMode | null>(null)
  const [savingHost, setSavingHost] = useState(false)
  const [busyApp, setBusyApp] = useState<string | null>(null)
  const [rebalanceBusy, setRebalanceBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [lastRefresh, setLastRefresh] = useState<Date | null>(null)

  const policyByApp = useMemo(() => {
    const map = new Map<string, DistributionPolicyInfo>()
    distributionPolicies.forEach((policy) => map.set(policy.application_id, policy))
    return map
  }, [distributionPolicies])

  const rows = useMemo(() => {
    const seen = new Set<string>()
    const result: Array<{ id: string; name: string; running: boolean; policy?: DistributionPolicyInfo }> = []
    applications.forEach((app) => {
      const id = String(app.id || app.executable_path || '')
      if (!id || seen.has(id)) return
      seen.add(id)
      result.push({
        id,
        name: String(app.display_name || app.name || id),
        running: true,
        policy: policyByApp.get(id),
      })
    })
    distributionPolicies.forEach((policy) => {
      if (seen.has(policy.application_id)) return
      seen.add(policy.application_id)
      result.push({ id: policy.application_id, name: policy.application_id, running: false, policy })
    })
    return result.sort((a, b) => a.name.localeCompare(b.name))
  }, [applications, distributionPolicies, policyByApp])

  const loadCore = async () => {
    const failures: string[] = []
    const results = await Promise.allSettled([
      GetDistributionMode(),
      GetDistributionPolicies(),
      GetHostResourceProtection(),
      GetNetworkHealth(),
      GetRebalanceStatus(),
      GetDistributionActivity(),
      GetDiscoveredApplications(),
      GetWorkers(),
    ])

    const [mode, policies, host, network, plan, activity, apps, workerList] = results
    if (mode.status === 'fulfilled') setDistributionMode(mode.value)
    else failures.push('distribution mode')
    if (policies.status === 'fulfilled') setDistributionPolicies(policies.value)
    else failures.push('application policies')
    if (host.status === 'fulfilled') {
      setHostResourceProtection(host.value)
      if (!hostDirty) setHostForm(host.value)
    } else failures.push('host protection')
    if (network.status === 'fulfilled') setNetworkHealth(network.value)
    else failures.push('network health')
    if (plan.status === 'fulfilled') setRebalancePlan(plan.value)
    else failures.push('rebalance status')
    if (activity.status === 'fulfilled') setDistributionActivity(activity.value)
    else failures.push('distribution activity')
    if (apps.status === 'fulfilled') setApplications(apps.value || [])
    else failures.push('discovered applications')
    if (workerList.status === 'fulfilled') setWorkers(workerList.value || [])
    else failures.push('workers')

    setLastRefresh(new Date())
    if (failures.length > 0) {
      setError(`Some distribution data could not be loaded: ${failures.join(', ')}.`)
    }
  }

  const refreshLive = async () => {
    const results = await Promise.allSettled([
      GetHostResourceProtection(),
      GetNetworkHealth(),
      GetRebalanceStatus(),
      GetDistributionActivity(),
      GetWorkers(),
    ])
    const [host, network, plan, activity, workerList] = results
    if (host.status === 'fulfilled') {
      setHostResourceProtection(host.value)
      if (!hostDirty) setHostForm(host.value)
    }
    if (network.status === 'fulfilled') setNetworkHealth(network.value)
    if (plan.status === 'fulfilled') setRebalancePlan(plan.value)
    if (activity.status === 'fulfilled') setDistributionActivity(activity.value)
    if (workerList.status === 'fulfilled') setWorkers(workerList.value || [])
    setLastRefresh(new Date())
  }

  useEffect(() => {
    let cancelled = false
    const initialize = async () => {
      setLoading(true)
      try {
        await loadCore()
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    initialize()

    const interval = window.setInterval(() => {
      if (!cancelled) {
        refreshLive().catch((err) => console.error('Failed to refresh distribution data:', err))
      }
    }, 15000)

    return () => {
      cancelled = true
      window.clearInterval(interval)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleModeChange = async (mode: DistributionMode) => {
    setSavingMode(mode)
    setError(null)
    setNotice(null)
    try {
      await SetDistributionMode(mode)
      setDistributionMode(mode)
      setNotice(`Global distribution mode changed to ${mode}.`)
    } catch (err) {
      setError(`Failed to change distribution mode: ${String(err)}`)
    } finally {
      setSavingMode(null)
    }
  }

  const handleConfigure = (row: { id: string; policy?: DistributionPolicyInfo }) => {
    setPolicyDraft(row.policy ? clonePolicy(row.policy) : newPolicy(row.id))
    setDecision(null)
    setDecisionApp('')
  }

  const handleSavePolicy = async () => {
    if (!policyDraft) return
    setBusyApp(policyDraft.application_id)
    setError(null)
    setNotice(null)
    try {
      await UpdateDistributionPolicy(policyDraft)
      const policies = await GetDistributionPolicies()
      setDistributionPolicies(policies)
      setPolicyDraft(null)
      setNotice(`Policy saved for ${policyDraft.application_id}.`)
    } catch (err) {
      setError(`Failed to save policy: ${String(err)}`)
    } finally {
      setBusyApp(null)
    }
  }

  const handleDeletePolicy = async (applicationID: string) => {
    if (!window.confirm(`Delete the distribution policy for ${applicationID}?`)) return
    setBusyApp(applicationID)
    setError(null)
    setNotice(null)
    try {
      await DeleteDistributionPolicy(applicationID)
      const policies = await GetDistributionPolicies()
      setDistributionPolicies(policies)
      if (policyDraft?.application_id === applicationID) setPolicyDraft(null)
      setNotice(`Policy deleted for ${applicationID}.`)
    } catch (err) {
      setError(`Failed to delete policy: ${String(err)}`)
    } finally {
      setBusyApp(null)
    }
  }

  const handleEvaluate = async (applicationID: string) => {
    setBusyApp(applicationID)
    setError(null)
    setNotice(null)
    try {
      const result = await EvaluateDistributionPolicy(applicationID)
      setDecision(result)
      setDecisionApp(applicationID)
    } catch (err) {
      setError(`Failed to evaluate ${applicationID}: ${String(err)}`)
    } finally {
      setBusyApp(null)
    }
  }

  const handleSaveHost = async () => {
    if (!hostForm) return
    setSavingHost(true)
    setError(null)
    setNotice(null)
    try {
      await UpdateHostResourceProtection(hostForm)
      const host = await GetHostResourceProtection()
      setHostResourceProtection(host)
      setHostForm(host)
      setHostDirty(false)
      setNotice('Host resource protection settings saved.')
    } catch (err) {
      setError(`Failed to save host protection: ${String(err)}`)
    } finally {
      setSavingHost(false)
    }
  }

  const handleEvaluateRebalance = async () => {
    setRebalanceBusy(true)
    setError(null)
    setNotice(null)
    try {
      const plan = await EvaluateRebalance()
      setRebalancePlan(plan)
      setNotice(plan ? 'Rebalance evaluation produced a plan.' : 'No rebalance is needed right now.')
    } catch (err) {
      setError(`Rebalance evaluation failed: ${String(err)}`)
    } finally {
      setRebalanceBusy(false)
    }
  }

  const handleApproveRebalance = async () => {
    if (!rebalancePlan) return
    setRebalanceBusy(true)
    setError(null)
    setNotice(null)
    try {
      await ApproveRebalancePlan(rebalancePlan.id)
      setRebalancePlan(null)
      setNotice('Rebalance plan approved and executed.')
      await refreshLive()
    } catch (err) {
      setError(`Failed to execute rebalance plan: ${String(err)}`)
    } finally {
      setRebalanceBusy(false)
    }
  }

  const handleCancelRebalance = async () => {
    if (!rebalancePlan) return
    setRebalanceBusy(true)
    setError(null)
    setNotice(null)
    try {
      await CancelRebalancePlan(rebalancePlan.id)
      setRebalancePlan(null)
      setNotice('Rebalance plan cancelled.')
    } catch (err) {
      setError(`Failed to cancel rebalance plan: ${String(err)}`)
    } finally {
      setRebalanceBusy(false)
    }
  }

  const updateDraft = (patch: Partial<DistributionPolicyInfo>) => {
    setPolicyDraft((current) => (current ? { ...current, ...patch } : current))
  }

  const updateAllocation = (patch: Partial<ResourceAllocationInfo>) => {
    setPolicyDraft((current) =>
      current
        ? { ...current, max_resource_allocation: { ...current.max_resource_allocation, ...patch } }
        : current
    )
  }

  const updateNetwork = (patch: Partial<DistributionPolicyInfo['network_constraints']>) => {
    setPolicyDraft((current) =>
      current ? { ...current, network_constraints: { ...current.network_constraints, ...patch } } : current
    )
  }

  const updateHostForm = (patch: Partial<HostResourceProtectionInfo>) => {
    setHostDirty(true)
    setHostForm((current) => (current ? { ...current, ...patch } : current))
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 text-primary-600 animate-spin" />
      </div>
    )
  }

  const host = hostForm || hostResourceProtection
  const onlineWorkers = workers.filter((worker) => String(worker.status || '').toUpperCase() === 'ONLINE')

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-surface-900 dark:text-white">Distribution Control</h1>
          <p className="text-sm text-surface-500 dark:text-surface-400 mt-1">
            Control how NEURON moves eligible workloads, protects this computer, and rebalances the cluster.
          </p>
        </div>
        <div className="flex items-center gap-3">
          {lastRefresh && (
            <span className="text-xs text-surface-400">Updated {lastRefresh.toLocaleTimeString()}</span>
          )}
          <button
            onClick={async () => {
              setRefreshing(true)
              try {
                await refreshLive()
              } finally {
                setRefreshing(false)
              }
            }}
            disabled={refreshing}
            className="inline-flex items-center gap-2 px-3 py-2 rounded-lg border border-surface-200 dark:border-surface-700 text-sm text-surface-700 dark:text-surface-300 hover:bg-surface-50 dark:hover:bg-surface-800 disabled:opacity-50"
          >
            <RefreshCw className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
        </div>
      </div>

      {error && (
        <div className="flex items-start gap-3 rounded-lg border border-red-200 dark:border-red-900/50 bg-red-50 dark:bg-red-900/20 p-4 text-sm text-red-700 dark:text-red-300">
          <AlertTriangle className="w-5 h-5 shrink-0" />
          <span>{error}</span>
        </div>
      )}
      {notice && (
        <div className="flex items-start gap-3 rounded-lg border border-emerald-200 dark:border-emerald-900/50 bg-emerald-50 dark:bg-emerald-900/20 p-4 text-sm text-emerald-700 dark:text-emerald-300">
          <CheckCircle2 className="w-5 h-5 shrink-0" />
          <span>{notice}</span>
        </div>
      )}

      <Section
        icon={<Zap className="w-5 h-5" />}
        title="Distribution Mode"
        description="Choose the global default. Per-application policies can override it."
      >
        <div className="grid gap-3 md:grid-cols-3">
          {MODE_OPTIONS.map((option) => {
            const active = distributionMode === option.value
            return (
              <button
                key={option.value}
                onClick={() => handleModeChange(option.value)}
                disabled={savingMode !== null}
                className={cn(
                  'text-left rounded-lg border p-4 transition-colors',
                  active
                    ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-surface-200 dark:border-surface-700 hover:border-primary-300 dark:hover:border-primary-700',
                  savingMode !== null && 'opacity-70'
                )}
              >
                <div className="flex items-center justify-between">
                  <span className="font-medium text-surface-900 dark:text-white">{option.label}</span>
                  {savingMode === option.value ? (
                    <Loader2 className="w-4 h-4 animate-spin text-primary-600" />
                  ) : active ? (
                    <CheckCircle2 className="w-4 h-4 text-primary-600" />
                  ) : null}
                </div>
                <p className="text-xs text-surface-500 dark:text-surface-400 mt-2 leading-relaxed">
                  {option.description}
                </p>
              </button>
            )
          })}
        </div>
      </Section>

      <Section
        icon={<Shield className="w-5 h-5" />}
        title="Application Policies"
        description="Per-application limits, approval requirements, and network constraints."
        action={
          <span className="text-xs text-surface-400">
            {distributionPolicies.length} configured / {applications.length} discovered
          </span>
        }
      >
        {rows.length === 0 ? (
          <p className="text-sm text-surface-500 dark:text-surface-400">
            No applications have been discovered yet. Start discovery from the Applications page.
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-surface-400 border-b border-surface-200 dark:border-surface-700">
                  <th className="py-2 pr-3 font-medium">Application</th>
                  <th className="py-2 px-3 font-medium">Mode</th>
                  <th className="py-2 px-3 font-medium">Enabled</th>
                  <th className="py-2 px-3 font-medium">Approval</th>
                  <th className="py-2 px-3 font-medium">CPU / RAM</th>
                  <th className="py-2 pl-3 font-medium text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100 dark:divide-surface-800">
                {rows.map((row) => (
                  <tr key={row.id}>
                    <td className="py-3 pr-3">
                      <div className="font-medium text-surface-900 dark:text-white">{row.name}</div>
                      <div className="text-xs text-surface-400">
                        {row.id} {row.running ? '' : '(no longer running)'}
                      </div>
                    </td>
                    <td className="py-3 px-3 capitalize">{row.policy?.mode || 'â€”'}</td>
                    <td className="py-3 px-3">
                      {row.policy ? (
                        row.policy.enabled ? (
                          <span className="text-emerald-600 dark:text-emerald-400">Yes</span>
                        ) : (
                          <span className="text-surface-400">No</span>
                        )
                      ) : (
                        <span className="text-surface-400">â€”</span>
                      )}
                    </td>
                    <td className="py-3 px-3">{row.policy?.require_approval ? 'Required' : row.policy ? 'Automatic' : 'â€”'}</td>
                    <td className="py-3 px-3 text-xs text-surface-500">
                      {row.policy
                        ? `${row.policy.max_resource_allocation.cpu_percent}% / ${row.policy.max_resource_allocation.memory_mb} MB`
                        : 'â€”'}
                    </td>
                    <td className="py-3 pl-3">
                      <div className="flex items-center justify-end gap-2">
                        <button
                          onClick={() => handleConfigure(row)}
                          className="px-2.5 py-1.5 rounded-md border border-surface-200 dark:border-surface-700 text-xs hover:bg-surface-50 dark:hover:bg-surface-800"
                        >
                          Configure
                        </button>
                        <button
                          onClick={() => handleEvaluate(row.id)}
                          disabled={busyApp === row.id}
                          className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300 text-xs hover:bg-primary-100 disabled:opacity-50"
                        >
                          {busyApp === row.id && <Loader2 className="w-3 h-3 animate-spin" />}
                          Evaluate
                        </button>
                        {row.policy && (
                          <button
                            onClick={() => handleDeletePolicy(row.id)}
                            disabled={busyApp === row.id}
                            className="p-1.5 rounded-md text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 disabled:opacity-50"
                            aria-label={`Delete policy for ${row.name}`}
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {policyDraft && (
          <div className="mt-5 rounded-lg border border-surface-200 dark:border-surface-700 p-4 bg-surface-50 dark:bg-surface-800/50">
            <div className="flex items-center justify-between gap-3 mb-4">
              <div>
                <h3 className="font-medium text-surface-900 dark:text-white">
                  {policyByApp.has(policyDraft.application_id) ? 'Edit policy' : 'New policy'}
                </h3>
                <p className="text-xs text-surface-500">{policyDraft.application_id}</p>
              </div>
              <button
                onClick={() => setPolicyDraft(null)}
                className="text-xs text-surface-500 hover:text-surface-900 dark:hover:text-white"
              >
                Close
              </button>
            </div>

            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Mode</span>
                <select
                  value={policyDraft.mode}
                  onChange={(event) => updateDraft({ mode: event.target.value as DistributionMode })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                >
                  <option value="manual">Manual</option>
                  <option value="automatic">Automatic</option>
                  <option value="hybrid">Hybrid</option>
                </select>
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Min benefit threshold</span>
                <input
                  type="number"
                  step="0.1"
                  min="0"
                  value={policyDraft.min_benefit_threshold}
                  onChange={(event) => updateDraft({ min_benefit_threshold: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Min compatibility confidence</span>
                <input
                  type="number"
                  step="0.05"
                  min="0"
                  max="1"
                  value={policyDraft.min_compatibility_confidence}
                  onChange={(event) => updateDraft({ min_compatibility_confidence: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm flex items-center gap-2 mt-6">
                <input
                  type="checkbox"
                  checked={policyDraft.enabled}
                  onChange={(event) => updateDraft({ enabled: event.target.checked })}
                />
                Policy enabled
              </label>
              <label className="text-sm flex items-center gap-2 mt-6">
                <input
                  type="checkbox"
                  checked={policyDraft.require_approval}
                  onChange={(event) => updateDraft({ require_approval: event.target.checked })}
                />
                Require approval before acting
              </label>
              <label className="text-sm flex items-center gap-2 mt-6">
                <input
                  type="checkbox"
                  checked={policyDraft.local_execution_preference}
                  onChange={(event) => updateDraft({ local_execution_preference: event.target.checked })}
                />
                Prefer local execution
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Priority (0â€“10)</span>
                <input
                  type="number"
                  min="0"
                  max="10"
                  value={policyDraft.priority}
                  onChange={(event) => updateDraft({ priority: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max background CPU %</span>
                <input
                  type="number"
                  min="0"
                  max="100"
                  value={policyDraft.max_resource_allocation.cpu_percent}
                  onChange={(event) => updateAllocation({ cpu_percent: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max memory (MB)</span>
                <input
                  type="number"
                  min="0"
                  value={policyDraft.max_resource_allocation.memory_mb}
                  onChange={(event) => updateAllocation({ memory_mb: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max disk (MB)</span>
                <input
                  type="number"
                  min="0"
                  value={policyDraft.max_resource_allocation.disk_mb}
                  onChange={(event) => updateAllocation({ disk_mb: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max GPU count</span>
                <input
                  type="number"
                  min="0"
                  value={policyDraft.max_resource_allocation.gpu_count}
                  onChange={(event) => updateAllocation({ gpu_count: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max concurrent tasks</span>
                <input
                  type="number"
                  min="0"
                  value={policyDraft.max_resource_allocation.max_concurrent_tasks}
                  onChange={(event) => updateAllocation({ max_concurrent_tasks: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max latency (ms)</span>
                <input
                  type="number"
                  min="0"
                  value={policyDraft.network_constraints.max_latency_ms}
                  onChange={(event) => updateNetwork({ max_latency_ms: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Min bandwidth (MB/s)</span>
                <input
                  type="number"
                  min="0"
                  step="0.1"
                  value={policyDraft.network_constraints.min_bandwidth_mbps}
                  onChange={(event) => updateNetwork({ min_bandwidth_mbps: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm md:col-span-2">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">
                  Allowed workload types (comma separated)
                </span>
                <input
                  type="text"
                  value={(policyDraft.allowed_workload_types || []).join(', ')}
                  onChange={(event) => updateDraft({ allowed_workload_types: parseList(event.target.value) })}
                  placeholder="video_rendering, batch_processing"
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">
                  Allowed worker IDs
                </span>
                <input
                  type="text"
                  value={(policyDraft.network_constraints.allowed_worker_ids || []).join(', ')}
                  onChange={(event) => updateNetwork({ allowed_worker_ids: parseList(event.target.value) })}
                  placeholder="worker-1, worker-2"
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">
                  Excluded worker IDs
                </span>
                <input
                  type="text"
                  value={(policyDraft.network_constraints.excluded_worker_ids || []).join(', ')}
                  onChange={(event) => updateNetwork({ excluded_worker_ids: parseList(event.target.value) })}
                  placeholder="worker-3"
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
            </div>

            <div className="flex justify-end gap-2 mt-4">
              <button
                onClick={() => setPolicyDraft(null)}
                className="px-3 py-2 rounded-md border border-surface-200 dark:border-surface-700 text-sm"
              >
                Cancel
              </button>
              <button
                onClick={handleSavePolicy}
                disabled={busyApp === policyDraft.application_id}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary-600 text-white text-sm hover:bg-primary-700 disabled:opacity-50"
              >
                {busyApp === policyDraft.application_id ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  <Save className="w-4 h-4" />
                )}
                Save policy
              </button>
            </div>
          </div>
        )}

        {decision && (
          <div className="mt-5 rounded-lg border border-surface-200 dark:border-surface-700 p-4">
            <div className="flex items-center justify-between gap-3">
              <h3 className="font-medium text-surface-900 dark:text-white">Evaluation: {decisionApp}</h3>
              <button
                onClick={() => {
                  setDecision(null)
                  setDecisionApp('')
                }}
                className="text-xs text-surface-500 hover:text-surface-900 dark:hover:text-white"
              >
                Dismiss
              </button>
            </div>
            <div className="mt-3 flex flex-wrap gap-2 text-xs">
              <span
                className={cn(
                  'px-2 py-1 rounded-full font-medium',
                  decision.allowed
                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                    : 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
                )}
              >
                {decision.allowed ? 'Allowed' : 'Not allowed'}
              </span>
              <span className="px-2 py-1 rounded-full bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-300 capitalize">
                {decision.effective_mode} mode
              </span>
              {decision.requires_approval && (
                <span className="px-2 py-1 rounded-full bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">
                  Approval required
                </span>
              )}
            </div>
            <p className="text-sm text-surface-600 dark:text-surface-300 mt-3">{decision.explanation}</p>
            <div className="grid gap-3 md:grid-cols-2 mt-4 text-sm">
              <div className="rounded-md bg-surface-50 dark:bg-surface-800/50 p-3">
                <p className="text-xs uppercase tracking-wide text-surface-400 mb-1">Resource check</p>
                <p>{decision.resource_check.passed ? 'Resources available' : 'Insufficient resources'}</p>
                <p className="text-xs text-surface-500 mt-1">
                  Required CPU {decision.resource_check.required.cpu_percent}% Â· RAM{' '}
                  {decision.resource_check.required.memory_mb} MB
                </p>
              </div>
              <div className="rounded-md bg-surface-50 dark:bg-surface-800/50 p-3">
                <p className="text-xs uppercase tracking-wide text-surface-400 mb-1">Network check</p>
                <p>{decision.network_check.passed ? 'Network conditions acceptable' : 'Network constraints failed'}</p>
                <p className="text-xs text-surface-500 mt-1">
                  {decision.network_check.estimated_transfer_mb.toFixed(1)} MB Â·{' '}
                  {decision.network_check.estimated_latency_ms} ms Â· cost score{' '}
                  {decision.network_check.transfer_cost_score.toFixed(2)}
                </p>
              </div>
              {decision.benefit_estimate && (
                <div className="rounded-md bg-surface-50 dark:bg-surface-800/50 p-3 md:col-span-2">
                  <p className="text-xs uppercase tracking-wide text-surface-400 mb-1">Estimated benefit</p>
                  <p>
                    {decision.benefit_estimate.estimated_speedup?.toFixed(2) ?? 'â€”'}Ã— speedup Â·{' '}
                    {decision.benefit_estimate.benefit_classification ?? 'unclassified'} Â· confidence{' '}
                    {(decision.benefit_estimate.overall_confidence * 100).toFixed(0)}%
                  </p>
                </div>
              )}
            </div>
            {decision.constraints && decision.constraints.length > 0 && (
              <ul className="mt-3 text-xs text-amber-600 dark:text-amber-400 list-disc list-inside space-y-1">
                {decision.constraints.map((constraint) => (
                  <li key={constraint}>{constraint}</li>
                ))}
              </ul>
            )}
          </div>
        )}
      </Section>

      <Section
        icon={<Shield className="w-5 h-5" />}
        title="Host Resource Protection"
        description="Reserve capacity for your foreground work and cap background distribution."
        action={
          <button
            onClick={handleSaveHost}
            disabled={!host || savingHost || !hostDirty}
            className="inline-flex items-center gap-2 px-3 py-2 rounded-lg bg-primary-600 text-white text-sm hover:bg-primary-700 disabled:opacity-50"
          >
            {savingHost ? <Loader2 className="w-4 h-4 animate-spin" /> : <Save className="w-4 h-4" />}
            Save
          </button>
        }
      >
        {!host ? (
          <p className="text-sm text-surface-500">Host protection is not available.</p>
        ) : (
          <div className="grid gap-6 lg:grid-cols-2">
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Reserved CPU %</span>
                <input
                  type="number"
                  min="0"
                  max="100"
                  value={host.reserved_cpu_percent}
                  onChange={(event) => updateHostForm({ reserved_cpu_percent: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Reserved memory (MB)</span>
                <input
                  type="number"
                  min="0"
                  max={host.total_memory_mb}
                  value={host.reserved_memory_mb}
                  onChange={(event) => updateHostForm({ reserved_memory_mb: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Reserved GPU memory (MB)</span>
                <input
                  type="number"
                  min="0"
                  value={host.reserved_gpu_mb}
                  onChange={(event) => updateHostForm({ reserved_gpu_mb: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max background CPU %</span>
                <input
                  type="number"
                  min="0"
                  max="100"
                  value={host.max_background_cpu_percent}
                  onChange={(event) => updateHostForm({ max_background_cpu_percent: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <label className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Max background memory %</span>
                <input
                  type="number"
                  min="0"
                  max="100"
                  value={host.max_background_memory_percent}
                  onChange={(event) => updateHostForm({ max_background_memory_percent: Number(event.target.value) })}
                  className="w-full rounded-md border border-surface-300 dark:border-surface-600 bg-white dark:bg-surface-900 px-3 py-2"
                />
              </label>
              <div className="text-sm">
                <span className="block mb-1 text-surface-600 dark:text-surface-300">Host</span>
                <div className="rounded-md border border-surface-200 dark:border-surface-700 px-3 py-2 text-surface-600 dark:text-surface-300">
                  {host.num_cpu} CPU Â· {Math.round(host.total_memory_mb / 1024)} GB RAM
                </div>
              </div>
            </div>

            <div className="space-y-4">
              <div>
                <div className="flex items-center justify-between text-sm mb-1">
                  <span className="inline-flex items-center gap-1.5 text-surface-600 dark:text-surface-300">
                    <Cpu className="w-4 h-4" /> CPU
                  </span>
                  <span className="font-medium">{percent(host.current_cpu_percent)}</span>
                </div>
                <div className="h-2 rounded-full bg-surface-100 dark:bg-surface-800 overflow-hidden">
                  <div
                    className={cn(
                      'h-full rounded-full transition-all',
                      host.current_status.cpu_pressure ? 'bg-amber-500' : 'bg-primary-500'
                    )}
                    style={{ width: barWidth(host.current_cpu_percent) }}
                  />
                </div>
              </div>
              <div>
                <div className="flex items-center justify-between text-sm mb-1">
                  <span className="inline-flex items-center gap-1.5 text-surface-600 dark:text-surface-300">
                    <MemoryStick className="w-4 h-4" /> Memory
                  </span>
                  <span className="font-medium">{percent(host.current_memory_percent)}</span>
                </div>
                <div className="h-2 rounded-full bg-surface-100 dark:bg-surface-800 overflow-hidden">
                  <div
                    className={cn(
                      'h-full rounded-full transition-all',
                      host.current_status.memory_pressure ? 'bg-amber-500' : 'bg-primary-500'
                    )}
                    style={{ width: barWidth(host.current_memory_percent) }}
                  />
                </div>
              </div>
              <div className="rounded-lg border border-surface-200 dark:border-surface-700 p-3 text-sm space-y-1">
                <div className="flex items-center justify-between">
                  <span className="text-surface-500">Throttle level</span>
                  <span className="font-medium">{(host.current_status.throttle_level * 100).toFixed(0)}%</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-surface-500">Foreground app</span>
                  <span className="font-medium truncate max-w-[60%]">
                    {host.current_status.foreground_app || 'Not detected'}
                  </span>
                </div>
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {host.current_status.cpu_pressure && (
                    <span className="px-2 py-0.5 rounded-full bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300 text-xs">
                      CPU pressure
                    </span>
                  )}
                  {host.current_status.memory_pressure && (
                    <span className="px-2 py-0.5 rounded-full bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300 text-xs">
                      Memory pressure
                    </span>
                  )}
                  {!host.current_status.cpu_pressure && !host.current_status.memory_pressure && (
                    <span className="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300 text-xs">
                      Host healthy
                    </span>
                  )}
                </div>
              </div>
            </div>
          </div>
        )}
      </Section>

      <Section
        icon={<Network className="w-5 h-5" />}
        title="Network Intelligence"
        description="Measured connectivity to each worker. Unknown links fall back to conservative defaults."
        action={<span className="text-xs text-surface-400">{onlineWorkers.length} online</span>}
      >
        {networkHealth.length === 0 ? (
          <p className="text-sm text-surface-500 dark:text-surface-400">
            No worker links measured yet. Measurements begin when the distribution runtime starts.
          </p>
        ) : (
          <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {networkHealth.map((health) => (
              <div
                key={health.worker_id}
                className="rounded-lg border border-surface-200 dark:border-surface-700 p-4"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-medium text-surface-900 dark:text-white truncate">{health.worker_id}</span>
                  <span
                    className={cn(
                      'text-xs px-2 py-0.5 rounded-full',
                      !health.measured
                        ? 'bg-surface-100 text-surface-500 dark:bg-surface-800 dark:text-surface-400'
                        : health.is_stale
                          ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
                          : 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                    )}
                  >
                    {!health.measured ? 'No data' : health.is_stale ? 'Stale' : 'Live'}
                  </span>
                </div>
                {health.measured ? (
                  <div className="mt-3 grid grid-cols-3 gap-2 text-sm">
                    <div>
                      <p className="text-xs text-surface-400">Latency</p>
                      <p className="font-medium">{health.latency_ms.toFixed(1)} ms</p>
                    </div>
                    <div>
                      <p className="text-xs text-surface-400">Bandwidth</p>
                      <p className="font-medium">{health.bandwidth_mbps.toFixed(0)} MB/s</p>
                    </div>
                    <div>
                      <p className="text-xs text-surface-400">Loss</p>
                      <p className="font-medium">{health.packet_loss_pct.toFixed(1)}%</p>
                    </div>
                  </div>
                ) : (
                  <p className="text-xs text-surface-500 mt-3">Waiting for the first measurement.</p>
                )}
              </div>
            ))}
          </div>
        )}
      </Section>

      <Section
        icon={<Activity className="w-5 h-5" />}
        title="Distribution Activity"
        description="Policy decisions, approvals, and rebalancing events recorded by the coordinator."
        action={<span className="text-xs text-surface-400">{distributionActivity.length} events</span>}
      >
        {distributionActivity.length === 0 ? (
          <p className="text-sm text-surface-500 dark:text-surface-400">No distribution activity yet.</p>
        ) : (
          <ul className="space-y-2 max-h-80 overflow-y-auto pr-1">
            {distributionActivity
              .slice()
              .reverse()
              .slice(0, 50)
              .map((event, index) => (
                <li
                  key={`${event.timestamp}-${index}`}
                  className="flex items-start gap-3 rounded-md border border-surface-100 dark:border-surface-800 px-3 py-2"
                >
                  <span
                    className={cn(
                      'mt-1 w-2 h-2 rounded-full shrink-0',
                      event.severity === 'error'
                        ? 'bg-red-500'
                        : event.severity === 'warning'
                          ? 'bg-amber-500'
                          : 'bg-primary-500'
                    )}
                  />
                  <div className="min-w-0">
                    <p className="text-sm text-surface-700 dark:text-surface-200 break-words">{event.message}</p>
                    <p className="text-xs text-surface-400 mt-0.5">
                      {event.kind} Â· {formatTimestamp(event.timestamp)}
                    </p>
                  </div>
                </li>
              ))}
          </ul>
        )}
      </Section>

      <Section
        icon={<Gauge className="w-5 h-5" />}
        title="Dynamic Rebalancing"
        description="Move checkpointed work away from overloaded or disconnected workers."
        action={
          <button
            onClick={handleEvaluateRebalance}
            disabled={rebalanceBusy}
            className="inline-flex items-center gap-2 px-3 py-2 rounded-lg border border-surface-200 dark:border-surface-700 text-sm hover:bg-surface-50 dark:hover:bg-surface-800 disabled:opacity-50"
          >
            {rebalanceBusy ? <Loader2 className="w-4 h-4 animate-spin" /> : <Zap className="w-4 h-4" />}
            Evaluate now
          </button>
        }
      >
        <div className="grid gap-5 lg:grid-cols-2">
          <div>
            <h3 className="text-sm font-medium text-surface-900 dark:text-white mb-2 inline-flex items-center gap-1.5">
              <Server className="w-4 h-4" /> Worker load
            </h3>
            {workers.length === 0 ? (
              <p className="text-sm text-surface-500">No workers are registered.</p>
            ) : (
              <ul className="space-y-3">
                {workers.map((worker) => {
                  const status = String(worker.status || '').toUpperCase()
                  const online = status === 'ONLINE'
                  const cpu = Number(worker.cpu_utilization ?? -1)
                  const memory = Number(worker.memory_utilization ?? -1)
                  return (
                    <li key={worker.worker_id} className="rounded-lg border border-surface-200 dark:border-surface-700 p-3">
                      <div className="flex items-center justify-between gap-2 text-sm">
                        <span className="font-medium text-surface-900 dark:text-white truncate">
                          {worker.worker_id}
                        </span>
                        <span
                          className={cn(
                            'text-xs px-2 py-0.5 rounded-full',
                            online
                              ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                              : 'bg-surface-100 text-surface-500 dark:bg-surface-800 dark:text-surface-400'
                          )}
                        >
                          {status || 'UNKNOWN'}
                        </span>
                      </div>
                      <div className="mt-2 space-y-1.5">
                        <div className="flex items-center gap-2 text-xs">
                          <span className="w-12 text-surface-400">CPU</span>
                          <div className="flex-1 h-1.5 rounded-full bg-surface-100 dark:bg-surface-800 overflow-hidden">
                            <div className="h-full bg-primary-500 rounded-full" style={{ width: barWidth(cpu) }} />
                          </div>
                          <span className="w-10 text-right">{percent(cpu)}</span>
                        </div>
                        <div className="flex items-center gap-2 text-xs">
                          <span className="w-12 text-surface-400">RAM</span>
                          <div className="flex-1 h-1.5 rounded-full bg-surface-100 dark:bg-surface-800 overflow-hidden">
                            <div className="h-full bg-purple-500 rounded-full" style={{ width: barWidth(memory) }} />
                          </div>
                          <span className="w-10 text-right">{percent(memory)}</span>
                        </div>
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </div>

          <div>
            <h3 className="text-sm font-medium text-surface-900 dark:text-white mb-2 inline-flex items-center gap-1.5">
              <Zap className="w-4 h-4" /> Pending plan
            </h3>
            {!rebalancePlan ? (
              <div className="rounded-lg border border-dashed border-surface-200 dark:border-surface-700 p-4 text-sm text-surface-500">
                No pending rebalance plan. Automatic evaluation runs periodically according to the global mode.
              </div>
            ) : (
              <div className="rounded-lg border border-surface-200 dark:border-surface-700 p-4 space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <span className="text-sm font-medium text-surface-900 dark:text-white">
                    {rebalancePlan.trigger.replace(/_/g, ' ')}
                  </span>
                  <span className="text-xs text-surface-400">{rebalancePlan.id}</span>
                </div>
                <div className="flex flex-wrap gap-2 text-xs">
                  <span className="px-2 py-0.5 rounded-full bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
                    Benefit {rebalancePlan.estimated_benefit.toFixed(2)}
                  </span>
                  <span className="px-2 py-0.5 rounded-full bg-surface-100 text-surface-600 dark:bg-surface-800 dark:text-surface-300">
                    {rebalancePlan.moves.length} move{rebalancePlan.moves.length === 1 ? '' : 's'}
                  </span>
                  {rebalancePlan.requires_approval && (
                    <span className="px-2 py-0.5 rounded-full bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">
                      Approval required
                    </span>
                  )}
                </div>

                {rebalancePlan.moves.length > 0 && (
                  <div className="overflow-x-auto">
                    <table className="min-w-full text-xs">
                      <thead>
                        <tr className="text-left text-surface-400">
                          <th className="py-1 pr-2 font-medium">Task</th>
                          <th className="py-1 px-2 font-medium">From</th>
                          <th className="py-1 px-2 font-medium">To</th>
                          <th className="py-1 pl-2 font-medium">Checkpoint</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-surface-100 dark:divide-surface-800">
                        {rebalancePlan.moves.map((move) => (
                          <tr key={move.task_id}>
                            <td className="py-1.5 pr-2">{move.task_id}</td>
                            <td className="py-1.5 px-2">{move.source_worker_id}</td>
                            <td className="py-1.5 px-2">{move.dest_worker_id}</td>
                            <td className="py-1.5 pl-2">
                              {move.requires_checkpoint ? (
                                <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" />
                              ) : (
                                <XCircle className="w-3.5 h-3.5 text-surface-300" />
                              )}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}

                {rebalancePlan.safety_checks.length > 0 && (
                  <div className="space-y-1">
                    {rebalancePlan.safety_checks.map((check) => (
                      <div key={check.name} className="flex items-center gap-2 text-xs">
                        {check.passed ? (
                          <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" />
                        ) : (
                          <XCircle className="w-3.5 h-3.5 text-red-500" />
                        )}
                        <span className="text-surface-600 dark:text-surface-300">{check.name}</span>
                        <span className="text-surface-400 truncate">{check.description}</span>
                      </div>
                    ))}
                  </div>
                )}

                <div className="rounded-md bg-surface-50 dark:bg-surface-800/50 p-2 text-xs text-surface-500">
                  Network impact: {rebalancePlan.network_impact.estimated_transfer_size_mb.toFixed(1)} MB Â·{' '}
                  {rebalancePlan.network_impact.estimated_transfer_time_sec.toFixed(2)} s Â· cost score{' '}
                  {rebalancePlan.network_impact.network_cost_score.toFixed(2)}
                </div>

                <div className="flex justify-end gap-2">
                  <button
                    onClick={handleCancelRebalance}
                    disabled={rebalanceBusy}
                    className="px-3 py-1.5 rounded-md border border-surface-200 dark:border-surface-700 text-xs hover:bg-surface-50 dark:hover:bg-surface-800 disabled:opacity-50"
                  >
                    Cancel
                  </button>
                  <button
                    onClick={handleApproveRebalance}
                    disabled={rebalanceBusy}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-primary-600 text-white text-xs hover:bg-primary-700 disabled:opacity-50"
                  >
                    {rebalanceBusy && <Loader2 className="w-3 h-3 animate-spin" />}
                    Approve &amp; execute
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </Section>
    </div>
  )
}

