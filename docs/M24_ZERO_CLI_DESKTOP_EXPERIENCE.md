# M24: Zero-CLI Desktop Experience â€” Specification

**Status**: Planned
**Target**: Post-M19
**Dependencies**: M6 (Multi-worker Cluster Readiness), M11 (Real Host/Worker & Cluster Management), M14 (Desktop Application), M19 (Native Application Integrations)

---

## 1. Objective

Make NEURON accessible to non-technical users through a fully guided desktop experience. Everyday Host and Worker management should not require manual PowerShell commands, command-line tokens, or manual background-process management.

---

## 2. User Experience Principles

- **Zero CLI**: No terminal required for daily operations
- **Guided by Default**: Every setup step has inline explanation and sensible defaults
- **Recoverable**: Clear error messages with actionable recovery steps
- **Transparent**: Users always know what processes are running and why
- **Secure by Default**: Pairing, approval, and encryption enabled without configuration

---

## 3. Existing Functionality Audit (M6, M11, M14, M19)

| Capability | Current Status | M24 Action |
|------------|----------------|------------|
| Welcome screen with role selection | âœ… M14 (`Onboarding.tsx`) | Enhance with guided flow |
| Coordinator setup wizard | âœ… M6 (`setup-coordinator.html`) | Integrate into desktop app |
| Worker setup wizard | âœ… M6 (`setup-worker.html`) | Integrate into desktop app |
| mDNS discovery | âœ… M11 (`MDNSDiscoveryService`) | Add manual fallback UI |
| Host/Worker process management | âœ… M11 (`ProcessManager`) | Add auto-start, health monitoring, crash recovery |
| Host Worker (local participation) | âœ… M11 (`StartHostWorker`) | Add to guided setup |
| Runtime capability discovery | âœ… M19 (`AppDiscoveryService`) | Show in setup and dashboard |
| Adapter registration | âœ… M12/M19 | Auto-register built-in adapters |
| Secure pairing (pairing codes) | âœ… M13 | Integrate into worker setup flow |
| mTLS enrollment | âœ… M13 | Automate in worker setup |
| Desktop app (Wails/React) | âœ… M14 | Extend with M24 features |
| Runtime UI (Blender/FFmpeg/Python) | âœ… M19.8 (`Runtimes.tsx`) | Include in setup verification |

**Conclusion**: ~80% of M24 backend infrastructure exists. M24 is primarily a UX integration and packaging milestone.

---

## 4. M24 Scope

### A. First-Launch Experience
- **Welcome Screen**: Role selector (Host / Worker / Both) with plain-language descriptions
- **Guided Initial Setup**: Step-by-step wizard based on selected role
- **Role Change**: Settings page to switch or add roles

### B. Host Setup (Guided)
- **Network Interface Selection**: Auto-detect LAN interfaces, show friendly names
- **Automatic Coordinator Configuration**: Generate config, write to disk, validate
- **Cluster Initialization**: Start coordinator, wait for readiness, show status
- **Host Status Display**: Green/red indicator, listening address, worker count
- **Secure Worker Pairing**: Generate pairing code, show QR code, approve/deny workers

### C. Worker Setup (Guided)
- **Automatic Coordinator Discovery**: mDNS browse with spinner, list discovered coordinators
- **Manual Entry Fallback**: Host address + pairing code input
- **Secure Connection & Pairing**: mTLS enrollment via pairing code
- **Host Approval Workflow**: Show pending workers, one-click approve/deny
- **Worker Registration**: Auto-register with coordinator
- **Runtime Capability Discovery**: Run discovery, show results (Blender/FFmpeg/Python status)
- **Resource Configuration**: CPU slots, memory limits, GPU selection (if available)

### D. Background Process Management
- **Automatic Coordinator Launch**: Start/stop with app, or manual toggle
- **Automatic Worker Launch**: Start/stop with app, or manual toggle
- **Process Health Monitoring**: Heartbeat status, CPU/memory, restart count
- **Safe Termination**: Graceful shutdown on app close, drain tasks first
- **Crash Recovery**: Detect orphaned processes, offer restart
- **Process Restart Controls**: One-click restart for coordinator/worker
- **Windows Startup Integration**: Optional registry Run key for auto-launch
- **Lifecycle Status UI**: Running/Stopped/Starting/Error with last error message

