import { useEffect, useState } from 'react'
import {
  Shield,
  Key,
  AlertTriangle,
  CheckCircle,
  XCircle,
  Loader2,
  ShieldCheck,
  Activity,
  Eye,
  RotateCcw,
  Download,
  Users,
} from 'lucide-react'
import { cn, getStatusColor, getStatusIcon } from '../lib/utils'

export function Security() {
  const [status, setStatus] = useState<any>(null)
  const [auditEvents, setAuditEvents] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [selectedTab, setSelectedTab] = useState<'overview' | 'certificates' | 'workers' | 'adapters' | 'audit'>('overview')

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
      const mockStatus = {
        tls: {
          enabled: true,
          mtls: true,
          dev_mode: false,
          cert_file: './certs/coordinator.crt',
          ca_file: './certs/ca.crt',
        },
        workers: [
          { worker_id: 'host-worker', status: 'ONLINE', cert_verified: true },
          { worker_id: 'worker-1', status: 'ONLINE', cert_verified: true },
          { worker_id: 'worker-2', status: 'OFFLINE', cert_verified: false },
        ],
        adapters: [
          { id: 'com.neuron.example.batch-text-analysis', version: '1.0.0', trusted: true, permissions: ['submit_workloads', 'read_input_assets', 'remote_execution'] },
          { id: 'com.neuron.builtin.monte-carlo-pi', version: '1.0.0', trusted: true, permissions: ['submit_workloads', 'remote_execution'] },
          { id: 'com.neuron.builtin.mandelbrot', version: '1.0.0', trusted: true, permissions: ['submit_workloads', 'remote_execution'] },
        ],
        audit_enabled: true,
      }
      setStatus(mockStatus)

      // Mock audit events
      const mockAuditEvents = [
        { event_id: 'evt-1', timestamp: Date.now() - 3600000, actor: 'admin', actor_type: 'admin', action: 'login', target: 'dashboard', success: true, source_ip: '127.0.0.1' },
        { event_id: 'evt-2', timestamp: Date.now() - 7200000, actor: 'worker-1', actor_type: 'worker', action: 'worker_enroll', target: 'cluster:main', success: true, source_ip: '192.168.1.10' },
        { event_id: 'evt-3', timestamp: Date.now() - 10800000, actor: 'admin', actor_type: 'admin', action: 'adapter_trust_change', target: 'adapter:com.neuron.example.batch-text-analysis', success: true, reason: 'Enabled adapter' },
        { event_id: 'evt-4', timestamp: Date.now() - 14400000, actor: 'unknown', actor_type: 'worker', action: 'tls_auth_fail', target: 'coordinator', success: false, reason: 'Certificate expired', source_ip: '192.168.1.50' },
      ]
      setAuditEvents(mockAuditEvents)
    } catch (error) {
      console.error('Failed to load security data:', error)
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
          <h1 className="text-2xl font-bold text-surface-900 dark:text-white">Security Center</h1>
          <p className="text-surface-500 mt-1">Manage certificates, authentication, and audit logs</p>
        </div>
        <div className="flex items-center gap-2">
          <button onClick={handleRefresh} disabled={refreshing} className="btn-secondary">
            <Loader2 className={cn('w-4 h-4', refreshing && 'animate-spin')} />
            Refresh
          </button>
        </div>
      </div>

      {/* Tabs */}
      <div className="border-b border-surface-200 dark:border-surface-700">
        <nav className="flex gap-1 px-1" aria-label="Security tabs">
          {[
            { id: 'overview', label: 'Overview', icon: Shield },
            { id: 'certificates', label: 'Certificates', icon: Key },
            { id: 'workers', label: 'Worker Certs', icon: Users },
            { id: 'adapters', label: 'Adapters', icon: Shield },
            { id: 'audit', label: 'Audit Log', icon: Activity },
          ].map((tab) => (
            <button
              key={tab.id}
              onClick={() => setSelectedTab(tab.id as any)}
              className={cn(
                'flex items-center gap-2 px-4 py-3 text-sm font-medium rounded-lg transition-colors border-b-2 -mb-px',
                selectedTab === tab.id
                  ? 'border-primary-600 text-primary-600 dark:text-primary-400'
                  : 'text-surface-500 hover:text-surface-700 hover:bg-surface-50 dark:hover:bg-surface-800'
              )}
            >
              <tab.icon className="w-5 h-5" />
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {/* Tab Content */}
      <div className="animate-in">
        {selectedTab === 'overview' && (
          <div className="space-y-6">
            {/* Security Status Cards */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              <div className="card p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-surface-500 dark:text-surface-400">TLS Status</p>
                    <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                      {status?.tls?.enabled ? 'Enabled' : 'Disabled'}
                    </p>
                  </div>
                  <div className={cn('p-3 rounded-xl', status?.tls?.enabled ? 'bg-green-100 dark:bg-green-900/30' : 'bg-red-100 dark:bg-red-900/30')}>
                    <Shield className={cn('w-6 h-6', status?.tls?.enabled ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400')} />
                  </div>
                </div>
              </div>
              <div className="card p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-surface-500 dark:text-surface-400">Mutual TLS</p>
                    <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                      {status?.tls?.mtls ? 'Enabled' : 'Disabled'}
                    </p>
                  </div>
                  <div className={cn('p-3 rounded-xl', status?.tls?.mtls ? 'bg-green-100 dark:bg-green-900/30' : 'bg-yellow-100 dark:bg-yellow-900/30')}>
                    <Key className={cn('w-6 h-6', status?.tls?.mtls ? 'text-green-600 dark:text-green-400' : 'text-yellow-600 dark:text-yellow-400')} />
                  </div>
                </div>
              </div>
              <div className="card p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-surface-500 dark:text-surface-400">Dev Mode</p>
                    <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                      {status?.tls?.dev_mode ? 'Enabled' : 'Disabled'}
                    </p>
                  </div>
                  <div className={cn('p-3 rounded-xl', status?.tls?.dev_mode ? 'bg-yellow-100 dark:bg-yellow-900/30' : 'bg-green-100 dark:bg-green-900/30')}>
                    <AlertTriangle className={cn('w-6 h-6', status?.tls?.dev_mode ? 'text-yellow-600 dark:text-yellow-400' : 'text-green-600 dark:text-green-400')} />
                  </div>
                </div>
              </div>
              <div className="card p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-surface-500 dark:text-surface-400">Audit Logging</p>
                    <p className="text-2xl font-bold text-surface-900 dark:text-white mt-1">
                      {status?.audit_enabled ? 'Enabled' : 'Disabled'}
                    </p>
                  </div>
                  <div className={cn('p-3 rounded-xl', status?.audit_enabled ? 'bg-green-100 dark:bg-green-900/30' : 'bg-red-100 dark:bg-red-900/30')}>
                    <Activity className={cn('w-6 h-6', status?.audit_enabled ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400')} />
                  </div>
                </div>
              </div>
            </div>

            {/* Certificate Details */}
            <div className="card">
              <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Certificate Details</h2>
                <div className="flex gap-2">
                  <button className="btn-secondary">
                    <RotateCcw className="w-4 h-4 mr-2" />
                    Rotate Certificates
                  </button>
                  <button className="btn-primary">
                    <Download className="w-4 h-4 mr-2" />
                    Export CA
                  </button>
                </div>
              </div>
              <div className="p-6 space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="card p-4 border-l-4 border-green-500">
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
                      <div className="flex justify-between">
                        <span className="text-surface-500">Issuer</span>
                        <span className="font-mono text-sm">CN=NEURON Local CA</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-surface-500">SANs</span>
                        <span className="font-mono text-sm">localhost, 127.0.0.1</span>
                      </div>
                    </div>
                  </div>
                  <div className="card p-4 border-l-4 border-blue-500">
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

            {/* Worker Certificates */}
            <div className="card">
              <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Worker Certificates</h2>
                <button className="btn-secondary">
                  <RotateCcw className="w-4 h-4 mr-2" />
                  Rotate Selected
                </button>
              </div>
              <div className="p-6">
                <div className="table-container">
                  <table className="table">
                    <thead>
                      <tr>
                        <th>Worker ID</th>
                        <th>Status</th>
                        <th>Certificate Status</th>
                        <th>Expires</th>
                        <th>Last Verified</th>
                        <th>Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {status?.workers?.map((worker: any) => (
                        <tr key={worker.worker_id}>
                          <td className="font-mono text-sm">{worker.worker_id}</td>
                          <td>
                            <span className={cn('badge', getStatusColor(worker.status))}>
                              {getStatusIcon(worker.status)}
                              {worker.status}
                            </span>
                          </td>
                          <td>
                            <span className={cn('badge', worker.cert_verified ? 'badge-success' : 'badge-error')}>
                              {worker.cert_verified ? <CheckCircle className="w-4 h-4" /> : <XCircle className="w-4 h-4" />}
                              {worker.cert_verified ? 'Verified' : 'Invalid'}
                            </span>
                          </td>
                          <td>2027-12-12</td>
                          <td>2 hours ago</td>
                          <td>
                            <button className="btn-ghost btn-icon p-1.5" title="View Certificate">
                              <Eye className="w-4 h-4" />
                            </button>
                            <button className="btn-ghost btn-icon p-1.5 text-yellow-600 hover:text-yellow-700" title="Rotate Certificate">
                              <RotateCcw className="w-4 h-4" />
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            {/* Adapter Trust */}
            <div className="card">
              <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Adapter Trust & Permissions</h2>
                <button className="btn-secondary">
                  <ShieldCheck className="w-4 h-4 mr-2" />
                  Manage Permissions
                </button>
              </div>
              <div className="p-6">
                <div className="table-container">
                  <table className="table">
                    <thead>
                      <tr>
                        <th>Adapter</th>
                        <th>Version</th>
                        <th>Trust Level</th>
                        <th>Enabled</th>
                        <th>Permissions</th>
                        <th>Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {status?.adapters?.map((adapter: any) => (
                        <tr key={adapter.id}>
                          <td className="font-mono text-sm">{adapter.id}</td>
                          <td>{adapter.version}</td>
                          <td>
                            <span className={cn('badge', adapter.trusted ? 'badge-success' : 'badge-neutral')}>
                              {adapter.trusted ? 'Trusted' : 'Untrusted'}
                            </span>
                          </td>
                          <td>
                            <label className="flex items-center gap-2 cursor-pointer">
                              <input type="checkbox" checked={adapter.trusted} className="rounded border-surface-300 text-primary-600 focus:ring-primary-500" onChange={() => {}} />
                              <span className="text-sm text-surface-600">Enabled</span>
                            </label>
                          </td>
                          <td>
                            <div className="flex flex-wrap gap-1">
                              {adapter.permissions.map((perm: string) => (
                                <span key={perm} className="badge badge-info text-xs">{perm}</span>
                              ))}
                            </div>
                          </td>
                          <td>
                            <button className="btn-ghost btn-icon p-1.5" title="Manage Permissions">
                              <ShieldCheck className="w-4 h-4" />
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            {/* Audit Log */}
            <div className="card">
              <div className="p-6 border-b border-surface-200 dark:border-surface-700 flex items-center justify-between">
                <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Audit Log</h2>
                <div className="flex gap-2">
                  <button className="btn-secondary text-sm" onClick={() => {}}>
                    <Loader2 className="w-4 h-4 mr-2" />
                    Refresh
                  </button>
                  <button className="btn-primary text-sm">
                    <Download className="w-4 h-4 mr-2" />
                    Export
                  </button>
                </div>
              </div>
              <div className="p-6">
                <div className="table-container">
                  <table className="table">
                    <thead>
                      <tr>
                        <th>Time</th>
                        <th>Actor</th>
                        <th>Action</th>
                        <th>Target</th>
                        <th>Result</th>
                        <th>Details</th>
                      </tr>
                    </thead>
                    <tbody>
                      {auditEvents.map((event: any) => (
                        <tr key={event.event_id}>
                          <td className="text-sm font-mono">{new Date(event.timestamp).toLocaleString()}</td>
                          <td>
                            <span className={cn('badge', event.actor_type === 'admin' ? 'badge-info' : 'badge-neutral')}>
                              {event.actor} ({event.actor_type})
                            </span>
                          </td>
                          <td className="font-medium">{event.action.replace(/_/g, ' ')}</td>
                          <td className="font-mono text-sm">{event.target}</td>
                          <td>
                            <span className={cn('badge', event.success ? 'badge-success' : 'badge-error')}>
                              {event.success ? 'Success' : 'Failed'}
                            </span>
                          </td>
                          <td className="text-sm text-surface-500 max-w-xs truncate">{event.reason || '-'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default Security
