import { useEffect, useState } from 'react'
import {
  Shield,
  Plus,
  Search,
  Loader2,
  ShieldCheck,
  Eye,
  ToggleLeft,
  ToggleRight,
} from 'lucide-react'
import { cn } from '../lib/utils'

export function Adapters() {
  const [allAdapters, setAllAdapters] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 60000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      // Mock data
      const mockAdapters = [
        {
          id: 'com.nexus.example.batch-text-analysis',
          name: 'Batch Text Analysis',
          version: '1.0.0',
          description: 'Analyzes text files for word counts, character frequencies, and line counts',
          publisher: 'NEXUS Team',
          enabled: true,
          supports_discovery: true,
          supports_aggregation: true,
          supports_checkpointing: false,
          supported_workload_types: ['batch-text-analysis'],
          required_capabilities: ['submit_workloads', 'read_input_assets', 'remote_execution', 'request_cpu', 'request_memory'],
          registered_at: Date.now() - 86400000,
        },
        {
          id: 'com.nexus.builtin.monte-carlo-pi',
          name: 'Monte Carlo Pi',
          version: '1.0.0',
          description: 'Parallel Pi estimation using Monte Carlo method with checkpointing',
          publisher: 'NEXUS Team',
          enabled: true,
          supports_discovery: false,
          supports_aggregation: true,
          supports_checkpointing: true,
          supported_workload_types: ['monte_carlo_pi'],
          required_capabilities: ['submit_workloads', 'remote_execution', 'request_cpu', 'request_memory'],
          registered_at: Date.now() - 172800000,
        },
        {
          id: 'com.nexus.builtin.mandelbrot',
          name: 'Mandelbrot Renderer',
          version: '1.0.0',
          description: 'Distributed Mandelbrot set rendering with tile-based parallelization',
          publisher: 'NEXUS Team',
          enabled: true,
          supports_discovery: false,
          supports_aggregation: true,
          supports_checkpointing: false,
          supported_workload_types: ['mandelbrot'],
          required_capabilities: ['submit_workloads', 'remote_execution', 'request_cpu', 'request_memory'],
          registered_at: Date.now() - 172800000,
        },
      ]
      setAllAdapters(mockAdapters)
    } catch (error) {
      console.error('Failed to load adapters:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

  const filteredAdapters = allAdapters.filter(adapter =>
    adapter.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    adapter.id.toLowerCase().includes(searchQuery.toLowerCase()) ||
    adapter.description.toLowerCase().includes(searchQuery.toLowerCase())
  )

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
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Adapters & Workload Integrations</h1>
          <p className="text-surface-500 mt-1">Manage workload adapters and their permissions</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
          <button className="btn-primary">
            <Plus className="w-4 h-4" />
            Register Adapter
          </button>
        </div>
      </div>

      {/* Search */}
      <div className="mb-4">
        <div className="relative max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-surface-400" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search adapters by name, ID, or description..."
            className="w-full pl-10 pr-4 py-2 bg-surface-100 dark:bg-surface-800 border border-surface-200 dark:border-surface-700 rounded-lg text-sm text-surface-900 dark:text-white placeholder-surface-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-colors"
          />
        </div>
      </div>

      {/* Adapters Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {filteredAdapters.map((adapter) => (
          <div key={adapter.id} className="card-hover p-6">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center gap-3">
                <div className={cn(
                  'p-3 rounded-xl',
                  adapter.enabled ? 'bg-green-100 dark:bg-green-900/30' : 'bg-surface-100 dark:bg-surface-800'
                )}>
                  <Shield className={cn('w-6 h-6', adapter.enabled ? 'text-green-600 dark:text-green-400' : 'text-surface-500')} />
                </div>
                <div>
                  <h3 className="font-semibold text-surface-900 dark:text-white">{adapter.name}</h3>
                  <p className="text-sm text-surface-500 font-mono">{adapter.id}</p>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <button
                  onClick={() => { /* Toggle */ }}
                  className={cn(
                    'p-2 rounded-lg transition-colors',
                    adapter.enabled ? 'bg-green-100 text-green-600 hover:bg-green-200' : 'bg-surface-100 text-surface-600 hover:bg-surface-200'
                  )}
                  aria-label={adapter.enabled ? 'Disable' : 'Enable'}
                >
                  {adapter.enabled ? <ToggleRight className="w-5 h-5" /> : <ToggleLeft className="w-5 h-5" />}
                </button>
                <button className="btn-ghost btn-icon p-1.5" title="View details">
                  <Eye className="w-4 h-4" />
                </button>
              </div>
            </div>

            <div className="space-y-3 mb-4">
              <p className="text-sm text-surface-600 dark:text-surface-400 line-clamp-2">{adapter.description}</p>

              <div className="flex flex-wrap gap-2">
                {adapter.supported_workload_types.map((type: string) => (
                  <span key={type} className="badge badge-info">{type}</span>
                ))}
              </div>
            </div>

            <div className="border-t border-surface-200 dark:border-surface-700 pt-4 space-y-2">
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Version</span>
                <span className="font-medium">{adapter.version}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Publisher</span>
                <span className="font-medium">{adapter.publisher}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Trust Level</span>
                <span className={cn('badge', adapter.enabled ? 'badge-success' : 'badge-neutral')}>
                  {adapter.enabled ? 'Trusted' : 'Untrusted'}
                </span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Capabilities</span>
                <div className="flex flex-wrap gap-1">
                  {adapter.required_capabilities.map((cap: string) => (
                    <span key={cap} className="badge badge-info text-xs">{cap}</span>
                  ))}
                </div>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Supports Discovery</span>
                <span className={cn('badge', adapter.supports_discovery ? 'badge-success' : 'badge-neutral')}>
                  {adapter.supports_discovery ? 'Yes' : 'No'}
                </span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Supports Aggregation</span>
                <span className={cn('badge', adapter.supports_aggregation ? 'badge-success' : 'badge-neutral')}>
                  {adapter.supports_aggregation ? 'Yes' : 'No'}
                </span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-surface-500">Checkpointing</span>
                <span className={cn('badge', adapter.supports_checkpointing ? 'badge-success' : 'badge-neutral')}>
                  {adapter.supports_checkpointing ? 'Yes' : 'No'}
                </span>
              </div>
            </div>

            <div className="flex items-center gap-2 pt-4 border-t border-surface-200 dark:border-surface-700">
              <button className="btn-ghost text-sm flex-1">
                <Eye className="w-4 h-4 mr-2" />
                Details
              </button>
              <button className="btn-ghost text-sm flex-1">
                <ShieldCheck className="w-4 h-4 mr-2" />
                Permissions
              </button>
              <button className="btn-secondary text-sm flex-1">
                <ShieldCheck className="w-4 h-4 mr-2" />
                Submit Workload
              </button>
            </div>
          </div>
        ))}
        {filteredAdapters.length === 0 && (
          <div className="col-span-full text-center py-12 text-surface-500">
            <Shield className="w-12 h-12 mx-auto text-surface-400 mb-4" />
            <p>No adapters found</p>
          </div>
        )}
      </div>
    </div>
  )
}

export default Adapters