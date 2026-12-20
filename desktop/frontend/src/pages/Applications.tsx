import { useEffect, useState } from 'react'
import {
  Search,
  Loader2,
  Zap,
  Cpu,
  MemoryStick,
  AlertTriangle,
  CheckCircle,
  XCircle,
  HelpCircle,
  Filter,
  ChevronDown,
  ChevronUp,
  ExternalLink,
  Settings,
  Play,
  Pause,
} from 'lucide-react'
import { cn } from '../lib/utils'
import { useAppStore } from '../store/appStore'

export function Applications() {
  const {
    discoveryStatus,
    offloadRecommendations,
    discoveryError,
    GetDiscoveredApplications,
    GetDiscoveryStatus,
    GetOffloadRecommendations,
    StartDiscovery,
    StopDiscovery,
    setDiscoveredApplications,
    setDiscoveryStatus,
    setOffloadRecommendations,
    setDiscoveryLoading,
    setDiscoveryError,
  } = useAppStore()

  const [allApplications, setAllApplications] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [selectedCategory, setSelectedCategory] = useState<string>('all')
  const [selectedPotential, setSelectedPotential] = useState<string>('all')
  const [sortBy, setSortBy] = useState<'name' | 'category' | 'cpu' | 'memory' | 'potential'>('name')
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('asc')
  const [expandedApps, setExpandedApps] = useState<Set<string>>(new Set())

  // Load data on mount and periodically
  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 30000) // Refresh every 30 seconds
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)
    setDiscoveryError(null)

    try {
      // Try to get data from backend
      const [apps, status, recommendations] = await Promise.all([
        GetDiscoveredApplications(),
        GetDiscoveryStatus(),
        GetOffloadRecommendations(),
      ])

      if (apps && apps.length > 0) {
        setAllApplications(apps)
        setDiscoveredApplications(apps)
      }
      if (status) {
        setDiscoveryStatus(status)
      }
      if (recommendations && recommendations.length > 0) {
        setOffloadRecommendations(recommendations)
      }
    } catch (error) {
      console.error('Failed to load applications:', error)
      setDiscoveryError('Failed to load applications. Make sure discovery service is running.')
      // Use mock data for development
      setAllApplications(getMockApplications())
      setDiscoveredApplications(getMockApplications())
      setDiscoveryStatus(getMockStatus())
      setOffloadRecommendations(getMockRecommendations())
    } finally {
      setLoading(false)
      setRefreshing(false)
      setDiscoveryLoading(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const handleStartDiscovery = async () => {
    try {
      await StartDiscovery()
      await loadData(true)
    } catch (error) {
      console.error('Failed to start discovery:', error)
      setDiscoveryError('Failed to start discovery service')
    }
  }

  const handleStopDiscovery = async () => {
    try {
      await StopDiscovery()
      setDiscoveryStatus({ started: false, started_at: '', uptime: '', config: {}, process_discovery: {}, app_registry: {}, workload_intelligence: {} })
    } catch (error) {
      console.error('Failed to stop discovery:', error)
      setDiscoveryError('Failed to stop discovery service')
    }
  }

  const toggleSort = (field: 'name' | 'category' | 'cpu' | 'memory' | 'potential') => {
    if (sortBy === field) {
      setSortOrder(prev => prev === 'asc' ? 'desc' : 'asc')
    } else {
      setSortBy(field)
      setSortOrder('asc')
    }
  }

  const getSortIcon = (field: string) => {
    if (sortBy !== field) return <ChevronDown className="w-4 h-4 text-surface-400" />
    return sortOrder === 'asc' ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />
  }

  const filteredApplications = allApplications
    .filter(app => {
      if (searchQuery && !app.name.toLowerCase().includes(searchQuery.toLowerCase()) &&
        !app.displayName.toLowerCase().includes(searchQuery.toLowerCase()) &&
        !app.executablePath.toLowerCase().includes(searchQuery.toLowerCase())) {
        return false
      }
      if (selectedCategory !== 'all' && app.category !== selectedCategory) {
        return false
      }
      if (selectedPotential !== 'all' && app.workloadPotential !== selectedPotential) {
        return false
      }
      return true
    })
    .sort((a, b) => {
      let aVal: any, bVal: any
      switch (sortBy) {
        case 'name':
          aVal = a.displayName || a.name
          bVal = b.displayName || b.name
          break
        case 'category':
          aVal = a.categoryLabel || a.category
          bVal = b.categoryLabel || b.category
          break
        case 'cpu':
          aVal = a.cpuPercent || 0
          bVal = b.cpuPercent || 0
          break
        case 'memory':
          aVal = a.memoryPercent || 0
          bVal = b.memoryPercent || 0
          break
        case 'potential':
          const potentialOrder: Record<string, number> = { 'active': 4, 'ready': 3, 'potential': 2, 'unknown': 1, 'not_supported': 0 }
          aVal = potentialOrder[a.workloadPotential] || 0
          bVal = potentialOrder[b.workloadPotential] || 0
          break
        default:
          return 0
      }
      if (aVal < bVal) return sortOrder === 'asc' ? -1 : 1
      if (aVal > bVal) return sortOrder === 'asc' ? 1 : -1
      return 0
    })

  const categories = ['all', 'ide', 'development', 'browser', 'video', '3d', 'ai', 'data_processing', 'office', 'communication', 'gaming', 'system', 'unknown']
  const potentials = ['all', 'ready', 'potential', 'not_supported', 'unknown', 'active']

  const getPotentialBadge = (potential: string) => {
    const badges: Record<string, { icon: any, class: string, label: string }> = {
      ready: { icon: CheckCircle, class: 'badge-success', label: 'Ready' },
      potential: { icon: Zap, class: 'badge-warning', label: 'Potential' },
      not_supported: { icon: XCircle, class: 'badge-neutral', label: 'Not Supported' },
      unknown: { icon: HelpCircle, class: 'badge-info', label: 'Unknown' },
      active: { icon: CheckCircle, class: 'badge-success', label: 'Active' },
    }
    return badges[potential] || badges.unknown
  }

  const getCategoryLabel = (category: string) => {
    const labels: Record<string, string> = {
      ide: 'IDE',
      development: 'Development',
      browser: 'Browser',
      video: 'Video Editing',
      '3d': '3D Rendering',
      ai: 'AI / ML',
      data_processing: 'Data Processing',
      office: 'Office',
      communication: 'Communication',
      gaming: 'Gaming',
      system: 'System',
      unknown: 'Unknown',
    }
    return labels[category] || category
  }

  const toggleExpand = (appId: string) => {
    setExpandedApps(prev => {
      const next = new Set(prev)
      if (next.has(appId)) {
        next.delete(appId)
      } else {
        next.add(appId)
      }
      return next
    })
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
      <div className="flex items-center justify-between flex-wrap gap-4">
        <div>
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Application Discovery</h1>
          <p className="text-surface-500 mt-1">
            Discover running applications, classify workloads, and identify offloading opportunities
          </p>
        </div>
        <div className="flex items-center gap-2 flex-wrap">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
          {discoveryStatus?.started ? (
            <button onClick={handleStopDiscovery} className="btn-secondary">
              <Pause className="w-4 h-4" />
              Stop Discovery
            </button>
          ) : (
            <button onClick={handleStartDiscovery} className="btn-primary">
              <Play className="w-4 h-4" />
              Start Discovery
            </button>
          )}
        </div>
      </div>

      {/* Status Bar */}
      <div className="flex items-center gap-4 flex-wrap text-sm text-surface-600 dark:text-surface-400">
        <div className={cn('flex items-center gap-2 px-3 py-1.5 rounded-lg', discoveryStatus?.started ? 'bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-300' : 'bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-300')}>
          <span className={cn('w-2 h-2 rounded-full', discoveryStatus?.started ? 'bg-green-500' : 'bg-red-500')} />
          Discovery: {discoveryStatus?.started ? 'Running' : 'Stopped'}
        </div>
        {discoveryStatus?.uptime && (
          <div className="px-3 py-1.5 rounded-lg bg-surface-100 dark:bg-surface-800">
            Uptime: {discoveryStatus.uptime}
          </div>
        )}
        <div className="px-3 py-1.5 rounded-lg bg-surface-100 dark:bg-surface-800">
          Applications: {allApplications.length}
        </div>
        <div className="px-3 py-1.5 rounded-lg bg-surface-100 dark:bg-surface-800">
          Ready to Offload: {offloadRecommendations.filter(r => r.workloadPotential === 'ready' || r.workloadPotential === 'active').length}
        </div>
        {discoveryError && (
          <div className="flex-1 px-3 py-1.5 rounded-lg bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-300 flex items-center gap-2">
            <AlertTriangle className="w-4 h-4" />
            {discoveryError}
          </div>
        )}
      </div>

      {/* Filters and Search */}
      <div className="card p-4 space-y-4">
        <div className="flex flex-col md:flex-row gap-4">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search by name, path, or category..."
              className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
            />
          </div>

          <div className="flex flex-wrap gap-2">
            <div className="relative">
              <Filter className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
              <select
                value={selectedCategory}
                onChange={(e) => setSelectedCategory(e.target.value)}
                className="pl-9 pr-8 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent appearance-none cursor-pointer"
              >
                {categories.map(cat => (
                  <option key={cat} value={cat}>{cat === 'all' ? 'All Categories' : getCategoryLabel(cat)}</option>
                ))}
              </select>
            </div>

            <div className="relative">
              <Zap className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-surface-400" />
              <select
                value={selectedPotential}
                onChange={(e) => setSelectedPotential(e.target.value)}
                className="pl-9 pr-8 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent appearance-none cursor-pointer"
              >
                {potentials.map(pot => (
                  <option key={pot} value={pot}>{pot === 'all' ? 'All Potentials' : getPotentialBadge(pot).label}</option>
                ))}
              </select>
            </div>
          </div>
        </div>

        {/* Sort Controls */}
        <div className="flex items-center gap-4 border-t border-surface-200 dark:border-surface-700 pt-4">
          <span className="text-sm text-surface-500">Sort by:</span>
          {[
            { field: 'name', label: 'Name' },
            { field: 'category', label: 'Category' },
            { field: 'cpu', label: 'CPU %' },
            { field: 'memory', label: 'Memory %' },
            { field: 'potential', label: 'Potential' },
          ].map(({ field, label }) => (
            <button
              key={field}
              onClick={() => toggleSort(field as any)}
              className={cn(
                'flex items-center gap-1 px-3 py-1.5 text-sm rounded-lg transition-colors',
                sortBy === field
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300'
                  : 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400 hover:bg-surface-200 dark:hover:bg-surface-700'
              )}
            >
              {label}
              {getSortIcon(field)}
            </button>
          ))}
        </div>
      </div>

      {/* Applications Grid */}
      <div className="space-y-4">
        {filteredApplications.length === 0 ? (
          <div className="card-hover p-12 text-center">
            <Search className="w-12 h-12 text-surface-300 dark:text-surface-600 mx-auto mb-4" />
            <h3 className="text-lg font-medium text-surface-900 dark:text-white mb-2">No applications found</h3>
            <p className="text-surface-500">
              {searchQuery || selectedCategory !== 'all' || selectedPotential !== 'all'
                ? 'Try adjusting your filters or search query'
                : 'Start discovery to find running applications'}
            </p>
          </div>
        ) : (
          filteredApplications.map((app) => {
            const isExpanded = expandedApps.has(app.id)
            const potentialBadge = getPotentialBadge(app.workloadPotential)
            const PotentialIcon = potentialBadge.icon

            return (
              <div key={app.id} className="card-hover p-6">
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center gap-4 flex-1 min-w-0">
                    <div className={cn(
                      'p-3 rounded-xl flex-shrink-0',
                      app.workloadPotential === 'ready' || app.workloadPotential === 'active'
                        ? 'bg-green-100 dark:bg-green-900/30'
                        : app.workloadPotential === 'potential'
                        ? 'bg-yellow-100 dark:bg-yellow-900/30'
                        : 'bg-surface-100 dark:bg-surface-800'
                    )}>
                      <PotentialIcon className={cn('w-6 h-6', potentialBadge.class.replace('badge-', 'text-').replace('dark:', 'dark:text-'))} />
                    </div>
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2 flex-wrap">
                        <h3 className="font-semibold text-surface-900 dark:text-white truncate">
                          {app.displayName || app.name}
                        </h3>
                        <span className={cn('badge text-xs', potentialBadge.class)}>
                          {potentialBadge.label}
                        </span>
                        <span className="badge badge-info text-xs">{getCategoryLabel(app.category)}</span>
                      </div>
                      <p className="text-sm text-surface-500 font-mono truncate mt-1">{app.executablePath}</p>
                      <div className="flex items-center gap-4 mt-2 text-sm text-surface-500">
                        <span className="flex items-center gap-1">
                          <Cpu className="w-3.5 h-3.5" />
                          {app.cpuPercent?.toFixed(1) || '0'}% CPU
                        </span>
                        <span className="flex items-center gap-1">
                          <MemoryStick className="w-3.5 h-3.5" />
                          {app.memoryPercent?.toFixed(1) || '0'}% RAM
                        </span>
                        <span className="flex items-center gap-1">
                          {app.processCount} process{app.processCount !== 1 ? 'es' : ''}
                        </span>
                        {app.adapterMatch?.adapterName && (
                          <span className="flex items-center gap-1 text-primary-600 dark:text-primary-400">
                            <ExternalLink className="w-3.5 h-3.5" />
                            Adapter: {app.adapterMatch.adapterName}
                          </span>
                        )}
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-2 flex-shrink-0">
                    <button
                      onClick={() => toggleExpand(app.id)}
                      className="btn-ghost btn-icon p-1.5"
                      aria-label={isExpanded ? 'Collapse' : 'Expand'}
                    >
                      {isExpanded ? <ChevronUp className="w-5 h-5" /> : <ChevronDown className="w-5 h-5" />}
                    </button>
                  </div>
                </div>

                {/* Expanded Details */}
                {isExpanded && (
                  <div className="border-t border-surface-200 dark:border-surface-700 pt-4 mt-4 animate-in">
                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-4">
                      <div className="p-3 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <p className="text-xs text-surface-500 uppercase tracking-wide">ID</p>
                        <p className="font-mono text-sm text-surface-900 dark:text-white break-all">{app.id}</p>
                      </div>
                      <div className="p-3 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <p className="text-xs text-surface-500 uppercase tracking-wide">Category</p>
                        <p className="font-medium text-surface-900 dark:text-white">{getCategoryLabel(app.category)}</p>
                      </div>
                      <div className="p-3 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <p className="text-xs text-surface-500 uppercase tracking-wide">Workload Potential</p>
                        <p className={cn('font-medium', potentialBadge.class)}>
                          {potentialBadge.label}
                        </p>
                      </div>
                      <div className="p-3 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <p className="text-xs text-surface-500 uppercase tracking-wide">Last Seen</p>
                        <p className="font-mono text-sm text-surface-900 dark:text-white">
                          {app.lastSeen ? new Date(app.lastSeen).toLocaleString() : 'N/A'}
                        </p>
                      </div>
                    </div>

                    {/* Adapter Match Details */}
                    {app.adapterMatch && (
                      <div className="mb-4 p-4 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                        <h4 className="font-medium text-primary-900 dark:text-primary-100 mb-2 flex items-center gap-2">
                          <ExternalLink className="w-4 h-4" />
                          Adapter Match
                        </h4>
                        <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                          <div>
                            <p className="text-primary-700 dark:text-primary-300">Adapter</p>
                            <p className="font-medium">{app.adapterMatch.adapterName}</p>
                          </div>
                          <div>
                            <p className="text-primary-700 dark:text-primary-300">Version</p>
                            <p className="font-medium">{app.adapterMatch.adapterVersion}</p>
                          </div>
                          <div>
                            <p className="text-primary-700 dark:text-primary-300">Status</p>
                            <p className={cn('font-medium', app.adapterMatch.compatible ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400')}>
                              {app.adapterMatch.compatible ? 'Compatible' : 'Incompatible'}
                            </p>
                          </div>
                          <div className="md:col-span-2">
                            <p className="text-primary-700 dark:text-primary-300">Match Reason</p>
                            <p className="font-medium">{app.adapterMatch.matchReason || 'N/A'}</p>
                          </div>
                          <div>
                            <p className="text-primary-700 dark:text-primary-300">Confidence</p>
                            <p className="font-medium">
                              {(app.adapterMatch.matchConfidence * 100).toFixed(0)}%
                            </p>
                          </div>
                          <div className="flex items-center gap-2">
                            <span className={cn('badge', app.adapterMatch.trusted ? 'badge-success' : 'badge-warning')}>
                              {app.adapterMatch.trusted ? 'Trusted' : 'Untrusted'}
                            </span>
                          </div>
                        </div>
                      </div>
                    )}

                    {/* Workload Assessment */}
                    {app.assessment && (
                      <div className="mb-4 p-4 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <h4 className="font-medium text-surface-900 dark:text-white mb-3 flex items-center gap-2">
                          <Zap className="w-4 h-4" />
                          Workload Assessment
                        </h4>
                        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
                          <div>
                            <p className="text-xs text-surface-500 uppercase tracking-wide">Confidence</p>
                            <p className="font-bold text-xl">
                              {(app.assessment.confidence * 100).toFixed(0)}%
                            </p>
                          </div>
                          <div>
                            <p className="text-xs text-surface-500 uppercase tracking-wide">Est. Speedup</p>
                            <p className="font-bold text-xl">
                              {app.assessment.offloadBenefits?.estimatedSpeedup?.toFixed(1) || '1.0'}x
                            </p>
                          </div>
                          <div>
                            <p className="text-xs text-surface-500 uppercase tracking-wide">Time Saved</p>
                            <p className="font-bold text-xl">
                              {app.assessment.offloadBenefits?.estimatedTimeSavedSec
                                ? `${Math.round(app.assessment.offloadBenefits.estimatedTimeSavedSec / 60)} min`
                                : 'N/A'}
                            </p>
                          </div>
                        </div>

                        {app.assessment.resourceEstimate && (
                          <div className="mb-4 p-3 bg-white dark:bg-surface-900 rounded border border-surface-200 dark:border-surface-700">
                            <p className="text-xs text-surface-500 uppercase tracking-wide mb-2">Resource Estimate</p>
                            <div className="grid grid-cols-2 md:grid-cols-4 gap-2 text-sm">
                              <div>
                                <p className="text-surface-500">CPU</p>
                                <p className="font-medium">{app.assessment.resourceEstimate.estimatedCpuPercent}%</p>
                              </div>
                              <div>
                                <p className="text-surface-500">RAM</p>
                                <p className="font-medium">{app.assessment.resourceEstimate.estimatedMemoryMB} MB</p>
                              </div>
                              <div>
                                <p className="text-surface-500">GPU VRAM</p>
                                <p className="font-medium">{app.assessment.resourceEstimate.estimatedGpuMemoryMB} MB</p>
                              </div>
                              <div>
                                <p className="text-surface-500">Parallelism</p>
                                <p className="font-medium">
                                  {(app.assessment.resourceEstimate.parallelizability * 100).toFixed(0)}%
                                </p>
                              </div>
                            </div>
                          </div>
                        )}

                        {app.assessment.constraints && app.assessment.constraints.length > 0 && (
                          <div className="p-3 bg-yellow-50 dark:bg-yellow-900/20 rounded border border-yellow-200 dark:border-yellow-800">
                            <p className="text-xs text-yellow-700 dark:text-yellow-300 uppercase tracking-wide mb-2 flex items-center gap-1">
                              <AlertTriangle className="w-3.5 h-3.5" />
                              Constraints
                            </p>
                            <ul className="text-sm text-yellow-800 dark:text-yellow-200 space-y-1">
                              {app.assessment.constraints.map((constraint: string, idx: number) => (
                                <li key={idx} className="flex items-start gap-2">
                                  <span className="w-1.5 h-1.5 rounded-full bg-yellow-500 mt-1.5 flex-shrink-0" />
                                  {constraint}
                                </li>
                              ))}
                            </ul>
                          </div>
                        )}

                        {app.assessment.recommendedAdapters && app.assessment.recommendedAdapters.length > 0 && (
                          <div>
                            <p className="text-xs text-surface-500 uppercase tracking-wide mb-2">Recommended Adapters</p>
                            <div className="flex flex-wrap gap-2">
                              {app.assessment.recommendedAdapters.map((adapter: any) => (
                                <span key={adapter.id} className="badge badge-primary">
                                  {adapter.name} v{adapter.version}
                                </span>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>
                    )}

                    {/* Process Details */}
                    {app.processes && app.processes.length > 0 && (
                      <div className="p-4 bg-surface-100 dark:bg-surface-800 rounded-lg">
                        <h4 className="font-medium text-surface-900 dark:text-white mb-3 flex items-center gap-2">
                          <Settings className="w-4 h-4" />
                          Running Processes ({app.processes.length})
                        </h4>
                        <div className="overflow-x-auto">
                          <table className="w-full text-sm">
                            <thead>
                              <tr className="text-left text-surface-500 border-b border-surface-200 dark:border-surface-700">
                                <th className="pb-2 pr-4">PID</th>
                                <th className="pb-2 pr-4">Name</th>
                                <th className="pb-2 pr-4">CPU %</th>
                                <th className="pb-2 pr-4">Memory %</th>
                                <th className="pb-2 pr-4">Status</th>
                                <th className="pb-2 pr-4">Threads</th>
                              </tr>
                            </thead>
                            <tbody>
                              {app.processes.map((proc: any) => (
                                <tr key={proc.pid} className="border-b border-surface-100 dark:border-surface-800 last:border-0">
                                  <td className="py-2 pr-4 font-mono">{proc.pid}</td>
                                  <td className="py-2 pr-4">{proc.name}</td>
                                  <td className="py-2 pr-4">{proc.cpu_percent?.toFixed(1) || '0'}</td>
                                  <td className="py-2 pr-4">{proc.memory_percent?.toFixed(1) || '0'}</td>
                                  <td className="py-2 pr-4">
                                    <span className={cn('badge badge-xs', proc.status === 'running' ? 'badge-success' : 'badge-neutral')}>
                                      {proc.status}
                                    </span>
                                  </td>
                                  <td className="py-2 pr-4">{proc.num_threads || 'N/A'}</td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                      </div>
                    )}
                  </div>
                )}
              </div>
            )
          })
        )}
      </div>

      {/* Summary Stats */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <StatCard
          title="Total Applications"
          value={allApplications.length}
          icon={Search}
          color="blue"
        />
        <StatCard
          title="Ready to Offload"
          value={allApplications.filter(a => a.workloadPotential === 'ready' || a.workloadPotential === 'active').length}
          icon={CheckCircle}
          color="green"
        />
        <StatCard
          title="Potential"
          value={allApplications.filter(a => a.workloadPotential === 'potential').length}
          icon={Zap}
          color="yellow"
        />
        <StatCard
          title="Not Supported"
          value={allApplications.filter(a => a.workloadPotential === 'not_supported').length}
          icon={XCircle}
          color="gray"
        />
      </div>
    </div>
  )
}

// Stat Card Component
function StatCard({ title, value, icon: Icon, color }: { title: string, value: number, icon: any, color: string }) {
  const colors: Record<string, string> = {
    blue: 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400',
    green: 'bg-green-100 dark:bg-green-900/30 text-green-600 dark:text-green-400',
    yellow: 'bg-yellow-100 dark:bg-yellow-900/30 text-yellow-600 dark:text-yellow-400',
    gray: 'bg-surface-100 dark:bg-surface-800 text-surface-600 dark:text-surface-400',
  }

  return (
    <div className="card-hover p-5">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-surface-500 dark:text-surface-400">{title}</p>
          <p className="text-3xl font-bold text-surface-900 dark:text-white mt-1">{value}</p>
        </div>
        <div className={cn('p-3 rounded-xl', colors[color] || colors.blue)}>
          <Icon className="w-6 h-6" />
        </div>
      </div>
    </div>
  )
}

// Mock data for development
function getMockApplications(): any[] {
  return [
    {
      id: 'app-1234',
      name: 'Code',
      displayName: 'Visual Studio Code',
      category: 'ide',
      categoryLabel: 'IDE',
      executablePath: 'C:\\Program Files\\Microsoft VS Code\\Code.exe',
      workloadPotential: 'ready',
      adapterMatch: {
        adapterId: 'com.neuron.adapters.vscode',
        adapterName: 'VS Code Extension Host',
        adapterVersion: '1.0.0',
        trusted: true,
        compatible: true,
        requiredCaps: ['remote_execution', 'submit_workloads'],
        availableCaps: ['remote_execution', 'submit_workloads', 'request_cpu', 'request_memory'],
        matchConfidence: 0.95,
        matchReason: 'IDE category matches code_execution workload type',
      },
      processCount: 8,
      cpuPercent: 12.5,
      memoryPercent: 15.2,
      lastSeen: new Date().toISOString(),
      assessment: {
        workloadPotential: 'ready',
        confidence: 0.92,
        recommendedAdapters: [
          { id: 'com.neuron.adapters.vscode', name: 'VS Code Extension Host', version: '1.0.0' },
        ],
        resourceEstimate: {
          estimatedCpuPercent: 30,
          estimatedMemoryMB: 4096,
          estimatedGpuMemoryMB: 0,
          estimatedDiskMB: 2048,
          estimatedNetworkMBps: 50,
          estimatedDurationSec: 7200,
          parallelizability: 0.5,
          checkpointable: true,
          preferredWorkerCount: 4,
        },
        offloadBenefits: {
          estimatedSpeedup: 2.8,
          estimatedTimeSavedSec: 5142,
          localResourceFreed: 'CPU: 12.5%, RAM: 15.2%',
          costEstimate: 0.08,
          confidence: 0.85,
        },
        constraints: [],
        assessedAt: new Date().toISOString(),
      },
      processes: [
        { pid: 1234, name: 'Code', cpu_percent: 5.2, memory_percent: 8.1, status: 'running', num_threads: 12, create_time: Date.now() - 3600000 },
        { pid: 1235, name: 'Code Helper', cpu_percent: 3.1, memory_percent: 4.2, status: 'running', num_threads: 8, create_time: Date.now() - 3600000 },
        { pid: 1236, name: 'Code Helper', cpu_percent: 2.8, memory_percent: 2.9, status: 'running', num_threads: 6, create_time: Date.now() - 3600000 },
      ],
    },
    {
      id: 'app-5678',
      name: 'chrome',
      displayName: 'Google Chrome',
      category: 'browser',
      categoryLabel: 'Browser',
      executablePath: 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
      workloadPotential: 'potential',
      adapterMatch: {
        adapterId: 'com.neuron.adapters.chrome',
        adapterName: 'Chrome Remote Interface',
        adapterVersion: '0.5.0',
        trusted: false,
        compatible: true,
        requiredCaps: ['remote_execution', 'web_automation'],
        availableCaps: ['remote_execution'],
        matchConfidence: 0.65,
        matchReason: 'Browser category matches web_browsing workload type',
      },
      processCount: 12,
      cpuPercent: 8.3,
      memoryPercent: 22.1,
      lastSeen: new Date().toISOString(),
      assessment: {
        workloadPotential: 'potential',
        confidence: 0.55,
        recommendedAdapters: [
          { id: 'com.neuron.adapters.chrome', name: 'Chrome Remote Interface', version: '0.5.0' },
        ],
        resourceEstimate: {
          estimatedCpuPercent: 20,
          estimatedMemoryMB: 2048,
          estimatedGpuMemoryMB: 512,
          estimatedDiskMB: 500,
          estimatedNetworkMBps: 20,
          estimatedDurationSec: 3600,
          parallelizability: 0.3,
          checkpointable: false,
          preferredWorkerCount: 2,
        },
        offloadBenefits: {
          estimatedSpeedup: 1.4,
          estimatedTimeSavedSec: 1028,
          localResourceFreed: 'CPU: 8.3%, RAM: 22.1%',
          costEstimate: 0.02,
          confidence: 0.45,
        },
        constraints: ['Adapter not trusted - manual approval required', 'Interactive applications may not benefit from distribution'],
        assessedAt: new Date().toISOString(),
      },
      processes: [
        { pid: 5678, name: 'chrome', cpu_percent: 4.1, memory_percent: 12.5, status: 'running', num_threads: 24, create_time: Date.now() - 7200000 },
        { pid: 5679, name: 'chrome', cpu_percent: 2.2, memory_percent: 5.8, status: 'running', num_threads: 16, create_time: Date.now() - 7200000 },
      ],
    },
    {
      id: 'app-9012',
      name: 'blender',
      displayName: 'Blender',
      category: '3d',
      categoryLabel: '3D Rendering',
      executablePath: 'C:\\Program Files\\Blender Foundation\\Blender 4.0\\blender.exe',
      workloadPotential: 'ready',
      adapterMatch: {
        adapterId: 'com.neuron.adapters.blender',
        adapterName: 'Blender Render Farm',
        adapterVersion: '2.1.0',
        trusted: true,
        compatible: true,
        requiredCaps: ['remote_execution', 'submit_workloads', 'request_gpu'],
        availableCaps: ['remote_execution', 'submit_workloads', 'request_cpu', 'request_memory', 'request_gpu'],
        matchConfidence: 0.98,
        matchReason: '3D category matches 3d_rendering workload type with GPU support',
      },
      processCount: 1,
      cpuPercent: 85.2,
      memoryPercent: 45.8,
      lastSeen: new Date().toISOString(),
      assessment: {
        workloadPotential: 'ready',
        confidence: 0.96,
        recommendedAdapters: [
          { id: 'com.neuron.adapters.blender', name: 'Blender Render Farm', version: '2.1.0' },
        ],
        resourceEstimate: {
          estimatedCpuPercent: 90,
          estimatedMemoryMB: 16384,
          estimatedGpuMemoryMB: 8192,
          estimatedDiskMB: 5120,
          estimatedNetworkMBps: 50,
          estimatedDurationSec: 36000,
          parallelizability: 0.95,
          checkpointable: true,
          preferredWorkerCount: 16,
        },
        offloadBenefits: {
          estimatedSpeedup: 12.5,
          estimatedTimeSavedSec: 33120,
          localResourceFreed: 'CPU: 85.2%, RAM: 45.8%',
          costEstimate: 1.25,
          confidence: 0.92,
        },
        constraints: ['Requires GPU with 8192 MB VRAM'],
        assessedAt: new Date().toISOString(),
      },
      processes: [
        { pid: 9012, name: 'blender', cpu_percent: 85.2, memory_percent: 45.8, status: 'running', num_threads: 32, create_time: Date.now() - 1800000 },
      ],
    },
    {
      id: 'app-3456',
      name: 'python',
      displayName: 'Python 3.11',
      category: 'ai',
      categoryLabel: 'AI / ML',
      executablePath: 'C:\\Users\\vivek\\AppData\\Local\\Programs\\Python\\Python311\\python.exe',
      workloadPotential: 'ready',
      adapterMatch: {
        adapterId: 'com.neuron.adapters.python-ml',
        adapterName: 'Python ML Distributed',
        adapterVersion: '1.2.0',
        trusted: true,
        compatible: true,
        requiredCaps: ['remote_execution', 'submit_workloads', 'request_gpu', 'checkpointing'],
        availableCaps: ['remote_execution', 'submit_workloads', 'request_cpu', 'request_memory', 'request_gpu', 'checkpointing'],
        matchConfidence: 0.93,
        matchReason: 'AI category matches ai_inference workload type with GPU and checkpointing',
      },
      processCount: 3,
      cpuPercent: 67.4,
      memoryPercent: 32.1,
      lastSeen: new Date().toISOString(),
      assessment: {
        workloadPotential: 'ready',
        confidence: 0.9,
        recommendedAdapters: [
          { id: 'com.neuron.adapters.python-ml', name: 'Python ML Distributed', version: '1.2.0' },
        ],
        resourceEstimate: {
          estimatedCpuPercent: 95,
          estimatedMemoryMB: 16384,
          estimatedGpuMemoryMB: 16384,
          estimatedDiskMB: 10240,
          estimatedNetworkMBps: 200,
          estimatedDurationSec: 86400,
          parallelizability: 0.8,
          checkpointable: true,
          preferredWorkerCount: 8,
        },
        offloadBenefits: {
          estimatedSpeedup: 5.2,
          estimatedTimeSavedSec: 69946,
          localResourceFreed: 'CPU: 67.4%, RAM: 32.1%',
          costEstimate: 2.1,
          confidence: 0.85,
        },
        constraints: ['Requires GPU with 16384 MB VRAM'],
        assessedAt: new Date().toISOString(),
      },
      processes: [
        { pid: 3456, name: 'python', cpu_percent: 45.2, memory_percent: 18.5, status: 'running', num_threads: 16, create_time: Date.now() - 5400000 },
        { pid: 3457, name: 'python', cpu_percent: 22.2, memory_percent: 13.6, status: 'running', num_threads: 8, create_time: Date.now() - 5400000 },
      ],
    },
    {
      id: 'app-7890',
      name: 'teams',
      displayName: 'Microsoft Teams',
      category: 'communication',
      categoryLabel: 'Communication',
      executablePath: 'C:\\Users\\vivek\\AppData\\Local\\Microsoft\\Teams\\current\\Teams.exe',
      workloadPotential: 'not_supported',
      adapterMatch: null,
      processCount: 5,
      cpuPercent: 2.1,
      memoryPercent: 8.5,
      lastSeen: new Date().toISOString(),
      assessment: {
        workloadPotential: 'not_supported',
        confidence: 0.15,
        recommendedAdapters: [],
        resourceEstimate: {
          estimatedCpuPercent: 10,
          estimatedMemoryMB: 512,
          estimatedGpuMemoryMB: 0,
          estimatedDiskMB: 50,
          estimatedNetworkMBps: 20,
          estimatedDurationSec: 3600,
          parallelizability: 0.1,
          checkpointable: false,
          preferredWorkerCount: 1,
        },
        offloadBenefits: {
          estimatedSpeedup: 1.0,
          estimatedTimeSavedSec: 0,
          localResourceFreed: 'CPU: 2.1%, RAM: 8.5%',
          costEstimate: 0,
          confidence: 0.1,
        },
        constraints: ['Interactive applications may not benefit from distribution', 'No compatible adapter available'],
        assessedAt: new Date().toISOString(),
      },
      processes: [
        { pid: 7890, name: 'Teams', cpu_percent: 1.2, memory_percent: 4.2, status: 'running', num_threads: 18, create_time: Date.now() - 10800000 },
        { pid: 7891, name: 'Teams', cpu_percent: 0.9, memory_percent: 4.3, status: 'running', num_threads: 12, create_time: Date.now() - 10800000 },
      ],
    },
  ]
}

function getMockStatus(): any {
  return {
    started: true,
    started_at: new Date(Date.now() - 3600000).toISOString(),
    uptime: '1h 0m',
    config: {
      refresh_interval: '30s',
      min_cpu_percent: 0.1,
      min_memory_percent: 0.1,
      include_system_procs: false,
      enable_adapter_match: true,
    },
    process_discovery: {
      process_count: 187,
      app_count: 29,
      last_scan: new Date().toISOString(),
      scan_count: 120,
    },
    app_registry: {
      total_applications: 29,
      by_category: {
        ide: 2,
        development: 5,
        browser: 3,
        video: 1,
        '3d': 1,
        ai: 2,
        data_processing: 2,
        office: 4,
        communication: 3,
        gaming: 2,
        system: 4,
      },
      with_adapters: 12,
    },
    workload_intelligence: {
      total_assessments: 29,
      ready_to_offload: 8,
      potential_offload: 5,
    },
  }
}

function getMockRecommendations(): any[] {
  return getMockApplications().filter(a => a.workloadPotential === 'ready' || a.workloadPotential === 'active')
}
