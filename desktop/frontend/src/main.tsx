import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { App } from './App'
import './design/global.css'

// Wails runtime types
declare global {
  interface Window {
    runtime: {
      EventsOn: (event: string, handler: (...args: any[]) => void) => void
      EventsEmit: (event: string, ...data: any[]) => void
      EventsOff: (event: string, handler: (...args: any[]) => void) => void
      EventsOnce: (event: string, handler: (...args: any[]) => void) => void
      WindowShow: () => void
      WindowHide: () => void
      WindowCenter: () => void
      WindowSetTitle: (title: string) => void
      WindowSetSize: (width: number, height: number) => void
      WindowGetSize: () => Promise<{ width: number; height: number }>
      WindowMinimise: () => void
      WindowMaximise: () => void
      WindowUnmaximise: () => void
      WindowFullscreen: () => void
      WindowUnfullscreen: () => void
      WindowSetMinSize: (width: number, height: number) => void
      WindowSetMaxSize: (width: number, height: number) => void
      WindowSetPosition: (x: number, y: number) => void
      WindowGetPosition: () => Promise<{ x: number; y: number }>
      WindowSetAlwaysOnTop: (alwaysOnTop: boolean) => void
      WindowSetBackgroundColour: (color: { R: number; G: number; B: number; A: number }) => void
      WindowSetSystemDefaultTheme: (theme: string) => void
      WindowSetTheme: (theme: string) => void
      WindowSetResizable: (resizable: boolean) => void
      WindowSetFrameless: (frameless: boolean) => void
      WindowStartDrag: () => void
      BrowserOpenURL: (url: string) => void
      ClipboardGetText: () => Promise<string>
      ClipboardSetText: (text: string) => void
      DialogOpen: (options: any) => Promise<string[]>
      DialogSave: (options: any) => Promise<string>
      DialogMessage: (options: any) => Promise<void>
      NotificationRequestPermission: () => Promise<string>
      NotificationSend: (options: any) => void
      LogInfo: (msg: string) => void
      LogError: (msg: string) => void
      LogWarning: (msg: string) => void
      LogDebug: (msg: string) => void
      Quit: () => void
      Environment: {
        buildType: string
        platform: string
        arch: string
      }
    }
    go: {
      main: {
        App: {
          GetApplicationStatus: () => Promise<any>
          GetClusterStatus: () => Promise<any>
          GetWorkers: () => Promise<any[]>
          GetJobs: () => Promise<any[]>
          GetJob: (jobID: string) => Promise<{data: any, found: boolean}>
          GetJobTasks: (jobID: string) => Promise<any[]>
          SubmitJob: (jobType: string, config: any, taskBatchSize: number) => Promise<string>
          CancelJob: (jobID: string) => Promise<string>
          GetAdapters: () => Promise<any[]>
          GetSecurityStatus: () => Promise<any>
          GetAuditEvents: (limit: number) => Promise<any[]>
          GetActivity: (limit: number) => Promise<any[]>
          StartCoordinator: (config: any) => Promise<any>
          StopCoordinator: () => Promise<string>
          StartHostWorker: () => Promise<any>
          StopHostWorker: () => Promise<string>
          GetSettings: () => Promise<any>
          SaveSettings: (settings: any) => Promise<string>
          CheckForUpdates: () => Promise<any>
          GetDiscoveredCoordinators: () => Promise<any[]>
          JoinCluster: (address: string, pairingCode: string) => Promise<string>
          CreateCluster: (name: string) => Promise<string>
          GetDataDir: () => Promise<string>
          GetConfigPath: () => Promise<string>
          GetRuntimeDir: () => Promise<string>
          GetVersion: () => Promise<string>
          GetPlatform: () => Promise<string>
        }
      }
    }
  }
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </React.StrictMode>
)