### E. User-Friendly Cluster Management
- **Host Dashboard**: Coordinator status, worker list, active jobs, resource summary
- **Worker Dashboard**: Own status, assigned tasks, resource usage, logs
- **Cluster Connection Status**: Connected/Disconnected with reconnect button
- **Worker Management**: Pause/Resume/Remove workers
- **Resource Limits UI**: Per-worker CPU/memory/GPU caps
- **Pause/Resume Operations**: Per-worker and cluster-wide
- **Connection Recovery**: Auto-reconnect with exponential backoff, status indicator
- **Network Troubleshooting**: Built-in ping/port check, firewall rule helper

### F. Installation & Packaging
- **Single Windows Installer**: NSIS-based, per-machine install
- **Application Packaging**: Embedded assets, single executable
- **Dependency Handling**: WebView2 bootstrapper, VC++ redistributable detection
- **Upgrade Support**: In-place upgrade, config migration, rollback on failure
- **Uninstall Support**: Clean removal, config/data preservation option
- **Firewall Guidance**: Auto-detect profile, show one-click rule creation (Admin)
- **Network Permission Handling**: Private network profile detection
- **No CLI Required**: Installer creates shortcuts, file associations, Start Menu entries

### G. Security & Recovery
- **Secure Worker Pairing**: Pairing codes (128-bit entropy, 10-min TTL, single-use)
- **Host Approval**: Explicit admin approval for each worker
- **Credential Protection**: Keys in `%APPDATA%\neuron\certs`, DPAPI-encrypted
- **Safe Local Config**: `%APPDATA%\neuron\config.json` with schema validation
- **Network Error Recovery**: Auto-reconnect, queue local work, sync on reconnect
- **Clear Troubleshooting**: Diagnostic bundle export, structured logs
- **Log Sanitization**: No secrets in logs, PII scrubbing

---

## 5. Host Architecture

### Components
| Component | Responsibility | M24 Changes |
|-----------|----------------|-------------|
| `SetupManager` | Coordinator/Worker config | Add guided flow state machine |
| `ProcessManager` | Process lifecycle | Add health monitor, crash detector, auto-restart |
| `MDNSDiscoveryService` | Coordinator discovery | Add discovery progress events |
| `AppDiscoveryService` | Runtime detection | Run during setup, expose results |
| `SessionManager` | Auth/session | Add pairing code generation |
| `HostProtection` | Resource protection | Expose config in UI |

### Process Supervision Model
```
NEURON Desktop App (Wails)
â”œâ”€â”€ Coordinator Process (child)
â”‚   â””â”€â”€ gRPC Server :50051
â”œâ”€â”€ Host Worker Process (child, optional)
â”‚   â””â”€â”€ TaskExecutor :go
â””â”€â”€ Background Monitor (goroutine)
    â”œâ”€â”€ Health check (5s interval)
    â”œâ”€â”€ Crash detection (heartbeat timeout)
    â”œâ”€â”€ Auto-restart (max 3 retries, exponential backoff)
    â””â”€â”€ State persistence (last known config)
```

