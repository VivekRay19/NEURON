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
import { useAppStore } from './store/appStore'

export function App() {
  const { isInitialized, initialize, isFirstRun } = useAppStore()

  useEffect(() => {
    initialize()
  }, [initialize])

  if (!isInitialized) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-surface-50">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 border-4 border-primary-500 border-t-transparent rounded-full animate-spin"></div>
          <p className="text-surface-600">Initializing NEURON...</p>
        </div>
      </div>
    )
  }

  if (isFirstRun) {
    return <Onboarding />
  }

  return (
    <Routes>
      <Route path="/" element={<Layout />}>
        <Route index element={<Navigate to="/overview" replace />} />
        <Route path="overview" element={<Overview />} />
        <Route path="cluster" element={<Cluster />} />
        <Route path="computers" element={<Computers />} />
        <Route path="jobs" element={<Jobs />} />
        <Route path="adapters" element={<Adapters />} />
        <Route path="applications" element={<Applications />} />
        <Route path="workload-intelligence" element={<WorkloadIntelligence />} />
        <Route path="distribution" element={<DistributionControl />} />
        <Route path="runtimes" element={<Runtimes />} />
        <Route path="security" element={<Security />} />
        <Route path="activity" element={<Activity />} />
        <Route path="settings" element={<Settings />} />
        <Route path="*" element={<Navigate to="/overview" replace />} />
      </Route>
    </Routes>
  )
}

export default App