import { useEffect } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { Layout } from './components/Layout'
import { Overview } from './pages/Overview'
import { Cluster } from './pages/Cluster'
import { Computers } from './pages/Computers'
import { Jobs } from './pages/Jobs'
import { Adapters } from './pages/Adapters'
import { Applications } from './pages/Applications'
import { Security } from './pages/Security'
import { Activity } from './pages/Activity'
import { Settings } from './pages/Settings'
import { Onboarding } from './pages/Onboarding'
import { WorkloadIntelligence } from './pages/WorkloadIntelligence'
import { DistributionControl } from './pages/DistributionControl'
import { Runtimes } from './pages/Runtimes'
import { Profile } from './pages/Profile'
import { HostSetup } from './pages/HostSetup'
import { WorkerConnection } from './pages/WorkerConnection'
import { WorkerDashboard } from './pages/WorkerDashboard'
import { useAppStore } from './store/appStore'
import neuronLogo from '../../../assets/branding/neuron-icon.png'

export function App() {
  const { isInitialized, initialize, isFirstRun } = useAppStore()

  useEffect(() => {
    initialize()
  }, [initialize])

  if (!isInitialized) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-[#0B0714]">
        <div className="flex flex-col items-center gap-4">
          <img
            src={neuronLogo}
            alt="NEURON logo"
            className="w-14 h-14 rounded-xl object-cover shadow-lg"
          />
          <h2 className="text-xl font-semibold text-white">NEURON Desktop</h2>
          <p className="text-[#A1A1AA]">Initializing...</p>
        </div>
      </div>
    )
  }

  if (isFirstRun) {
    return <Onboarding />
  }

  return (
    <Layout>
      <Routes>
        <Route path="/" element={<Navigate to="/overview" replace />} />
        <Route path="/overview" element={<Overview />} />
        <Route path="/cluster" element={<Cluster />} />
        <Route path="/computers" element={<Computers />} />
        <Route path="/jobs" element={<Jobs />} />
        <Route path="/adapters" element={<Adapters />} />
        <Route path="/applications" element={<Applications />} />
        <Route path="/workload-intelligence" element={<WorkloadIntelligence />} />
        <Route path="/distribution" element={<DistributionControl />} />
        <Route path="/activity" element={<Activity />} />
        <Route path="/security" element={<Security />} />
        <Route path="/settings" element={<Settings />} />
        <Route path="/profile" element={<Profile />} />
        <Route path="/host-setup" element={<HostSetup />} />
        <Route path="/worker-connection" element={<WorkerConnection />} />
        <Route path="/worker-dashboard" element={<WorkerDashboard />} />
        <Route path="/runtimes" element={<Runtimes />} />
        <Route path="*" element={<Navigate to="/overview" replace />} />
      </Routes>
    </Layout>
  )
}