### State Persistence
- Config: `%APPDATA%\neuron\config.json` (schema versioned)
- Certificates: `%APPDATA%\neuron\certs\` (DPAPI-encrypted keys)
- Logs: `%LOCALAPPDATA%\neuron\logs\` (rotating, 7-day retention)
- Database: `%APPDATA%\neuron\neuron.db` (SQLite, WAL mode)

---

## 6. Worker Architecture

### Components
| Component | Responsibility | M24 Changes |
|-----------|----------------|-------------|
| `WorkerAgent` | Task execution | Add auto-start, health reporting |
| `ProcessManager` | Child processes | Reuse Host's ProcessManager |
| `MDNSDiscoveryService` | Host discovery | Add manual fallback UI |
| `ExecutorRegistry` | TaskExecutors | Auto-register built-in adapters |

### Worker Setup Flow
1. **Discover Host**: mDNS browse â†’ list â†’ select OR manual entry
2. **Pair**: Enter pairing code â†’ mTLS enrollment â†’ certificate issued
3. **Register**: Send RegisterWorkerRequest with capabilities
4. **Discover Runtimes**: Auto-run Blender/FFmpeg/Python detection
5. **Confirm**: Show detected capabilities, user confirms
6. **Run**: Start worker process, monitor health

### Capability Reporting (M19 Integration)
Worker reports to coordinator:
- CPU cores, memory, disk
- GPU info (name, VRAM, compute capability, driver, CUDA)
- OS, Architecture
- Supported workload types (from adapter registry)
- Runtime capabilities (Go, Blender, FFmpeg, Python)

---

## 7. First-Launch Flow

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚         Welcome to NEURON            â”‚
â”‚  A distributed computing platform   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
               â”‚
               â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚  Choose your role:                  â”‚
â”‚  â—‹ Host  â€” Run coordinator,         â”‚
â”‚           manage workers,           â”‚
â”‚           submit jobs               â”‚
â”‚  â—‹ Worker â€” Execute tasks,          â”‚
â”‚            contribute resources     â”‚
â”‚  â—‹ Both   â€” Run coordinator         â”‚
â”‚           and worker locally        â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
               â”‚
     â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”´â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
     â–¼                   â–¼
Host Flow             Worker Flow
```

### Host Flow Details
1. **Network**: Select LAN interface â†’ auto-detect IP
2. **Security**: Generate pairing code â†’ show QR + copy button
3. **Launch**: Start coordinator â†’ wait for health â†’ show "Ready"
4. **Verify**: Test endpoint â†’ show green status badge

### Worker Flow Details
1. **Discover**: mDNS scan (5s) â†’ list coordinators â†’ select
   - Fallback: Manual IP + pairing code
2. **Pair**: Enter code â†’ mTLS enroll â†’ show "Paired"
3. **Capabilities**: Auto-detect runtimes â†’ show checklist
4. **Resources**: Set CPU slots, memory limit, GPU (if any)
5. **Launch**: Start worker â†’ show "Connected"

---

## 8. Pairing & Security

### Pairing Code Flow
```
Host                          Worker
  â”‚                             â”‚
  â”œâ”€â”€ Generate code (128-bit)  â”‚
  â”‚  TTL=10min, single-use     â”‚
  â–¼                             â”‚
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚  Pairing Code: ABCD-EFGH    â”‚
â”‚  [Copy]  [QR Code]          â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
       â”‚                      â”‚
       â”‚  Enter code          â”‚
       â–¼                      â–¼
  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”          â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
  â”‚ Pending â”‚â—„â”€â”€â”€â”€â”€â”€â”€â”€â”€â”‚ Enrollingâ”‚
  â”‚Approval â”‚          â”‚  mTLS    â”‚
  â””â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”˜          â””â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”˜
       â”‚                    â”‚
       â”‚  Approve           â”‚
       â–¼                    â–¼
  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”          â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
  â”‚ Approvedâ”‚â”€â”€â”€â”€â”€â”€â”€â”€â”€â–ºâ”‚ Registeredâ”‚
  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜          â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Certificate Management
- **Local CA**: 10-year root, 1-year worker certs (M13)
- **Storage**: `%APPDATA%\neuron\certs\` with DPAPI encryption
- **Renewal**: Auto-renew 30 days before expiry
- **Revocation**: Immediate on host approval withdrawal

---

## 9. Process Supervision

### Health Monitoring
- **Interval**: 5 seconds
- **Checks**: Process alive, gRPC health, heartbeat freshness
- **Thresholds**: 
  - Suspect: 2 missed heartbeats (10s)
  - Offline: 3 missed heartbeats (15s)
  - Crash: Process exit code != 0

### Auto-Restart Policy
- **Max Retries**: 3 within 5 minutes
- **Backoff**: 2s, 10s, 30s (exponential)
- **Drain**: Wait for active tasks (max 30s) before restart
- **Alert**: Show toast notification on restart

### Graceful Shutdown
1. Stop accepting new tasks
2. Wait for active tasks (configurable timeout, default 30s)
3. Submit results, release leases
4. Stop child processes
5. Close database, flush logs

---

## 10. Installer & Packaging

### NSIS Installer Features
- **Per-machine install**: `%ProgramFiles%\neuron\`
- **Shortcuts**: Start Menu, Desktop (optional), Quick Launch
- **File Association**: `.neuron` project files (future)
- **Uninstaller**: Clean removal, preserve `%APPDATA%\neuron\`
- **WebView2 Bootstrapper**: Detect/Install Microsoft Edge WebView2 Runtime
- **VC++ Redist**: Detect/Install latest x64
- **Firewall Rule**: One-click "Allow NEURON through firewall" (Admin)
- **Code Signing**: Authenticode (future)

### Build Pipeline
```powershell
# CI/CD
go build -tags=production ./cmd/desktop
wails build -platform windows -clean -ldflags="-s -w"
# Output: build/bin/neuron-desktop.exe
# Package: build/nsis/neuron-setup.exe
```

---

## 11. Windows Startup Integration

### Registry Run Key (Optional)
```
HKCU\Software\Microsoft\Windows\CurrentVersion\Run
  "neuron" = "\"%ProgramFiles%\neuron\neuron-desktop.exe\" --minimized"
