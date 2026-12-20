import { useEffect, useState } from 'react'
import {
  Server,
  Globe,
  Shield,
  Loader2,
  Plus,
  Wifi,
  Edit,
  RotateCcw,
  Download,
  Users,
} from 'lucide-react'
import { cn } from '../lib/utils'

export function Cluster() {
  const [status, setStatus] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)

  useEffect(() => {
    loadData()
    const interval = setInterval(loadData, 30000)
    return () => clearInterval(interval)
  }, [])

  const loadData = async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)

    try {
      // Mock data
      const mockStatus = {
        cluster_name: 'Local Cluster',
        coordinator_hostname: 'localhost',
        coordinator_address: '127.0.0.1:50051',
        grpc_port: 50051,
        http_port: 8080,
        database_path: './data/neuron.db',
        security_status: 'secure',
        tls_enabled: true,
        mtls_enabled: true,
        cert_expiry: '2027-12-12',
        workers_count: 3,
        online_workers: 2,
        offline_workers: 1,
        total_slots: 6,
        available_slots: 4,
      }
      setStatus(mockStatus)
    } catch (error) {
      console.error('Failed to load cluster data:', error)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }

  const handleRefresh = () => loadData(true)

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
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Cluster Management</h1>
          <p className="text-surface-500 mt-1">Manage cluster configuration, security, and workers</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
          <button className="btn-primary">
            <Plus className="w-4 h-4" />
            Create Cluster
          </button>
          <button className="btn-secondary">
            <Wifi className="w-4 h-4" />
            Join Cluster
          </button>
        </div>
      </div>

      {/* Cluster Info Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-surface-500 dark:text-surface-400">Cluster Name</p>
              <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                {status?.cluster_name || 'Local Cluster'}
              </p>
            </div>
            <div className="p-3 bg-primary-100 dark:bg-primary-900/30 rounded-xl">
              <Server className="w-6 h-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
        <div className="card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-surface-500 dark:text-surface-400">Coordinator</p>
              <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                {status?.coordinator_hostname || 'localhost'}
              </p>
            </div>
            <div className="p-3 bg-green-100 dark:bg-green-900/30 rounded-xl">
              <Globe className="w-6 h-6 text-green-600 dark:text-green-400" />
            </div>
          </div>
        </div>
        <div className="card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-surface-500 dark:text-surface-400">Security</p>
              <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                {status?.security_status === 'secure' ? 'Secure' : 'Insecure'}
              </p>
            </div>
            <div className={cn('p-3 rounded-xl', status?.security_status === 'secure' ? 'bg-green-100 dark:bg-green-900/30' : 'bg-red-100 dark:bg-red-900/30')}>
              <Shield className={cn('w-6 h-6', status?.security_status === 'secure' ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400')} />
            </div>
          </div>
        </div>
        <div className="card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-surface-500 dark:text-surface-400">Workers</p>
              <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                {status?.online_workers || 0}/{status?.workers_count || 0}
              </p>
            </div>
            <div className="p-3 bg-purple-100 dark:bg-purple-900/30 rounded-xl">
              <Users className="w-6 h-6 text-purple-600 dark:text-purple-400" />
            </div>
          </div>
        </div>
      </div>

      {/* Cluster Details */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Cluster Configuration */}
        <div className="card">
          <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
            <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Cluster Configuration</h2>
            <button className="btn-secondary text-sm">
              <Edit className="w-4 h-4 mr-2" />
              Edit
            </button>
          </div>
          <div className="p-6 space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="label">Cluster Name</label>
                <input type="text" className="input" value={status?.cluster_name || 'Local Cluster'} readOnly />
              </div>
              <div>
                <label className="label">Coordinator Address</label>
                <input type="text" className="input" value={status?.coordinator_address || '127.0.0.1:50051'} readOnly />
              </div>
              <div>
                <label className="label">gRPC Port</label>
                <input type="text" className="input" value={status?.grpc_port?.toString() || '50051'} readOnly />
              </div>
              <div>
                <label className="label">HTTP Port</label>
                <input type="text" className="input" value={status?.http_port?.toString() || '8080'} readOnly />
              </div>
              <div>
                <label className="label">Database Path</label>
                <input type="text" className="input" value={status?.database_path || './data/neuron.db'} readOnly />
              </div>
              <div>
                <label className="label">Security Status</label>
                <select className="input" disabled>
                  <option value="secure" selected>Secure (TLS/mTLS)</option>
                  <option value="insecure">Insecure (Dev Mode)</option>
                </select>
              </div>
            </div>
          </div>
        </div>

        {/* Security & Certificates */}
        <div className="card">
          <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
            <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Security & Certificates</h2>
            <div className="flex gap-2">
              <button className="btn-secondary text-sm">
                <RotateCcw className="w-4 h-4 mr-2" />
                Rotate Certs
              </button>
              <button className="btn-primary text-sm">
                <Download className="w-4 h-4 mr-2" />
                Export CA
              </button>
            </div>
          </div>
          <div className="p-6 space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="card p-4">
                <h4 className="font-medium text-surface-900 dark:text-white mb-2">Coordinator Certificate</h4>
                <div className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <span className="text-surface-500">Status</span>
                    <span className="badge badge-success">Valid</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-surface-500">Expires</span>
                    <span className="font-medium">2027-12-12</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-surface-500">Subject</span>
                    <span className="font-mono text-sm">CN=localhost</span>
                  </div>
                </div>
              </div>
              <div className="card p-4">
                <h4 className="font-medium text-surface-900 dark:text-white mb-2">CA Certificate</h4>
                <div className="space-y-2 text-sm">
                  <div className="flex justify-between">
                    <span className="text-surface-500">Status</span>
                    <span className="badge badge-success">Valid</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-surface-500">Expires</span>
                    <span className="font-medium">2036-12-12</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-surface-500">Subject</span>
                    <span className="font-mono text-sm">CN=NEURON Local CA</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-surface-500">Key Size</span>
                    <span className="font-medium">2048 bits</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Network & Discovery */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="card">
          <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
            <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Network Configuration</h2>
            <button className="btn-secondary text-sm">
              <Edit className="w-4 h-4 mr-2" />
              Edit
            </button>
          </div>
          <div className="p-6 space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="label">Bind Address</label>
                <input type="text" className="input" value="0.0.0.0:50051" readOnly />
              </div>
              <div>
                <label className="label">HTTP Address</label>
                <input type="text" className="input" value="127.0.0.1:8080" readOnly />
              </div>
              <div>
                <label className="label">mDNS Advertisement</label>
                <select className="input" disabled>
                  <option selected>Enabled</option>
                  <option>Disabled</option>
                </select>
              </div>
              <div>
                <label className="label">Discovery Interval</label>
                <input type="text" className="input" value="30 seconds" readOnly />
              </div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
            <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Discovered Clusters</h2>
            <button className="btn-secondary text-sm" onClick={() => {}}>
              <RotateCcw className="w-4 h-4 mr-2" />
              Scan
            </button>
          </div>
          <div className="p-6">
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>Name</th>
                    <th>Address</th>
                    <th>Version</th>
                    <th>Status</th>
                    <th>Last Seen</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td className="font-mono">Local Cluster</td>
                    <td>127.0.0.1:50051</td>
                    <td>0.13.0</td>
                    <td><span className="badge badge-success">Active</span></td>
                    <td>Just now</td>
                    <td>
                      <button className="btn-ghost btn-icon p-1" title="Join">
                        <Wifi className="w-4 h-4" />
                      </button>
                    </td>
                  </tr>
                  <tr>
                    <td colSpan={6} className="text-center py-8 text-surface-500">
                      No other clusters discovered on the network
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

export default Cluster
