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

export function App() {
  const { isInitialized, initialize, isFirstRun } = useAppStore()

  useEffect(() => {
    initialize()
  }, [initialize])

  if (!isInitialized) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-[#0B0714]">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 bg-gradient-to-br from-[#A855F7] to-[#7C3AED] rounded-xl flex items-center justify-center">
            <svg className="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M4 7a2 2 0 012-2h2a2 2 0 012 2v6a2 2 0 01-2 2H6a2 2 0 01-2-2V7zm0 0a2 2 0 012-2h2a2 2 0 012 2v6a2 2 0 01-2 2H6a2 2 0 01-2-2V7zM12 7a2 2 0 012-2h2a2 2 0 012 2v6a2 2 0 01-2 2h-2a2 2 0 01-2-2V7zM16 21v-2a4 4 0 00-4-4H5a4 4 0 00-4 4v2" />
            </svg>
          </div>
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