```

### Behavior
- **Minimized to Tray**: On startup, show tray icon only
- **Auto-Start Services**: If "Auto-start" enabled in settings, launch coordinator/worker
- **Tray Menu**: Show/Hide, Start/Stop Services, Settings, Exit

---

## 12. Firewall Handling

### Detection
- Check Windows Firewall profile (Domain/Private/Public)
- Test port 50051 inbound on active profile

### One-Click Rule Creation (Requires Admin)
```powershell
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" `
  -Direction Inbound -Protocol TCP -LocalPort 50051 `
  -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

### UI
- Show current firewall status (Allowed/Blocked/Unknown)
- "Fix Firewall" button â†’ UAC prompt â†’ create rule
- "Test Connection" button â†’ verify port reachable

---

## 13. Recovery Behavior

### Network Disconnection
1. Detect: gRPC stream closed, heartbeat timeout
2. UI: Show "Disconnected" banner with reconnect spinner
3. Backend: Exponential backoff reconnect (1s, 2s, 4s, 8s, max 30s)
4. Queue: Buffer local work (job submissions, results)
5. Reconnect: Flush queue, resume normal operation

### Process Crash
1. Detect: Process exit, heartbeat stop
2. Log: Capture exit code, stdout/stderr tail
3. UI: Toast "Coordinator crashed â€” restarting..."
4. Action: Auto-restart (per policy), re-register workers
5. Recovery: Reconcile in-flight jobs from DB

### Coordinator Restart
1. Load persisted jobs/tasks from SQLite
2. Reconcile: Expire stale leases, requeue tasks
3. Resume: Continue scheduling from last state
4. Workers: Reconnect automatically (cert-based auth)

---

## 14. UI Requirements

### Design System (Existing)
- **Colors**: Surface/Primary/Semantic tokens (Tailwind-like)
- **Typography**: Inter font, responsive sizing
- **Components**: Buttons, Cards, Tables, Modals, Toasts, Tooltips
- **Icons**: Lucide React
- **Dark/Light/System**: Persisted preference

### New Screens for M24
| Screen | Route | Description |
|--------|-------|-------------|
| Welcome/Role Select | `/welcome` | First launch only |
| Host Setup Wizard | `/setup/host` | Multi-step |
| Worker Setup Wizard | `/setup/worker` | Multi-step |
| Pairing Code | `/pairing` | Host shows code |
| Process Manager | `/processes` | Start/Stop/Restart, logs |
| Firewall Helper | `/settings/firewall` | Status + Fix button |
| Diagnostic Export | `/settings/diagnostics` | Download bundle |

### Component Reuse
- **WizardStepper**: Shared multi-step form component
- **StatusBadge**: Consistent status display (Running/Stopped/Error)
- **LogViewer**: Tail/filter process output
- **PairingCodeDisplay**: QR + copy + TTL countdown

---

## 15. Backend Requirements

### New Wails Bindings
```go
// First launch
func (s *Service) IsFirstLaunch() BoolResponse
func (s *Service) CompleteOnboarding(role string) BoolResponse

