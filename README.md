# NEURON Distributed Computing Platform

[![Go Version](https://img.shields.io/badge/Go-1.26+-blue.svg)](https://golang.org)

**NEURON is an application-aware, system-wide workload distribution platform that intelligently combines the computing resources of multiple computers.**

NEURON allows a network of computers to work together as a unified compute fabric, discovering and offloading eligible computational tasks from supported applications to available workers in the cluster.

## Vision

NEURON enables a network of computers to work together as a unified compute fabric — discovering and offloading eligible computational tasks from supported applications to available workers in the cluster.

**Operating Modes:**
- **Application Distribution (Manual):** Select specific applications to accelerate
- **System-wide Automatic Distribution:** NEURON monitors all supported applications and distributes eligible work
- **Hybrid Distribution:** User preferences + dynamic allocation based on real-time capacity

**Honest Capability Boundary:** NEURON does not claim that arbitrary Windows applications can automatically have their internal processes split across different computers. Each integration requires a dedicated adapter that understands the application's workload format, input dependencies, and output aggregation.

## Features

- **Worker-Pull Task Scheduling**: Workers request tasks dynamically, enabling natural load balancing
- **Lease-Based Fault Tolerance**: Tasks have configurable leases; expired leases trigger automatic task recovery with checkpoint resume
- **Multiple Workloads**: Monte Carlo Pi estimation (with checkpointing), Mandelbrot tile rendering, extensible for new workloads
- **Advanced Scheduling (M9)**: Fair-share scheduling, priority aging, resource-aware worker matching
- **Fault Tolerance (M10)**: Lease fencing, heartbeat renewal, task checkpointing, partition handling, coordinator restart recovery
- **Cluster Management (M11)**: Real process lifecycle, readiness checks, mDNS discovery, host worker participation
- **Adapter SDK (M12)**: Public `pkg/adapter` SDK, workload runtime, registry, SHA-256 asset cache, HTTP API, dashboard integrations, example adapter
- **Security Architecture (M13)**: TLS/mTLS for all remote communication, mTLS worker identity, secure enrollment, dashboard authentication with RBAC, adapter trust/permission model, execution isolation with resource limits, asset integrity verification, audit logging
- **System-wide Distribution (M18)**: Manual/automatic/hybrid modes, per-application policies, host resource protection, network-aware scheduling, checkpoint-safe dynamic rebalancing, Distribution Control Centre
- **SQLite Persistence**: Job and task state survives coordinator restarts
- **Real-Time Dashboard**: HTTP API + WebSocket for monitoring cluster state
- **Cross-Platform**: Runs on Windows, Linux, macOS (tested on Windows)
- **Pure Go SQLite**: Uses `modernc.org/sqlite` - no CGO dependencies

## Architecture

```
+------------------------------------------------------------------+
|                      Wi-Fi Network (LAN)                         |
|                                                                  |
|  +------------------+    +------------------+    +------------------+  |
|  |  Laptop 1        |    |  Laptop 2        |    |  Laptop 3        |  |
|  |  Coordinator     |<-->|  Worker 1        |    |  Worker 2        |  |
|  |  (Port 50051)    |    |  (Slots: 2)      |    |  (Slots: 2)      |  |
|  |  (Port 8080)     |    |                  |    |                  |  |
|  +------------------+    +------------------+    +------------------+  |
|          |                                              ^            |
|          |                                              |            |
|          v                                              |            |
|  +------------------+                                   |            |
|  |  Laptop 4        |                                   |            |
|  |  Worker 3        |<----------------------------------+            |
|  |  (Slots: 2)      |                                              |
|  +------------------+                                              |
+------------------------------------------------------------------+
```

### Components

| Component | Description |
|-----------|-------------|
| **Coordinator** | Central server managing job queue, worker registry, leases, and result aggregation |
| **Worker** | Independent agent that connects to coordinator, pulls tasks, executes them, returns results |
| **gRPC/Protobuf** | High-performance binary RPC for worker-coordinator communication |
| **HTTP/WebSocket** | Dashboard API for job submission, monitoring, and real-time updates |
| **SQLite** | Persistent storage for jobs, tasks, workers, and execution history |

## Technical Stack

- **Language**: Go 1.26+
- **RPC**: gRPC with Protocol Buffers
- **Database**: SQLite (pure Go via `modernc.org/sqlite`)
- **Logging**: zerolog
- **WebSocket**: gorilla/websocket
- **Build**: PowerShell scripts

## Quick Start (Local Testing)

### Prerequisites

- Go 1.26+
- PowerShell 5.1+ or PowerShell 7+

### Build

```powershell
cd D:\Projects\nexus
.\scripts\build.ps1
```

This creates three executables in `bin/`:
- `NEURON-coordinator.exe`
- `NEURON-worker.exe`
- `NEURONctl.exe` (CLI tool)

### Start Local Cluster (Single Machine)

```powershell
# Terminal 1: Start coordinator
$env:NEURON_AUTH_TOKEN = "test-token"
.\bin\NEURON-coordinator.exe --grpc-listen=127.0.0.1:50051 --http-listen=127.0.0.1:18080 --database-path=./data/test.db --auth-token=$env:NEURON_AUTH_TOKEN

# Terminal 2: Start worker 1
.\bin\NEURON-worker.exe --coordinator=127.0.0.1:50051 --auth-token=test-token --id=worker-1 --slots=2

# Terminal 3: Start worker 2
.\bin\NEURON-worker.exe --coordinator=127.0.0.1:50051 --auth-token=test-token --id=worker-2 --slots=2
```

### Submit a Job

```powershell
# Monte Carlo Pi: 30M samples, 1M per task = 30 tasks
$job = Invoke-RestMethod -Uri "http://127.0.0.1:18080/api/jobs" -Method POST `
  -ContentType "application/json" `
  -Body '{"job_type": "monte_carlo_pi", "config": {"samples": 30000000}, "task_batch_size": 1000000}'

$jobId = $job.job_id
```

### Monitor Progress

```powershell
# Poll job status
while ($true) {
  $job = Invoke-RestMethod -Uri "http://127.0.0.1:18080/api/jobs/$jobId"
  Write-Host "Status: $($job.status), Completed: $($job.completed_tasks)/$($job.total_tasks)"
  if ($job.status -eq "COMPLETED") { break }
  Start-Sleep -Seconds 2
}

# View result
$job = Invoke-RestMethod -Uri "http://127.0.0.1:18080/api/jobs/$jobId"
Write-Host "Pi estimate: $($job.result.pi_estimate)"
Write-Host "Error: $($job.result.pi_error)"
```

### Run the Example Adapter (M12)

The coordinator and worker binaries include the `batch-text-analysis` example adapter and its task handler.

```powershell
# Inspect the plan locally
go run ./examples/adapters/batch-text-analysis/cmd/example-adapter `
  -dir ./examples/adapters/batch-text-analysis/sample_data -recursive

# Submit through the coordinator API and poll until complete
go run ./examples/adapters/batch-text-analysis/cmd/example-adapter -mode submit `
  -dir ./examples/adapters/batch-text-analysis/sample_data -recursive `
  -coordinator http://127.0.0.1:18080
```

Adapters are Go packages that plan tasks and aggregate results; the coordinator keeps ownership of scheduling, leases, retries, and persistence. Start with [docs/ADAPTER_DEVELOPMENT.md](docs/ADAPTER_DEVELOPMENT.md).

## Physical LAN Deployment (4 Laptops)

See [docs/lan-deployment.md](docs/lan-deployment.md) for complete instructions.

### Summary

1. **Coordinator (Laptop 1)**: Binds gRPC to `0.0.0.0:50051`, HTTP to `127.0.0.1:8080`
2. **Workers (Laptops 2-4)**: Connect to coordinator's LAN IP on port 50051
3. **Shared Token**: Same `NEURON_AUTH_TOKEN` on all machines
4. **Firewall**: Open port 50051 on coordinator (Private profile, LocalSubnet only)
5. **Dashboard**: Access at `http://localhost:8080` on coordinator laptop only

### Quick Commands (Insecure Dev Mode - M12 Compatible)

```powershell
# On Coordinator (Laptop 1)
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\scripts\start-coordinator.ps1 -AuthToken $env:NEURON_AUTH_TOKEN

# On Worker 1 (Laptop 2)
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-1" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEURON_AUTH_TOKEN

# On Worker 2 (Laptop 3)
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-2" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEURON_AUTH_TOKEN

# On Worker 3 (Laptop 4)
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-3" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEURON_AUTH_TOKEN
```

### Secure M13 Deployment (TLS/mTLS)

For production LAN deployments with full transport security:

```powershell
# 1. Generate certificates (run once)
.\scripts\generate-certs.ps1 -CertDir ./certs -ClusterName "my-cluster"

# 2. Start coordinator with TLS
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\bin\NEURON-coordinator.exe `
  --grpc-listen=0.0.0.0:50051 `
  --http-listen=0.0.0.0:8080 `
  --database-path=./data/NEURON.db `
  --auth-token=$env:NEURON_AUTH_TOKEN `
  --tls-enabled=true `
  --tls-cert-file=./certs/coordinator.crt `
  --tls-key-file=./certs/coordinator.key `
  --tls-client-ca-file=./certs/ca.crt `
  --tls-cert-dir=./certs `
  --require-mtls=true

# 3. Create enrollment pairing code for each worker (admin action)
# In dashboard: Security -> Workers -> Create Pairing Code

# 4. Start worker with mTLS (worker enrolls using pairing code)
$env:NEURON_AUTH_TOKEN = "your-secure-token"
.\bin\NEURON-worker.exe `
  --coordinator=192.168.1.10:50051 `
  --auth-token=test-token `
  --id=worker-1 `
  --slots=2 `
  --tls-cert-file=./certs/worker-1.crt `
  --tls-key-file=./certs/worker-1.key `
  --tls-ca-file=./certs/ca.crt
```

### Dashboard Authentication (M13)

```powershell
# 1. Create admin user (first run)
.\bin\NEURONctl auth create-admin --username admin --password "secure-password-123"

# 2. Login via API
$login = Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/auth/login" -Method POST `
  -ContentType "application/json" `
  -Body '{"username": "admin", "password": "secure-password-123"}'

$sessionCookie = $login.session_id  # Or extract from Set-Cookie header

# 3. Use authenticated requests
$headers = @{ Cookie = "NEURON_session=$sessionCookie" }
$jobs = Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/jobs" -Headers $headers
```

## Supported Workloads

| Workload | Status | Description |
|----------|--------|-------------|
| Monte Carlo Pi | Implemented | Parallel Pi estimation via random sampling with **checkpointing** |
| Mandelbrot | Implemented | Tile-based fractal rendering with HSV coloring |
| Blender 3D Rendering (Frame-based) | Implemented | Distributed frame rendering across workers |
| Blender 3D Rendering (Tile-based) | Implemented | Distributed tile rendering for single frame |
| FFmpeg Video Transcoding | Implemented | Distributed video/audio transcoding with codec conversion |
| FFmpeg Video Segmentation | Implemented | Distributed video segment processing with concat assembly |
| FFmpeg Audio Processing | Implemented | Distributed audio encoding, filtering, mixing |
| FFmpeg Media Probing | Implemented | Distributed media inspection and metadata extraction |
| FFmpeg Video Concatenation | Implemented | Distributed segment assembly into final video |
| AI Inference (Single) | Implemented | Single-task AI/ML model inference (ONNX, PyTorch, TensorFlow) |
| AI Inference (Distributed) | Implemented | Distributed batch inference across workers (ONNX, PyTorch, TensorFlow) |
| Matrix Multiply | Planned | Distributed matrix multiplication (placeholder) |

Both **Monte Carlo Pi** (with checkpoint/resume) and **Mandelbrot** are fully implemented end-to-end. **Blender 3D Rendering** (frame-based and tile-based) is implemented with full asset pipeline integration. **FFmpeg Video Processing** (transcoding, segmentation, audio processing, probing, concatenation) is implemented with full asset pipeline integration and actual video assembly. **Distributed AI Inference** (single and batch) is implemented with full asset pipeline integration, model caching, and support for ONNX Runtime, PyTorch, and TensorFlow backends.

## API Reference

### Job Submission
```http
POST /api/jobs
Content-Type: application/json

{
  "job_type": "monte_carlo_pi",
  "config": { "samples": 60000000 },
  "task_batch_size": 1000000
}
```

### Cluster Status
```http
GET /api/cluster
```

### Workers
```http
GET /api/workers
```

### Jobs
```http
GET /api/jobs                    # List all jobs
GET /api/jobs/{job_id}           # Job details
GET /api/jobs/{job_id}/tasks     # Task list for job
POST /api/jobs/{job_id}/cancel   # Cancel job
```

### Workload Integrations (M12)
```http
GET  /api/adapters                     # Adapter catalog
GET  /api/adapters/{id}                # Manifest and registration details
POST /api/adapters/{id}/discover       # Run adapter discovery
POST /api/adapters/workloads           # Submit a workload request
GET  /api/workloads                    # List workloads
GET  /api/workloads/{id}               # Workload status and plan
GET  /api/workloads/{id}/result        # Aggregated result (409 until complete)
POST /api/workloads/{id}/cancel        # Cancel workload
```

Adapter SDK documentation: [docs/ADAPTER_SDK.md](docs/ADAPTER_SDK.md) · [development guide](docs/ADAPTER_DEVELOPMENT.md) · [runtime contract](docs/WORKLOAD_RUNTIME.md).

### Real-Time Updates
```http
GET /ws  # WebSocket connection for live state updates
```

## Configuration

### Coordinator Flags
| Flag | Default | Description |
|------|---------|-------------|
| `--grpc-listen` | `0.0.0.0:50051` | gRPC server address |
| `--http-listen` | `127.0.0.1:8080` | HTTP server address (localhost only) |
| `--database-path` | `data/NEURON.db` | SQLite database path |
| `--auth-token` | (required) | Shared authentication token |
| `--lease-duration` | `20` | Task lease timeout (seconds) |
| `--heartbeat-interval` | `5` | Worker heartbeat interval (seconds) |

### Worker Flags
| Flag | Default | Description |
|------|---------|-------------|
| `--id` | `worker-1` | Unique worker ID |
| `--coordinator` | `localhost:50051` | Coordinator gRPC address |
| `--slots` | `2` | Max concurrent tasks |
| `--task-type` | `monte_carlo_pi` | Supported task types (comma-separated) |
| `--auth-token` | (required) | Shared authentication token |

## Testing

### Run Unit Tests
```powershell
go test -count=1 ./tests/unit/...
```

### Run Integration Tests
```powershell
go test -count=1 ./tests/integration/...
```

### Run All Tests
```powershell
go test -count=1 ./tests/...
```

### Stress Tests
```powershell
go test -count=50 ./tests/unit/...
go test -count=10 ./tests/integration/...
```

## Security Considerations

**Current implementation uses plaintext gRPC** - suitable only for trusted private LAN environments.

- **Never use on public Wi-Fi or untrusted networks**
- **Dashboard restricted to localhost** (127.0.0.1:8080)
- **Shared token** must be identical on all machines
- **Firewall**: Only open port 50051 on coordinator (Private profile, LocalSubnet)
- **Token rotation**: Generate new tokens periodically

See [docs/security.md](docs/security.md) for complete security documentation.

## Known Limitations

1. **Single coordinator** - No HA/failover
2. **Mandelbrot checkpointing** - Not implemented (tile-based complexity)
3. **Windows file locking** - Database may need brief delay on coordinator restart
4. **Race detector** - Cannot run on Windows (requires 64-bit GCC toolchain); race verification is not claimed
5. **Physical LAN validation** - Requires 4 laptops; not yet executed
6. **Adapter execution** - Adapters are compiled into coordinator/worker builds; dynamic plugin loading is not implemented
7. **Task DAG enforcement** - Plan dependencies are validated but not gated during scheduling
8. **Workload restart** - Coordinator restart resumes tasks but runtime aggregation state is in memory
9. **System tray integration** - Currently stubbed; Wails v2.17.2 tray APIs not fully available
10. **Windows auto-start** - Configuration exists; implementation pending
11. **Native notifications** - Configuration exists; implementation pending
12. **Update checker** - Endpoint/configuration exists; full polling and signature verification pending
13. **Cluster creation/joining** - Methods contain stub implementations
14. **Physical multi-machine cluster testing** - Not completed
15. **Full GUI smoke testing** - Not performed in headless environment

## Project Structure

```
NEURON/
├── api/NEURON/v1/           # Protocol Buffer definitions
├── bin/                     # Compiled executables (ignored by git)
├── cmd/
│   ├── coordinator/         # Coordinator entry point
│   ├── NEURONctl/           # CLI tool
│   └── worker/              # Worker entry point
├── configs/                 # Configuration examples
├── data/                    # SQLite databases (ignored by git)
├── docs/                    # Documentation
├── examples/
│   └── adapters/            # Example application adapters
├── internal/
│   ├── compute/             # Workload implementations
│   ├── coordinator/         # Coordinator logic
│   ├── dashboard/           # HTTP/WebSocket API
│   ├── storage/             # SQLite persistence
│   └── worker/              # Worker agent logic
├── pkg/
│   └── adapter/             # Public adapter SDK
├── scripts/                 # PowerShell build/deploy scripts
├── tests/
│   ├── integration/         # Integration tests
│   └── unit/                # Unit tests
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Development

### Regenerate Protobuf Code
```powershell
.\scripts\build.ps1 -SkipProto:$false
```

### Run with Race Detector
```powershell
go test -race ./tests/unit/...
```
> The race detector requires a 64-bit C toolchain (GCC). It is not available in the current Windows build environment, so race tests are skipped rather than reported as passing.

### Code Quality
```powershell
go vet ./...
gofmt -l .
```

## Desktop Application (Wails)

The NEURON desktop application is built with [Wails v2.17.2](https://wails.io/), which allows writing Go backend code with a React/TypeScript frontend.

### Project Structure
```
desktop/
├── frontend/           # React + TypeScript + Vite frontend
│   ├── src/
│   │   ├── components/ # React components
│   │   ├── pages/      # Page components
│   │   ├── store/      # Zustand state management
│   │   └── wailsjs/    # Auto-generated Go bindings (do not edit manually)
│   ├── package.json
│   └── vite.config.ts
├── internal/desktop/   # Go backend
│   ├── app.go         # Wails app entry point & bindings
│   ├── service.go     # Business logic exposed to frontend
│   ├── dto.go         # Data transfer objects (DTOs)
│   ├── buildmode.go   # Build mode detection for bindings
│   └── assets/        # Embedded frontend assets
└── wails.json         # Wails configuration
```

### Building the Desktop App

**Prerequisites:**
- Go 1.26+
- Node.js 18+ and npm
- Wails CLI v2.17.2 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

**Windows Build (with bindings):**
```powershell
cd D:\Projects\nexus
wails build -platform windows -clean
```

**Windows Build (skip bindings - faster):**
```powershell
wails build -platform windows -clean -skipbindings
```

**Development Mode:**
```powershell
wails dev -platform windows
```

**Build output:** `build/bin/neuron-desktop.exe` (the executable name remains `neuron-desktop.exe`).

### Application Branding & Windows Icons

The official NEURON logo is stored under `assets/branding/`:

| Asset | Purpose |
|-------|---------|
| `assets/branding/neuron-logo-original.png` | Unchanged official source artwork (1048x894 RGBA, opaque dark background preserved) |
| `assets/branding/neuron-icon.png` | Centered square master (1024x1024 RGBA) used by the React UI and favicon |
| `assets/branding/neuron.ico` | Multi-resolution Windows icon with 16, 24, 32, 48, 64, 128, and 256 px frames |

To regenerate the derived PNG/ICO assets and sync Wails' build inputs from the original source (requires Python 3 and Pillow):

```powershell
python scripts/generate-branding-icons.py
```

The script performs a proportional LANCZOS resize of a centered crop, preserves the source artwork, and updates both tracked Wails inputs:
- `build/appicon.png` (1024x1024 Wails application icon)
- `build/windows/icon.ico` (embedded into `neuron-desktop.exe` and loaded as the window/taskbar icon)

The logo is also used in the desktop sidebar (expanded and collapsed), the onboarding Welcome step, the initialization screen, and the embedded HTML favicon. No placeholder or redrawn logo is used.

**Windows installer/packaging notes:**
- `wails.json` points its NSIS icon references (`installerIcon`, `uninstallerIcon`, `installerHeaderIcon`, `uninstallDisplayIcon`) at `build/windows/icon.ico` and keeps the shortcut name `NEURON`.
- Wails v2.17.2's NSIS template uses `build/windows/icon.ico` for installer/uninstaller icons; Start Menu and Desktop shortcuts target `neuron-desktop.exe` and inherit its embedded icon.
- A full NSIS installer was not generated or verified in this environment because `makensis` is not installed; the Wails application executable itself was built and verified.
- If Windows Explorer still shows a stale icon after rebuilding, refresh the shell icon cache (for example `ie4uinit.exe -show`, or restart Explorer/sign out and back in). Icon caching is independent of the executable resource.

### Binding Generation Fix (Wails v2.17.2)

**Problem:** Wails v2.17.2 binding generation hangs indefinitely at `Generating bindings:` when the application starts background services (mDNS, application discovery, coordinator, database) during the binding generation phase. The binding generator builds the app with `-tags bindings` and runs it, but the normal `main()` initialization starts long-running goroutines that prevent clean exit.

**Solution:** Implemented build-mode detection using Go build constraints:
- `buildmode.go` / `buildmode_production.go` in root and `internal/desktop/` packages
- When built with `-tags bindings`, `BuildMode` constant equals `"bindings"`
- `main.go` detects this and runs `runBindingsMode()` which skips mDNS, application discovery, and background tasks
- `app.go` provides minimal `StartupBindings`/`ShutdownBindings` handlers for binding generation mode

**Files involved:**
- `main.go` - Detects binding mode, runs minimal initialization
- `internal/desktop/app.go` - Conditional startup/shutdown handlers
- `buildmode.go` / `buildmode_production.go` - Build tag detection (root package)
- `internal/desktop/buildmode.go` / `internal/desktop/buildmode_production.go` - Build tag detection (desktop package)

**Verification:**
```powershell
# Full build with bindings (should complete in ~10-15s)
wails build -platform windows -clean

# Verify bindings generated
ls desktop/frontend/wailsjs/go/desktop/
# Should show App.d.ts, App.js, and models.ts
```

### Frontend Development

**Install dependencies:**
```powershell
cd desktop/frontend
npm install
```

**Run dev server:**
```powershell
npm run dev
```

**Build for production:**
```powershell
npm run build
```

**TypeScript check:**
```powershell
npx tsc --noEmit
```

### Generated Bindings

Wails generates TypeScript bindings in `desktop/frontend/wailsjs/go/`:
- `models.ts` - All DTO types as TypeScript classes
- `go/desktop/App.d.ts` - TypeScript declarations for bound methods
- `go/desktop/App.js` - JavaScript wrapper for calling Go methods

**Do not edit generated files manually.** They are regenerated on each build with bindings.

## Roadmap

### Completed Milestones

#### Milestone 5 - Stability & Recovery [DONE]
- Core coordinator rewrite with proper lifecycle management
- Job state machine: QUEUED -> RUNNING -> COMPLETED/FAILED/CANCELLED
- Cancellation releases leases, rejects late results
- Idempotent duplicate result handling
- Startup recovery: expired leases requeued, counters reconciled
- SQLite single-connection deadlock fixes
- Real CPU/memory metrics via gopsutil v4
- 9 new reliability tests + WebSocket test

#### Milestone 6 - Dashboard & Guided Setup [PARTIAL]
- Welcome screen with role selection
- Coordinator Setup Wizard (4 steps)
- Worker Setup Wizard (4 steps with mDNS discovery)
- Real-time cluster dashboard with WebSocket
- Process management (start/stop/restart via UI)
- Embedded assets (HTMX + Alpine.js) - single binary
- mDNS/DNS-SD coordinator discovery
- **Physical LAN validation: PENDING** (requires 4 laptops)

#### Milestone 7 - Benchmarks [DONE]
- 23 benchmarks across coordinator, worker, integration
- Automated benchmark runner script
- Baseline performance targets documented
- CI/CD integration ready

#### Milestone 8 - Mandelbrot Workload [DONE]
- Tile-based fractal rendering with configurable resolution
- Smooth HSV coloring with escape-time algorithm
- Result aggregation into complete image
- Worker handler registration

#### Milestone 9 - Advanced Scheduling [DONE]
- Weighted fair-share scheduling with virtual runtime tracking
- Priority aging to prevent starvation (cap at 10)
- Resource-aware worker matching (CPU, memory, cores, slots)
- Lease-specific slot reservations with heartbeat reconciliation
- Fair-share state persistence across coordinator restarts
- Dashboard: priority/share-weight inputs, scheduling info display
- 6 comprehensive unit tests for scheduling behavior

#### Milestone 10 - Fault Tolerance [DONE]
- Lease persistence with fencing tokens
- Heartbeat-based lease renewal with acknowledgements
- Task checkpointing with `CheckpointableTaskHandler` interface
- Monte Carlo Pi checkpoint/resume implementation
- Network partition handling with stale-worker fencing
- Faster dead-worker detection via heartbeat thresholds
- Coordinator restart recovery with checkpoint preservation
- Dashboard observability for recovery status

#### Milestone 11 - Real Host/Worker & Cluster Management [DONE]
- Real `exec.Cmd` process manager with readiness checks and graceful shutdown
- External coordinator launch through setup/dashboard
- Host worker as a separate identity and process
- mDNS advertise/browse with interface enumeration and manual fallback
- Dashboard process control and discovery endpoints
- Process/discovery status surfaced through the HTTP API

#### Milestone 12 - Universal Workload Runtime & Adapter SDK [DONE]
- Public `pkg/adapter` SDK with manifest, plan, task, result, registry, and runtime types
- Manifest/API-version validation and reverse-DNS adapter IDs
- Adapter registry with enable/disable, workload-type resolution, and stats
- Workload runtime with plan -> submit -> poll -> aggregate lifecycle, cancellation, panic guards
- Coordinator bridge reusing the existing task queue, leases, retries, and fair-share scheduler
- SHA-256 content-addressed asset cache with traversal protection and size limits
- Per-task resource requirements, retry policies, dependencies, and input digests
- HTTP APIs for adapters, discovery, workloads, results, and cancellation
- Dashboard "Workload Integrations" section with result viewer
- Real `batch-text-analysis` example adapter, worker handler, sample data, and CLI
- Unit tests + end-to-end integration test through two logical workers
- Documentation: `docs/ADAPTER_SDK.md`, `docs/WORKLOAD_RUNTIME.md`, `docs/ADAPTER_DEVELOPMENT.md`

#### Milestone 13 - Security, Permissions & Execution Isolation [DONE]
- TLS/mTLS for all remote gRPC and HTTP communication
- mTLS worker identity with certificate-based authentication
- Secure enrollment with PKI, CA, and certificate rotation
- Dashboard authentication with session management and RBAC
- Adapter trust/permission model with capability-based access
- Execution isolation with resource limits (CPU, memory, disk, GPU)
- Asset integrity verification with SHA-256 digests
- Comprehensive audit logging with tamper-evident storage

#### Milestone 14 - Windows Desktop App (Wails) [DONE]
- Native Windows desktop application using Wails v2
- Embedded coordinator/worker management
- Real-time dashboard with WebSocket updates
- System tray integration with start/stop controls
- Single binary deployment with embedded assets

#### Milestone 15 - Physical LAN Validation & Cluster Reliability [PARTIAL]
- Multi-machine LAN testing with 4+ nodes
- Network partition handling and recovery
- Coordinator high-availability patterns
- Long-running stability validation (24h+)
- Cross-platform worker compatibility (Windows/Linux)
- **Physical LAN validation: PENDING** (requires 4 laptops)

#### Milestone 16 - Application & Process Discovery [DONE]
- Cross-platform process enumeration (Windows/Linux/macOS)
- Application classification with 10+ categories
- Adapter matching based on executable signatures
- Real-time process monitoring with CPU/memory metrics
- Discovery status and configuration APIs
- Dashboard integration with discovered application list

#### Milestone 17 - Workload Intelligence & Offloading Compatibility [DONE]
- **Compatibility Engine**: Validates adapter capabilities, versions (SemVer), trust, resources, security, and runtime compatibility
- **Worker Capability Reporting**: Workers report actual CPU, memory, disk, GPU (VRAM, compute capability), OS, arch, and adapter capabilities
- **Decomposition Engine**: 10 strategies (batch, data parallel, tile/frame rendering, chunk, Monte Carlo, map-reduce, pipeline, model/pipeline parallel) with task generation, partitioning schemes, and aggregation methods
- **Benefit Estimator**: Comprehensive offloading benefit estimation with speedup projections, overhead breakdown (communication, scheduling, serialization), break-even analysis, resource savings, cost estimates, and uncertainty quantification
- **Scheduler Integration**: Compatibility-aware worker filtering, cluster capacity reporting, CanScheduleWorkload/GetCompatibleWorkers APIs
- **Adapter SDK Extensions**: WorkloadMetadata for adapter validation, ResourceRequirements with GPU support, Min/Max adapter version constraints, Trusted flag, IsolationLevel
- **Frontend Workload Intelligence Page**: Four-tab UI (Compatibility, Decomposition, Benefits, Execution Readiness) with real-time Wails bindings
- **Documentation**: `docs/M17_WORKLOAD_COMPATIBILITY.md`, `docs/WORKLOAD_BENEFIT_ESTIMATION.md`

#### Milestone 18 - System-wide Automatic, Manual & Hybrid Distribution [DONE]
- **Distribution Modes**: Manual (advisory), Automatic (act when eligible), Hybrid (act automatically unless approval is required), with per-application overrides
- **Policy Engine**: Persisted policies for compatibility confidence, benefit threshold, adapter/workload allow-lists, resource ceilings, network limits, local preference, priority, and approval
- **Host Resource Protection**: CPU/memory/GPU reservations, foreground-app detection, adaptive throttle with hysteresis, local-worker-only scheduling throttling
- **Network-Aware Scheduling**: Latency/bandwidth/packet-loss health, transfer-cost estimation, data-size-aware worker scoring, unhealthy-link exclusion, unknown-link defaults
- **Dynamic Rebalancing**: Overload, disconnect, network degradation, and host-pressure triggers; checkpointed task moves; lease/fencing validation; approval workflow
- **Persistence**: SQLite policy table and runtime settings for global mode, reservations, intervals, cooldown, and minimum improvement
- **Distribution Control Centre**: Six-section React page (Mode, Policies, Host Protection, Network Intelligence, Activity, Rebalancing) wired exclusively to real Wails APIs
- **Documentation**: `docs/M18_SYSTEM_WIDE_DISTRIBUTION.md`, `docs/HOST_RESOURCE_PROTECTION.md`, `docs/NETWORK_AWARE_SCHEDULING.md`

### Completed Milestones (M1-M18)

| Milestone | Objective | Status |
|-----------|-----------|--------|
| M1 | Core Infrastructure: gRPC, SQLite, basic scheduler | DONE |
| M2 | Worker Agent: Heartbeats, task execution, retries | DONE |
| M3 | Monte Carlo Pi: Full implementation with checkpointing | DONE |
| M4 | Dashboard API: HTTP + WebSocket API | DONE |
| M5 | Stability & Recovery: Core coordinator rewrite, startup recovery, tests | DONE |
| M6 | Dashboard & Guided Setup: Welcome, wizards, process mgmt, mDNS | PARTIAL (physical LAN validation pending) |
| M7 | Benchmarks: Comprehensive benchmark suite | DONE |
| M8 | Distributed Mandelbrot Workload: Tile-based rendering, PNG tile aggregation | DONE |
| M9 | Advanced Scheduling: Fair-share, weighted priority, priority aging, resource-aware worker matching | DONE |
| M10 | Fault Tolerance: Lease persistence, heartbeat renewal, task checkpointing, partition handling, coordinator restart recovery | DONE |
| M11 | Real Host/Worker & Cluster Management: Real process manager, mDNS discovery, host worker identity, readiness checks | DONE |
| M12 | Universal Workload Runtime & Adapter SDK: Public SDK, adapter registry, workload runtime, HTTP API, dashboard, example adapter | DONE |
| M13 | Security, Permissions & Execution Isolation: TLS/mTLS, mTLS enrollment, dashboard auth/RBAC, adapter trust/permissions, execution isolation, audit logging | DONE |
| M14 | Windows Desktop App (Wails): Wails v2.17.2, React 18, NSIS installer, embedded coordinator | DONE |
| M15 | Physical LAN Validation & Cluster Reliability: Implementation complete, physical LAN validation pending | PARTIAL |
| M16 | Application & Process Discovery: Process discovery, classification, adapter matching, workload intelligence, desktop integration | DONE |
| M17 | Workload Intelligence & Offloading Compatibility: Compatibility engine, worker capability reporting, decomposition engine, benefit estimator, scheduler integration, adapter SDK extensions, frontend UI | DONE |
| M18 | System-wide Automatic, Manual & Hybrid Distribution: Distribution modes, policy engine, host protection, network-aware scheduling, rebalancing, control centre | DONE |

### Upcoming Milestones

| Milestone | Objective | Status |
|-----------|-----------|--------|
| M19 | Native Application Integrations and Hybrid Runtime Foundation | DONE |
| M20 | Distributed 3D Rendering using Blender | DONE |
| M21 | Distributed Video Processing using FFmpeg | DONE |
| M22 | Distributed AI Computing | DONE |
| M23 | Polyglot Runtime, Security & Fault-Tolerant Execution | IN PROGRESS (Phase 8.5 Complete) |
| M24 | Zero-CLI Desktop Experience | PLANNED |

### Polyglot Runtime Architecture (M23)

NEURON M23 introduces a polyglot execution architecture that enables the platform to use appropriate programming languages for different responsibilities:

| Language | Role | Status |
|----------|------|--------|
| **Go** | Control plane, coordination, scheduling | DONE (existing) |
| **Rust** | Native execution runtime (memory-safe) | FOUNDATION COMPLETE |
| **Python** | AI/ML inference, scientific computing | DONE (M19-M22) |
| **TypeScript** | Desktop UI, dashboard | DONE (existing) |
| **C/C++** | Native performance (evaluated) | NOT IMPLEMENTED |
| **WebAssembly** | Plugin isolation (evaluated) | NOT IMPLEMENTED |

**M23 Foundation Features**:
- Rust execution runtime with JSON-lines protocol
- Universal execution contract for all runtimes
- Error classification and recovery levels
- Runtime registry and capability discovery
- Security hardening for all runtimes

**M23 Phase 2 Features** (Runtime Hardening & Recovery):
- serde_json-based typed protocol with validation (replacing handwritten parser)
- Circuit breakers (CLOSED/OPEN/HALF_OPEN states) with configurable thresholds
- Go/Rust interoperability with concurrent I/O and deadlock prevention
- Error classification integrated into production execution paths
- Runtime selection reason recording and historical performance tracking
- Dashboard runtime monitoring (health, circuit breaker state, recovery timeline)

**M23 Phase 3 Features** (Runtime Reliability & Production Monitoring):
- Fixed Go-Rust protocol field name compatibility (protocol_version)
- Deadlock-free concurrent stdout/stderr process communication
- Bounded Rust input/output enforcement (10 MB request/response limits)
- Circuit breaker observation window with time-windowed failure tracking
- Circuit breaker retry semantics for coordinator-level reassignment
- Runtime telemetry persistence (SQLite runtime_telemetry table)
- Recovery event persistence (SQLite recovery_events table)
- Dashboard monitoring API (/api/runtimes/telemetry, /api/runtimes/circuit-breakers, /api/recovery-events)
- Performance tracking connected to actual executions
- Comprehensive test suite (circuit breaker, storage telemetry, protocol validation)

See [docs/architecture/M23_POLYGLOT_ARCHITECTURE.md](docs/architecture/M23_POLYGLOT_ARCHITECTURE.md) for details.

**M23 Status**: IN PROGRESS (Foundation + Phase 2 + Phase 3 + Phase 4 + Phase 7 + Phase 8 Complete)
- Not yet complete: C++ runtime, WebAssembly, ML-based selection, physical multi-machine validation
- Rust binary execution verified via CI (Cargo fmt, clippy, test, build all pass on Linux CI)

See [docs/ROADMAP.md](docs/ROADMAP.md) for detailed milestone breakdown.

## License

**License decision pending** — no LICENSE file is currently present in the repository. The license badge has been removed until a formal decision is made and a LICENSE file is added.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run full test suite
5. Submit pull request

## Support

For issues and questions, please use the issue tracker.
