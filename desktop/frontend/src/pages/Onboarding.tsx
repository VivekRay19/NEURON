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
} from 'lucide-react'
import { useAppStore } from '../store/appStore'
import { cn } from '../lib/utils'

const steps = [
  { id: 0, title: 'Welcome', description: 'Welcome to NEURON' },
  { id: 1, title: 'Role', description: 'Choose your role' },
  { id: 2, title: 'Setup', description: 'Configure your setup' },
  { id: 3, title: 'Complete', description: 'You\'re ready to start' },
]

export function Onboarding() {
  const {
    CreateCluster,
    JoinCluster,
    GetSettings,
    SaveSettings,
    StartHostWorker,
    addNotification,
  } = useAppStore()
  
  const [currentStep, setCurrentStep] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [formData, setFormData] = useState({
    role: 'host' as 'host' | 'worker',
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
    <div className="min-h-screen bg-background flex flex-col">
      {/* Background decorative elements */}
      <div className="absolute inset-0 -z-10 opacity-30 pointer-events-none">
        <div className="absolute top-0 left-1/4 w-96 h-96 bg-primary/20 rounded-full blur-3xl" />
        <div className="absolute bottom-0 right-1/4 w-96 h-96 bg-primary-dark/20 rounded-full blur-3xl" />
        {/* Neural network lines */}
        <svg className="absolute inset-0 w-full h-full opacity-10" viewBox="0 0 1440 900" preserveAspectRatio="none">
          <defs>
            <linearGradient id="neuralGradient" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#A855F7" stopOpacity="0.5"/>
              <stop offset="100%" stopColor="#7C3AED" stopOpacity="0.3"/>
            </linearGradient>
            </defs>
            {/* Neural network paths */}
            <path d="M200,400 Q400,200 600,400 Q800,600 1000,400 Q1200,200 1400,400" stroke="url(#neuralGradient)" strokeWidth="1.5" fill="none" strokeLinecap="round" strokeLinejoin="round"/>
            <path d="M100,600 Q300,500 500,600 Q700,700 900,600 Q1100,500 1300,600" stroke="url(#neuralGradient)" strokeWidth="1" fill="none" strokeLinecap="round" strokeLinejoin="round" opacity="0.5"/>
            {/* Nodes */}
            <circle cx="200" cy="400" r="4" fill="#A855F7" opacity="0.8"/>
            <circle cx="400" cy="200" r="3" fill="#C084FC" opacity="0.6"/>
            <circle cx="600" cy="400" r="4" fill="#A855F7" opacity="0.8"/>
            <circle cx="800" cy="600" r="3" fill="#C084FC" opacity="0.6"/>
            <circle cx="1000" cy="400" r="4" fill="#A855F7" opacity="0.8"/>
            <circle cx="1200" cy="200" r="3" fill="#C084FC" opacity="0.6"/>
            <circle cx="1400" cy="400" r="4" fill="#A855F7" opacity="0.8"/>
            <circle cx="300" cy="500" r="3" fill="#C084FC" opacity="0.5"/>
            <circle cx="500" cy="600" r="4" fill="#A855F7" opacity="0.7"/>
            <circle cx="700" cy="700" r="3" fill="#C084FC" opacity="0.5"/>
            <circle cx="900" cy="600" r="4" fill="#A855F7" opacity="0.7"/>
            <circle cx="1100" cy="500" r="3" fill="#C084FC" opacity="0.5"/>
            <circle cx="1300" cy="600" r="4" fill="#A855F7" opacity="0.7"/>
          </svg>
        </div>

      {/* Progress Bar */}
      <div className="fixed top-0 left-0 right-0 h-1 bg-border z-50">
        <div
          className="h-full bg-primary transition-all duration-500 ease-out"
          style={{ width: `${progress}%` }}
        />
      </div>

      {/* Step Indicator */}
      <div className="hidden md:flex justify-between px-8 py-6 bg-surface border-b border-border">
        {steps.map((step, index) => (
          <div key={step.id} className="flex flex-col items-center flex-1 relative">
            {index < steps.length - 1 && (
              <div className="absolute top-4 left-1/2 w-full h-[1px] bg-border z-0" />
            )}
            <div className={cn(
              'relative z-10 flex items-center justify-center w-8 h-8 rounded-full border-2 transition-all',
              index < currentStep
                ? 'bg-primary border-primary text-white'
                : index === currentStep
                ? 'bg-primary border-primary text-white'
                : 'bg-surface border-border text-text-secondary'
            )}>
              {index < currentStep ? (
                <Check className="w-5 h-5" />
              ) : (
                <span className="text-sm font-medium">{index + 1}</span>
              )}
            </div>
            <p className={cn(
              'mt-2 text-sm text-center font-medium',
              index <= currentStep ? 'text-text-primary' : 'text-text-muted'
            )}>
              {step.title}
            </p>
          </div>
        ))}
      </div>

      <div className="flex-1 flex items-center justify-center p-4 md:p-8">
        <div className="w-full max-w-3xl">
          {/* Stepper (Mobile) */}
          <div className="md:hidden mb-6 flex justify-between px-4">
            {steps.map((step, index) => (
              <div key={step.id} className="flex flex-col items-center flex-1 relative">
                {index < steps.length - 1 && (
                  <div className="absolute top-4 left-1/2 w-full h-[1px] bg-border z-0" />
                )}
                <div className={cn(
                  'relative z-10 flex items-center justify-center w-8 h-8 rounded-full border-2 transition-all',
                  index < currentStep
                    ? 'bg-primary border-primary text-white'
                    : index === currentStep
                    ? 'bg-primary border-primary text-white'
                    : 'bg-surface border-border text-text-secondary'
                )}>
                  {index < currentStep ? (
                    <Check className="w-5 h-5" />
                  ) : (
                    <span className="text-sm font-medium">{index + 1}</span>
                  )}
                </div>
                <p className={cn(
                  'mt-1 text-xs text-center font-medium',
                  index <= currentStep ? 'text-text-primary' : 'text-text-muted'
                )}>
                  {step.title}
                </p>
              </div>
            ))}
          </div>

          <div className="bg-surface rounded-2xl shadow-2xl p-6 md:p-8 max-w-2xl w-full border border-border">
            <div className="text-center mb-8">
              <h1 className="text-2xl md:text-3xl font-bold text-text-primary">
                {steps[currentStep].title}
              </h1>
              <p className="text-text-secondary mt-2">
                {steps[currentStep].description}
              </p>
            </div>

            {error && (
              <div className="mb-6 p-4 rounded-lg bg-red-900/20 border border-red-500/30">
                <div className="flex items-start gap-3">
                  <AlertCircle className="w-5 h-5 text-red-500 mt-0.5" />
                  <div>
                    <h4 className="font-medium text-red-400">Setup Error</h4>
                    <p className="text-sm text-red-300 mt-1">{error}</p>
                  </div>
                </div>
                <button
                  onClick={() => setError(null)}
                  className="mt-3 text-xs text-red-400 hover:underline"
                >
                  Dismiss
                </button>
              </div>
            )}

            {/* Step 0: Welcome */}
            {currentStep === 0 && (
              <div className="space-y-6">
                <div className="text-center">
                  <div className="w-24 h-24 mx-auto mb-6 bg-primary/20 rounded-2xl flex items-center justify-center">
                    <Server className="w-10 h-10 text-primary" />
                  </div>
                  <h2 className="text-xl font-semibold text-text-primary">Welcome to NEURON</h2>
                  <p className="text-text-secondary mt-2 max-w-md mx-auto">
                    NEURON allows multiple computers to combine their computing resources
                    to execute distributed workloads. Let's get you set up in a few minutes.
                  </p>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-8">
                  <button
                    onClick={() => handleChange('role', 'host')}
                    className={cn(
                      'p-4 rounded-xl text-center border transition-colors cursor-pointer',
                      formData.role === 'host'
                        ? 'border-primary bg-primary/10'
                        : 'border-border hover:bg-hover-bg'
                    )}
                  >
                    <div className="flex items-center justify-center gap-2 mb-3">
                      <Server className="w-8 h-8 text-primary" />
                      <span className="text-sm font-medium text-text-primary">Host</span>
                    </div>
                    <h3 className="font-semibold text-text-primary">Create Cluster</h3>
                    <p className="text-sm text-text-secondary mt-1">Set up a new cluster on this machine</p>
                  </button>
                  <button
                    onClick={() => handleChange('role', 'worker')}
                    className={cn(
                      'p-4 rounded-xl text-center border transition-colors cursor-pointer',
                      formData.role === 'worker'
                        ? 'border-worker-role bg-green-500/10'
                        : 'border-border hover:bg-hover-bg'
                    )}
                  >
                    <div className="flex items-center justify-center gap-2 mb-3">
                      <Users className="w-8 h-8 text-worker-role" />
                      <span className="text-sm font-medium text-text-primary">Worker</span>
                    </div>
                    <h3 className="font-semibold text-text-primary">Join Cluster</h3>
                    <p className="text-sm text-text-secondary mt-1">Connect to an existing cluster</p>
                  </button>
                </div>
              </div>
            )}

            {/* Step 1: Role Selection / Cluster Setup */}
            {currentStep === 1 && (
              <div className="space-y-6">
                <div>
                  <h3 className="text-lg font-semibold text-text-primary mb-4">Cluster Setup</h3>
                  <p className="text-text-secondary mb-6">
                    Choose how you want to set up your cluster
                  </p>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <button
                    onClick={() => handleChange('clusterMode', 'create')}
                    className={cn(
                      'p-6 rounded-xl border-2 transition-all text-left',
                      formData.clusterMode === 'create'
                        ? 'border-primary bg-primary/10'
                        : 'border-border hover:border-primary'
                    )}
                  >
                    <div className="flex items-start gap-4">
                      <div className="p-3 bg-primary/20 rounded-xl">
                        <Server className="w-6 h-6 text-primary" />
                      </div>
                      <div>
                        <h4 className="font-semibold text-text-primary">Create New Cluster</h4>
                        <p className="text-sm text-text-secondary mt-1">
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
                        ? 'border-primary bg-primary/10'
                        : 'border-border hover:border-primary'
                    )}
                  >
                    <div className="flex items-start gap-4">
                      <div className="p-3 bg-worker-role/20 rounded-xl">
                        <Users className="w-6 h-6 text-worker-role" />
                      </div>
                      <div>
                        <h4 className="font-semibold text-text-primary">Join Existing Cluster</h4>
                        <p className="text-sm text-text-secondary mt-1">
                          Connect to an existing NEURON cluster. You'll need the coordinator address and a pairing code.
                        </p>
                      </div>
                    </div>
                  </button>
                </div>

                {formData.clusterMode === 'create' && (
                  <div className="space-y-4 mt-4 p-4 bg-surface rounded-xl border border-border">
                    <h4 className="font-medium text-text-primary mb-4">New Cluster Configuration</h4>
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
                  </div>
                )}

                {formData.clusterMode === 'join' && (
                  <div className="space-y-4 mt-4 p-4 bg-surface rounded-xl border border-border">
                    <h4 className="font-medium text-text-primary mb-4">Join Existing Cluster</h4>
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
                      <p className="text-sm text-text-secondary mt-1">Get this code from the cluster administrator</p>
                    </div>
                  </div>
                )}
              </div>
            )}

            {/* Step 2: Setup */}
            {currentStep === 2 && (
              <div className="space-y-6">
                <div>
                  <h3 className="text-lg font-semibold text-text-primary mb-4">Host Worker Participation</h3>
                  <p className="text-text-secondary mb-6">
                    Run a worker on this machine to contribute compute resources to the cluster
                  </p>
                </div>

                <div className="space-y-4">
                  <div className="p-4 rounded-xl border border-border">
                    <div className="flex items-center justify-between">
                      <div>
                        <h4 className="font-medium text-text-primary">Enable Host Worker</h4>
                        <p className="text-sm text-text-secondary">Run a worker on this machine to contribute compute resources</p>
                      </div>
                      <input
                        type="checkbox"
                        checked={formData.enableHostWorker}
                        onChange={(e) => handleChange('enableHostWorker', e.target.checked)}
                        className="w-5 h-5 rounded border-border text-primary focus:ring-primary"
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
                          <p className="text-sm text-text-secondary mt-1">Number of concurrent tasks this worker can execute</p>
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
                          <p className="text-sm text-text-secondary mt-1">Maximum CPU percentage for host worker tasks</p>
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
                        <p className="text-sm text-text-secondary mt-1">Comma-separated list of task types this worker can execute</p>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            )}

            {/* Step 3: Complete */}
            {currentStep === 3 && (
              <div className="text-center space-y-8">
                <div className="w-24 h-24 mx-auto mb-6 bg-green-500/20 rounded-full flex items-center justify-center">
                  <CheckCircle className="w-12 h-12 text-green-500" />
                </div>
                <h2 className="text-2xl font-bold text-text-primary">You're All Set!</h2>
                <p className="text-text-secondary max-w-md mx-auto">
                  NEURON is now configured and ready to use. Your cluster is ready to distribute workloads.
                </p>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-8">
                  <div className="p-4 rounded-xl bg-surface text-center border border-border">
                    <Server className="w-8 h-8 text-primary mx-auto mb-2" />
                    <h3 className="font-semibold text-text-primary">Coordinator Running</h3>
                    <p className="text-sm text-text-secondary mt-1">Ready to accept workloads</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface text-center border border-border">
                    <Users className="w-8 h-8 text-worker-role mx-auto mb-2" />
                    <h3 className="font-semibold text-text-primary">Host Worker Active</h3>
                    <p className="text-sm text-text-secondary mt-1">Contributing compute resources</p>
                  </div>
                  <div className="p-4 rounded-xl bg-surface text-center border border-border">
                    <Shield className="w-8 h-8 text-primary mx-auto mb-2" />
                    <h3 className="font-semibold text-text-primary">Security Enabled</h3>
                    <p className="text-sm text-text-secondary mt-1">TLS/mTLS protecting all traffic</p>
                  </div>
                </div>

                <div className="mt-8 p-4 bg-surface rounded-xl border border-border">
                  <h4 className="font-medium text-text-primary mb-2">What's Next?</h4>
                  <ul className="space-y-2 text-sm text-text-secondary text-left max-w-md mx-auto">
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Submit your first workload from the Jobs page</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Add more workers from other computers</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Explore adapters for specialized workloads</li>
                    <li className="flex items-center gap-2"><CheckCircle className="w-4 h-4 text-green-500" /> Monitor activity and performance in the dashboard</li>
                  </ul>
                </div>
              </div>
            )}

            <div className="flex items-center justify-between pt-6 border-t border-border">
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
    </div>
  )
}

export default Onboarding