// Host setup
func (s *Service) StartCoordinatorGuided(config HostSetupConfig) ProcessStatusDTO
func (s *Service) StopCoordinatorGuided() BoolResponse
func (s *Service) GetCoordinatorStatus() CoordinatorStatusDTO
func (s *Service) GeneratePairingCode() PairingCodeDTO
func (s *Service) ApproveWorker(workerID string) BoolResponse
func (s *Service) DenyWorker(workerID string) BoolResponse

// Worker setup
func (s *Service) DiscoverCoordinators() []DiscoveredCoordinatorDTO
func (s *Service) PairWorker(hostAddr, code string) PairingResultDTO
func (s *Service) RunRuntimeDiscovery() RuntimeDiscoveryResultDTO
func (s *Service) StartWorkerGuided(config WorkerSetupConfig) ProcessStatusDTO

// Process management
func (s *Service) GetProcessHealth() ProcessHealthDTO
func (s *Service) RestartProcess(processType string) BoolResponse
func (s *Service) GetProcessLogs(processType string, lines int) LogLinesDTO

// Windows integration
func (s *Service) SetAutoStart(enabled bool) BoolResponse
func (s *Service) CreateFirewallRule() BoolResponse
func (s *Service) CheckFirewallStatus() FirewallStatusDTO

// Diagnostics
func (s *Service) ExportDiagnostics() StringResponse
```

### DTOs
```go
type HostSetupConfig struct {
    InterfaceName  string
    PairingCode    string
    AutoStart      bool
}

type WorkerSetupConfig struct {
    HostAddress    string
    PairingCode    string
    CPUSlots       int
    MemoryLimitMB  int64
    GPUEnabled     bool
    AutoStart      bool
}

type CoordinatorStatusDTO struct {
    Running        bool
    ListeningAddr  string
    WorkerCount    int
    ActiveJobs     int
    UptimeSeconds  float64
    LastError      string
}

type PairingCodeDTO struct {
    Code      string
    ExpiresAt string
    QRCodePNG []byte // base64
}

type ProcessHealthDTO struct {
    Coordinator ProcessStatusDTO
    Worker      ProcessStatusDTO
}

