import { useState } from 'react'
import {
  ArrowRight,
  ArrowLeft,
  Check,
  Loader2,
  Server,
  Users,
  Shield,
  CheckCircle,
  AlertCircle,
  ShieldCheck,
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

const steps = [
  { id: 0, title: 'Welcome', description: 'Welcome to NEURON - your distributed computing platform' },
  { id: 1, title: 'Cluster Setup', description: 'Create a new cluster or join an existing one' },
  { id: 2, title: 'Security', description: 'Configure TLS certificates and security settings' },
  { id: 3, title: 'Host Worker', description: 'Set up local worker participation' },
  { id: 4, title: 'Complete', description: 'You\'re ready to start distributing workloads' },
]

export function Onboarding() {
  const {
    CreateCluster,
    JoinCluster,
    GetSettings,
    SaveSettings,
    StartHostWorker,
    StartWorker,
    addNotification,
  } = useAppStore()
  const [currentStep, setCurrentStep] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [formData, setFormData] = useState({
    clusterName: 'NEURON Cluster',
    clusterMode: 'create' as 'create' | 'join',
    coordinatorAddress: '',
    pairingCode: '',
    enableMtls: true,
    insecureDevMode: false,
    enableHostWorker: true,
    hostWorkerSlots: 2,
    hostWorkerTaskTypes: 'monte_carlo_pi,mandelbrot,batch-text-analysis-task',
    hostWorkerCpuPercent: 50,
  })

  const handleNext = async () => {
    if (currentStep < steps.length - 1) {
      setError(null)
      setCurrentStep(currentStep + 1)
    } else {
      await completeOnboarding()
    }
  }

  const handleBack = () => {
    setError(null)
    if (currentStep > 0) {
      setCurrentStep(currentStep - 1)
    }
  }

  const handleChange = (key: string, value: any) => {
    setError(null)
    setFormData((prev: typeof formData) => ({ ...prev, [key]: value }))
  }

  const completeOnboarding = async () => {
    setLoading(true)
    setError(null)
    try {
      if (formData.clusterMode === 'create') {
        await CreateCluster(formData.clusterName)
      } else {
        if (!formData.coordinatorAddress || !formData.pairingCode) {
          throw new Error('Coordinator address and pairing code are required')
        }
        await JoinCluster(formData.coordinatorAddress, formData.pairingCode)
      }

      // Save settings from the onboarding form
      const currentSettings = await GetSettings()
      await SaveSettings({
        ...currentSettings,
        theme: 'system',
        startMinimized: false,
        autoStart: false,
        closeToTray: true,
        notifications: true,
        checkUpdates: true,
        updateChannel: 'stable',
        hostWorkerEnabled: formData.enableHostWorker,
        hostWorkerSlots: formData.hostWorkerSlots,
        hostWorkerTaskTypes: formData.hostWorkerTaskTypes,
        hostWorkerCpuPercent: formData.hostWorkerCpuPercent,
        requireMtls: formData.enableMtls,
        insecureDevMode: formData.insecureDevMode,
      })

      addNotification({
        type: 'success',
        title: 'Setup Complete',
        message: `NEURON is now configured as a ${formData.clusterMode === 'create' ? 'cluster host' : 'cluster member'}`,
      })

      // Start worker if enabled (host worker for create mode, remote worker for join mode)
      if (formData.clusterMode === 'create' && formData.enableHostWorker) {
        try {
          await StartHostWorker()
        } catch (err: any) {
          addNotification({
            type: 'warning',
            title: 'Host Worker Start Failed',
            message: err?.message || 'Host worker could not be started automatically',
          })
        }
      } else if (formData.clusterMode === 'join') {
        try {
          await StartWorker(formData.coordinatorAddress, formData.pairingCode)
        } catch (err: any) {
          addNotification({
            type: 'warning',
            title: 'Worker Join Failed',
            message: err?.message || 'Worker could not join the cluster automatically',
          })
        }
      }
    } catch (err: any) {
      setError(err?.message || 'Setup failed')
      setLoading(false)
      return
    } finally {
      setLoading(false)
    }
  }

  const progress = ((currentStep + 1) / steps.length) * 100

  return (
    <div className="min-h-screen bg-surface-50 dark:bg-surface-950 flex flex-col">
      <div className="fixed top-0 left-0 right-0 h-1 bg-surface-200 dark:bg-surface-700 z-50">
        <div
          className="h-full bg-primary-600 transition-all duration-500 ease-out"
          style={{ width: `${progress}%` }}
        />
      </div>

      <div className="hidden md:flex justify-between px-8 py-6 bg-white dark:bg-surface-900 border-b border-surface-200 dark:border-surface-700">
        {steps.map((step, index) => (
          <div key={step.id} className="flex flex-col items-center flex-1 relative">
            {index < steps.length - 1 && (
              <div className="absolute top-4 left-1/2 w-full h-1 bg-surface-200 dark:bg-surface-700 z-0" />
            )}
            <div className={cn(
              'relative z-10 flex items-center justify-center w-8 h-8 rounded-full border-2 border-2 transition-all',
              index < currentStep ? 'bg-primary-600 border-primary-600 text-white' :
              index === currentStep ? 'bg-primary-600 border-primary-600 text-white' :
              'bg-white dark:bg-surface-900 border-surface-300 dark:border-surface-600 text-surface-400'
            )}>
              {index < currentStep ? (
                <Check className="w-5 h-5" />
              ) : (
                <span className="text-sm font-medium">{index + 1}</span>
              )}
            </div>
            <p className={cn(
              'mt-2 text-sm text-center font-medium',
              index <= currentStep ? 'text-surface-900 dark:text-white' : 'text-surface-500'
            )}>
              {step.title}
            </p>
          </div>
        ))}
      </div>

      <div className="flex-1 flex items-center justify-center p-4 md:p-8">
        <div className="w-full max-w-3xl">
          <div className="md:hidden mb-6 flex justify-between px-4">
            {steps.map((step, index) => (
              <div key={step.id} className={cn(
                'flex flex-col items-center flex-1 relative',
                index < steps.length - 1 && 'after:content-[""] after:absolute after:top-4 after:left-1/2 after:w-full after:h-0.5 after:bg-surface-200 dark:after:bg-surface-700 after:z-0'
              )}>
                <div className={cn(
                  'relative z-10 flex items-center justify-center w-8 h-8 rounded-full border-2 border-2 transition-all',
                  index < currentStep ? 'bg-primary-600 border-primary-600 text-white' :
                  index === currentStep ? 'bg-primary-600 border-primary-600 text-white' :
                  'bg-white dark:bg-surface-900 border-surface-300 dark:border-surface-600 text-surface-400'
                )}>
                  {index < currentStep ? (
                    <Check className="w-5 h-5" />
                  ) : (
                    <span className="text-sm font-medium">{index + 1}</span>
                  )}
                </div>
                <p className={cn(
                  'mt-1 text-xs text-center font-medium',
                  index <= currentStep ? 'text-surface-900 dark:text-white' : 'text-surface-500'
                )}>
                  {step.title}
                </p>
              </div>
            ))}
          </div>

          <div className="bg-white dark:bg-surface-900 rounded-2xl shadow-xl p-6 md:p-8 max-w-2xl w-full">
            <div className="text-center mb-8">
              <h1 className="text-2xl md:text-3xl font-bold text-surface-900 dark:text-white">
                {steps[currentStep].title}
              </h1>
              <p className="text-surface-600 dark:text-surface-400 mt-2">
                {steps[currentStep].description}
              </p>
            </div>

            {error && (
              <div className="mb-6 p-4 rounded-lg bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800">
                <div className="flex items-start gap-3">
                  <AlertCircle className="w-5 h-5 text-red-600 mt-0.5" />
                  <div>
                    <h4 className="font-medium text-red-800 dark:text-red-200">Setup Error</h4>
                    <p className="text-sm text-red-700 dark:text-red-300 mt-1">{error}</p>
                  </div>
                </div>
                <button
                  onClick={() => setError(null)}
                  className="mt-3 text-xs text-red-600 dark:text-red-400 hover:underline"
                >
                  Dismiss
                </button>
              </div>
            )}

            {currentStep === 0 && (
              <div className="space-y-6">
                <div className="text-center">
                  <div className="w-20 h-20 mx-auto mb-6 bg-primary-100 dark:bg-primary-900/30 rounded-2xl flex items-center justify-center">
                    <Server className="w-10 h-10 text-primary-600 dark:text-primary-400" />
                  </div>
                  <h2 className="text-xl font-semibold text-surface-900 dark:text-white">Welcome to NEURON</h2>
                  <p className="text-surface-600 dark:text-surface-400 mt-2 max-w-md mx-auto">
                    NEURON allows multiple computers to combine their computing resources
                    to execute distributed workloads. Let's get you set up in a few minutes.
                  </p>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-8">
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Server className="w-8 h-8 text-primary-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Create Cluster</h3>
                    <p className="text-sm text-surface-600 mt-1">Set up a new cluster on this machine</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Users className="w-8 h-8 text-green-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Join Cluster</h3>
                    <p className="text-sm text-surface-600 mt-1">Connect to an existing cluster</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Shield className="w-8 h-8 text-purple-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Secure by Default</h3>
                    <p className="text-sm text-surface-600 mt-1">TLS/mTLS encryption built-in</p>
                  </div>
                </div>
              </div>
            )}

            {currentStep === 1 && (
              <div className="space-y-6">
                <div>
                  <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Cluster Setup</h3>
                  <p className="text-surface-600 dark:text-surface-400 mb-6">
                    Choose how you want to set up your cluster
                  </p>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <button
                    onClick={() => handleChange('clusterMode', 'create')}
                    className={cn(
                      'p-6 rounded-xl border-2 transition-all text-left',
                      formData.clusterMode === 'create'
                        ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/30'
                        : 'border-surface-200 dark:border-surface-700 hover:border-primary-300'
                    )}
                  >
                    <div className="flex items-start gap-4">
                      <div className="p-3 bg-primary-100 dark:bg-primary-900/30 rounded-xl">
                        <Server className="w-6 h-6 text-primary-600 dark:text-primary-400" />
                      </div>
                      <div>
                        <h4 className="font-semibold text-surface-900 dark:text-white">Create New Cluster</h4>
                        <p className="text-sm text-surface-600 dark:text-surface-400 mt-1">
                          Set up a new NEURON cluster on this machine. This computer will act as the coordinator.
                        </p>
                      </div>
                    </div>
                  </button>
                  <button
                    onClick={() => handleChange('clusterMode', 'join')}
                    className={cn(
                      'p-6 rounded-xl border-2 transition-all text-left',
                      formData.clusterMode === 'join'
                        ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/30'
                        : 'border-surface-200 dark:border-surface-700 hover:border-primary-300'
                    )}
                  >
                    <div className="flex items-start gap-4">
                      <div className="p-3 bg-green-100 dark:bg-green-900/30 rounded-xl">
                        <Users className="w-6 h-6 text-green-600 dark:text-green-400" />
                      </div>
                      <div>
                        <h4 className="font-semibold text-surface-900 dark:text-white">Join Existing Cluster</h4>
                        <p className="text-sm text-surface-600 dark:text-surface-400 mt-1">
                          Connect to an existing NEURON cluster. You'll need the coordinator address and a pairing code.
                        </p>
                      </div>
                    </div>
                  </button>
                </div>

                {formData.clusterMode === 'create' && (
                  <div className="space-y-4 mt-4 p-4 bg-surface-50 dark:bg-surface-800/50 rounded-xl">
                    <h4 className="font-medium text-surface-900 dark:text-white mb-4">New Cluster Configuration</h4>
                    <div>
                      <label className="label">Cluster Name</label>
                      <input
                        type="text"
                        value={formData.clusterName}
                        onChange={(e) => handleChange('clusterName', e.target.value)}
                        className="input"
                        placeholder="My NEURON Cluster"
                      />
                    </div>
                    <div className="grid grid-cols-2 gap-4">
                      <div>
                        <label className="label">gRPC Port</label>
                        <input type="number" className="input" value="50051" readOnly />
                      </div>
                      <div>
                        <label className="label">HTTP Port</label>
                        <input type="number" className="input" value="8080" readOnly />
                      </div>
                    </div>
                    <div>
                      <label className="label">Database Path</label>
                      <input type="text" className="input" value="./data/neuron.db" readOnly />
                    </div>
                  </div>
                )}

                {formData.clusterMode === 'join' && (
                  <div className="space-y-4 mt-4 p-4 bg-surface-50 dark:bg-surface-800/50 rounded-xl">
                    <h4 className="font-medium text-surface-900 dark:text-white mb-4">Join Existing Cluster</h4>
                    <div>
                      <label className="label">Coordinator Address</label>
                      <input
                        type="text"
                        value={formData.coordinatorAddress}
                        onChange={(e) => handleChange('coordinatorAddress', e.target.value)}
                        className="input"
                        placeholder="192.168.1.10:50051"
                      />
                    </div>
                    <div>
                      <label className="label">Pairing Code</label>
                      <input
                        type="text"
                        value={formData.pairingCode}
                        onChange={(e) => handleChange('pairingCode', e.target.value)}
                        className="input"
                        placeholder="A1B2-C3D4-E5F6-G7H8"
                      />
                      <p className="text-sm text-surface-500 mt-1">Get this code from the cluster administrator</p>
                    </div>
                  </div>
                )}
              </div>
            )}

            {currentStep === 2 && (
              <div className="space-y-6">
                <div>
                  <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Security Configuration</h3>
                  <p className="text-surface-600 dark:text-surface-400 mb-6">
                    Configure TLS certificates and mutual authentication
                  </p>
                </div>

                <div className="space-y-4">
                  <div className="p-4 rounded-xl border-2 border-surface-200 dark:border-surface-700">
                    <div className="flex items-center justify-between">
                      <div>
                        <h4 className="font-medium text-surface-900 dark:text-white">Enable TLS/mTLS</h4>
                        <p className="text-sm text-surface-600 dark:text-surface-400">Enable TLS encryption for all network communication</p>
                      </div>
                      <input
                        type="checkbox"
                        checked={formData.enableMtls}
                        onChange={(e) => handleChange('enableMtls', e.target.checked)}
                        className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                      />
                    </div>
                  </div>

                  <div className="p-4 rounded-xl border-2 border-surface-200 dark:border-surface-700">
                    <div className="flex items-center justify-between">
                      <div>
                        <h4 className="font-medium text-surface-900 dark:text-white">Mutual TLS (mTLS)</h4>
                        <p className="text-sm text-surface-600 dark:text-surface-400">Require client certificates for all worker connections</p>
                      </div>
                      <input
                        type="checkbox"
                        checked={true}
                        onChange={() => {}}
                        disabled
                        className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                      />
                    </div>
                  </div>

                  <div className="p-4 rounded-xl border-2 border-yellow-200 dark:border-yellow-800 bg-yellow-50 dark:bg-yellow-900/20">
                    <div className="flex items-start gap-3">
                      <AlertCircle className="w-5 h-5 text-yellow-600 mt-0.5" />
                      <div>
                        <h4 className="font-medium text-yellow-800 dark:text-yellow-200">Insecure Development Mode</h4>
                        <p className="text-sm text-yellow-700 dark:text-yellow-300 mt-1">
                          Disable TLS for local development. NOT recommended for production.
                        </p>
                      </div>
                    </div>
                    <label className="flex items-center gap-2 mt-3 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={formData.insecureDevMode}
                        onChange={(e) => handleChange('insecureDevMode', e.target.checked)}
                        className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                      />
                      <span className="text-sm text-yellow-700 dark:text-yellow-300">Enable Insecure Dev Mode (NOT for production)</span>
                    </label>
                  </div>
                </div>

                <div className="p-4 bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-xl">
                  <div className="flex items-start gap-3">
                    <ShieldCheck className="w-5 h-5 text-blue-600 mt-0.5" />
                    <div>
                      <h4 className="font-medium text-blue-800 dark:text-blue-200">Automatic Certificate Management</h4>
                      <p className="text-sm text-blue-700 dark:text-blue-300 mt-1">
                        NEURON will automatically generate and manage self-signed certificates for development.
                        For production, you can provide your own CA-signed certificates.
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            )}

            {currentStep === 3 && (
              <div className="space-y-6">
                <div>
                  <h3 className="text-lg font-semibold text-surface-900 dark:text-white mb-4">Host Worker Participation</h3>
                  <p className="text-surface-600 dark:text-surface-400 mb-6">
                    Run a worker on this machine to contribute compute resources to the cluster
                  </p>
                </div>

                <div className="space-y-4">
                  <div className="p-4 rounded-xl border-2 border-surface-200 dark:border-surface-700">
                    <div className="flex items-center justify-between">
                      <div>
                        <h4 className="font-medium text-surface-900 dark:text-white">Enable Host Worker</h4>
                        <p className="text-sm text-surface-600 dark:text-surface-400">Run a worker on this machine to contribute compute resources</p>
                      </div>
                      <input
                        type="checkbox"
                        checked={formData.enableHostWorker}
                        onChange={(e) => handleChange('enableHostWorker', e.target.checked)}
                        className="rounded border-surface-300 text-primary-600 focus:ring-primary-500"
                      />
                    </div>
                  </div>

                  {formData.enableHostWorker && (
                    <div className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div>
                          <label className="label">Execution Slots</label>
                          <input
                            type="number"
                            min="1"
                            max="64"
                            value={formData.hostWorkerSlots}
                            onChange={(e) => handleChange('hostWorkerSlots', parseInt(e.target.value) || 1)}
                            className="input"
                          />
                          <p className="text-sm text-surface-500 mt-1">Number of concurrent tasks this worker can execute</p>
                        </div>
                        <div>
                          <label className="label">Max CPU Usage (%)</label>
                          <input
                            type="number"
                            min="10"
                            max="100"
                            value={formData.hostWorkerCpuPercent}
                            onChange={(e) => handleChange('hostWorkerCpuPercent', parseInt(e.target.value) || 50)}
                            className="input"
                          />
                          <p className="text-sm text-surface-500 mt-1">Maximum CPU percentage for host worker tasks</p>
                        </div>
                      </div>
                      <div>
                        <label className="label">Supported Task Types</label>
                        <input
                          type="text"
                          value={formData.hostWorkerTaskTypes}
                          onChange={(e) => handleChange('hostWorkerTaskTypes', e.target.value)}
                          className="input"
                          placeholder="monte_carlo_pi,mandelbrot,batch-text-analysis-task"
                        />
                        <p className="text-sm text-surface-500 mt-1">Comma-separated list of task types this worker can execute</p>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            )}

            {currentStep === 4 && (
              <div className="text-center space-y-8">
                <div className="w-24 h-24 mx-auto mb-6 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center">
                  <CheckCircle className="w-12 h-12 text-green-600 dark:text-green-400" />
                </div>
                <h2 className="text-2xl font-bold text-surface-900 dark:text-white">You're All Set!</h2>
                <p className="text-surface-600 dark:text-surface-400 max-w-md mx-auto">
                  NEURON is now configured and ready to use. Your cluster is ready to distribute workloads.
                </p>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-8">
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Server className="w-8 h-8 text-primary-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Coordinator Running</h3>
                    <p className="text-sm text-surface-600 mt-1">Ready to accept workloads</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Users className="w-8 h-8 text-green-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Host Worker Active</h3>
                    <p className="text-sm text-surface-600 mt-1">Contributing compute resources</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface-50 dark:bg-surface-800/50 text-center">
                    <Shield className="w-8 h-8 text-purple-600 mx-auto mb-2" />
                    <h3 className="font-semibold">Security Enabled</h3>
                    <p className="text-sm text-surface-600 mt-1">TLS/mTLS protecting all traffic</p>
                  </div>
                </div>

                <div className="mt-8 p-4 bg-surface-50 dark:bg-surface-800/50 rounded-xl">
                  <h4 className="font-medium text-surface-900 dark:text-white mb-2">What's Next?</h4>
                  <ul className="space-y-2 text-sm text-surface-600 dark:text-surface-400 text-left max-w-md mx-auto">
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Submit your first workload from the Jobs page</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Add more workers from other computers</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Explore adapters for specialized workloads</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Monitor activity and performance in the dashboard</li>
                  </ul>
                </div>
              </div>
            )}
          </div>

          <div className="flex items-center justify-between pt-6 border-t border-surface-200 dark:border-surface-700">
            <button
              onClick={handleBack}
              disabled={currentStep === 0 || loading}
              className="btn-secondary"
            >
              <ArrowLeft className="w-4 h-4 mr-2" />
              Back
            </button>
            <div className="flex-1" />
            {currentStep < steps.length - 1 ? (
              <button
                onClick={handleNext}
                disabled={loading}
                className="btn-primary"
              >
                Next
                <ArrowRight className="w-4 h-4 ml-2" />
              </button>
            ) : (
              <button
                onClick={handleNext}
                disabled={loading}
                className="btn-primary"
              >
                {loading ? (
                  <>
                    <Loader2 className="w-4 h-4 animate-spin mr-2" />
                    Completing...
                  </>
                ) : (
                  <>
                    Finish Setup
                    <CheckCircle className="w-4 h-4 ml-2" />
                  </>
                )}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

export default Onboarding