type FirewallStatusDTO struct {
    RuleExists bool
    Profile    string
    PortOpen   bool
}
```

---

## 16. Testing Strategy

### Unit Tests (Go)
- `SetupManager` state machine transitions
- `ProcessManager` health monitoring, crash detection, restart logic
- `PairingCode` generation, validation, expiry
- `FirewallRule` creation, status check
- `Config` schema validation, migration

### Integration Tests
- Host setup wizard â†’ coordinator running â†’ worker pairs â†’ job submits
- Worker setup wizard â†’ discovers host â†’ pairs â†’ registers â†’ runs task
- Crash recovery: kill coordinator â†’ auto-restart â†’ workers reconnect
- Network disconnect â†’ reconnect â†’ queue flush
- Firewall rule creation (requires Admin in CI)

### UI Tests (Playwright/Cypress - Future)
- Welcome â†’ Host setup â†’ coordinator green
- Welcome â†’ Worker setup â†’ worker connected
- Role change in settings
- Crash â†’ auto-restart â†’ worker reconnects
- Network disconnect â†’ reconnect animation â†’ flush

### Manual E2E Checklist
- [ ] Fresh install â†’ Welcome â†’ Host â†’ Coordinator runs
- [ ] Fresh install â†’ Welcome â†’ Worker â†’ Connects to Host
- [ ] Fresh install â†’ Welcome â†’ Both â†’ Both run
- [ ] Worker pairs with pairing code + QR
- [ ] Worker pairs with manual IP entry
- [ ] Host approves/denies worker
- [ ] Auto-restart on crash (coordinator and worker)
- [ ] Network disconnect â†’ reconnect
- [ ] Windows startup â†’ minimized tray â†’ auto-start services
- [ ] Firewall rule creation (Admin)
- [ ] Diagnostic export contains no secrets
- [ ] Uninstall removes app, preserves data

---

## 17. Milestone Acceptance Criteria

M24 is complete when:

| Criterion | Verification |
|-----------|--------------|
| Non-technical user can choose Host/Worker/Both on first launch | Manual E2E |
| Host setup completes through GUI (no CLI) | Manual E2E |
| Worker discovers or manually connects to Host through GUI | Manual E2E |
| Pairing code + QR works; manual entry fallback works | Manual E2E |
| Host approval workflow works (approve/deny) | Manual E2E |
| Coordinator and Worker processes managed by app (start/stop/restart) | Manual E2E |
| Process health shown; crash â†’ auto-restart â†’ workers reconnect | Manual E2E + unit test |
| Normal daily operations require zero PowerShell | Manual E2E |
| Installer creates shortcuts, uninstalls cleanly, preserves data | Manual E2E |
| Firewall rule creation works (Admin) | Manual E2E |
| Network error â†’ auto-reconnect â†’ queue flush | Integration test |
| Diagnostic export contains no secrets | Manual review |
| All existing tests pass | `go test ./... -count=1` |
| Frontend build passes | `npm run build && npx tsc --noEmit` |
| Wails build passes | `wails build -platform windows -clean` |

---

## 18. Dependencies & Risks

| Dependency | Status | Risk |
|------------|--------|------|
| M6 (Setup wizards) | âœ… Complete | Low |
| M11 (ProcessManager) | âœ… Complete | Low |
| M13 (mTLS, pairing) | âœ… Complete | Low |
| M14 (Wails desktop) | âœ… Complete | Low |
| M19 (Runtime discovery) | âœ… Complete | Low |
| WebView2 Runtime | External | Medium (bootstrapper handles) |
| Windows Firewall API | External | Low (Admin required) |
| NSIS Installer | External | Low (mature) |
| Code Signing | Pending | Medium (cost, process) |
| Playwright/Cypress | Not in repo | Medium (new dep) |

### Mitigations
- **Code Signing**: Start process early; use GitHub Actions with secrets
- **WebView2**: Include bootstrapper in NSIS; test on clean VM
- **Firewall**: Graceful degradation if Admin not available
- **Testing**: Prioritize manual E2E for M24; add Playwright in M25

---

## 19. Suggested Implementation Phases

| Phase | Scope | Est. Effort |
|-------|-------|-------------|
| **M24.1** | Welcome/Role Select, Host Setup Wizard, Coordinator auto-start, Pairing code + QR | 2 weeks |
| **M24.2** | Worker Setup Wizard (mDNS + manual), Runtime discovery, Resource config, Worker auto-start | 2 weeks |
| **M24.3** | Process Manager UI (Start/Stop/Restart, Health, Logs), Auto-restart on crash, Windows startup integration | 1.5 weeks |
| **M24.4** | Firewall Helper, Network Troubleshooting, Diagnostic Export, Windows Installer (NSIS) | 1.5 weeks |
| **M24.5** | Polish: Dark mode, animations, tooltips, error messages, E2E testing, documentation | 1 week |

**Total**: ~8 weeks

---

## 20. Related Documentation

- `docs/M19_HYBRID_RUNTIME_ARCHITECTURE.md` â€” Runtime adapter architecture
- `docs/M18_SYSTEM_WIDE_DISTRIBUTION.md` â€” Distribution engine
- `docs/HOST_RESOURCE_PROTECTION.md` â€” Host protection config
- `docs/ADAPTER_SDK.md` â€” Adapter development
- `docs/FAULT_TOLERANCE.md` â€” Crash/recovery behavior
