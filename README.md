# NEXUS Distributed Computing Platform

[![Go Version](https://img.shields.io/badge/Go-1.23+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**NEXUS is an application-aware, system-wide workload distribution platform that intelligently combines the computing resources of multiple computers.**

NEXUS allows a network of computers to work together as a unified compute fabric, discovering and offloading eligible computational tasks from supported applications to available workers in the cluster.

## Vision

NEXUS enables a network of computers to work together as a unified compute fabric — discovering and offloading eligible computational tasks from supported applications to available workers in the cluster.

**Operating Modes:**
- **Application Distribution (Manual):** Select specific applications to accelerate
- **System-wide Automatic Distribution:** NEXUS monitors all supported applications and distributes eligible work
- **Hybrid Distribution:** User preferences + dynamic allocation based on real-time capacity

**Honest Capability Boundary:** NEXUS does not claim that arbitrary Windows applications can automatically have their internal processes split across different computers. Each integration requires a dedicated adapter that understands the application's workload format, input dependencies, and output aggregation.

## Features

- **Worker-Pull Task Scheduling**: Workers request tasks dynamically, enabling natural load balancing
- **Lease-Based Fault Tolerance**: Tasks have configurable leases; expired leases trigger automatic task recovery with checkpoint resume
- **Multiple Workloads**: Monte Carlo Pi estimation (with checkpointing), Mandelbrot tile rendering, extensible for new workloads
- **Advanced Scheduling (M9)**: Fair-share scheduling, priority aging, resource-aware worker matching
- **Fault Tolerance (M10)**: Lease fencing, heartbeat renewal, task checkpointing, partition handling, coordinator restart recovery
- **SQLite Persistence**: Job and task state survives coordinator restarts
- **Real-Time Dashboard**: HTTP API + WebSocket for monitoring cluster state
- **Cross-Platform**: Runs on Windows, Linux, macOS (tested on Windows)
- **Pure Go SQLite**: Uses `modernc.org/sqlite` - no CGO dependencies

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      Wi-Fi Network (LAN)                        │
│                                                                 │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐     │
│  │  Laptop 1    │    │  Laptop 2    │    │  Laptop 3    │     │
│  │  Coordinator │◄───│  Worker 1    │    │  Worker 2    │     │
│  │  (Port 50051)│    │  (Slots: 2)  │    │  (Slots: 2)  │     │
│  │  (Port 8080) │    │              │    │              │     │
│  └──────────────┘    └──────────────┘    └──────────────┘     │
│         │                                          ▲            │
│         │                                          │            │
│         ▼                                          │            │
│  ┌──────────────┐                                 │            │
│  │  Laptop 4    │                                 │            │
│  │  Worker 3    │─────────────────────────────────┘            │
│  │  (Slots: 2)  │                                                │
│  └──────────────┘                                                │
└─────────────────────────────────────────────────────────────────┘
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

- **Language**: Go 1.23+
- **RPC**: gRPC with Protocol Buffers
- **Database**: SQLite (pure Go via `modernc.org/sqlite`)
- **Logging**: zerolog
- **WebSocket**: gorilla/websocket
- **Build**: PowerShell scripts

## Quick Start (Local Testing)

### Prerequisites

- Go 1.23+
- PowerShell 5.1+ or PowerShell 7+

### Build

```powershell
cd D:\Projects\nexus
.\scripts\build.ps1
```

This creates three executables in `bin/`:
- `nexus-coordinator.exe`
- `nexus-worker.exe`
- `nexusctl.exe` (CLI tool)

### Start Local Cluster (Single Machine)

```powershell
# Terminal 1: Start coordinator
$env:NEXUS_AUTH_TOKEN = "test-token"
.\bin\nexus-coordinator.exe --grpc-listen=127.0.0.1:50051 --http-listen=127.0.0.1:18080 --database-path=./data/test.db --auth-token=$env:NEXUS_AUTH_TOKEN

# Terminal 2: Start worker 1
.\bin\nexus-worker.exe --coordinator=127.0.0.1:50051 --auth-token=test-token --id=worker-1 --slots=2

# Terminal 3: Start worker 2
.\bin\nexus-worker.exe --coordinator=127.0.0.1:50051 --auth-token=test-token --id=worker-2 --slots=2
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

## Physical LAN Deployment (4 Laptops)

See [docs/lan-deployment.md](docs/lan-deployment.md) for complete instructions.

### Summary

1. **Coordinator (Laptop 1)**: Binds gRPC to `0.0.0.0:50051`, HTTP to `127.0.0.1:8080`
2. **Workers (Laptops 2-4)**: Connect to coordinator's LAN IP on port 50051
3. **Shared Token**: Same `NEXUS_AUTH_TOKEN` on all machines
4. **Firewall**: Open port 50051 on coordinator (Private profile, LocalSubnet only)
5. **Dashboard**: Access at `http://localhost:8080` on coordinator laptop only

### Quick Commands

```powershell
# On Coordinator (Laptop 1)
$env:NEXUS_AUTH_TOKEN = "your-secure-token"
.\scripts\start-coordinator.ps1 -AuthToken $env:NEXUS_AUTH_TOKEN

# On Worker 1 (Laptop 2)
$env:NEXUS_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-1" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEXUS_AUTH_TOKEN

# On Worker 2 (Laptop 3)
$env:NEXUS_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-2" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEXUS_AUTH_TOKEN

# On Worker 3 (Laptop 4)
$env:NEXUS_AUTH_TOKEN = "your-secure-token"
.\scripts\start-worker.ps1 -WorkerId "worker-3" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:NEXUS_AUTH_TOKEN
```

## Supported Workloads

| Workload | Status | Description |
|----------|--------|-------------|
| Monte Carlo Pi | ✅ Implemented | Parallel Pi estimation via random sampling with **checkpointing** |
| Mandelbrot | ✅ Implemented | Tile-based fractal rendering with HSV coloring |
| Matrix Multiply | ⚠️ Planned | Distributed matrix multiplication (placeholder) |

Both **Monte Carlo Pi** (with checkpoint/resume) and **Mandelbrot** are fully implemented end-to-end.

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
| `--database-path` | `data/nexus.db` | SQLite database path |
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

⚠️ **Current implementation uses plaintext gRPC** - suitable only for trusted private LAN environments.

- **Never use on public Wi-Fi or untrusted networks**
- **Dashboard restricted to localhost** (127.0.0.1:8080)
- **Shared token** must be identical on all machines
- **Firewall**: Only open port 50051 on coordinator (Private profile, LocalSubnet)
- **Token rotation**: Generate new tokens periodically

See [docs/security.md](docs/security.md) for complete security documentation.

## Known Limitations

1. **Plaintext transport** - No TLS encryption for gRPC (planned M13)
2. **No dashboard authentication** - Relies on network isolation (planned M13)
3. **Single coordinator** - No HA/failover
4. **Mandelbrot checkpointing** - Not implemented (tile-based complexity)
5. **Windows file locking** - Database may need brief delay on coordinator restart
6. **Race detector** - Cannot run on Windows (requires 64-bit GCC toolchain)
7. **Physical LAN validation** - Requires 4 laptops; not yet executed

## Project Structure

```
nexus/
├── api/nexus/v1/           # Protocol Buffer definitions
├── bin/                    # Compiled executables (ignored by git)
├── cmd/
│   ├── coordinator/        # Coordinator entry point
│   ├── nexusctl/           # CLI tool
│   └── worker/             # Worker entry point
├── configs/                # Configuration examples
├── data/                   # SQLite databases (ignored by git)
├── docs/                   # Documentation
├── internal/
│   ├── compute/            # Workload implementations
│   ├── coordinator/        # Coordinator logic
│   ├── dashboard/          # HTTP/WebSocket API
│   ├── storage/            # SQLite persistence
│   └── worker/             # Worker agent logic
├── scripts/                # PowerShell build/deploy scripts
├── tests/
│   ├── integration/        # Integration tests
│   └── unit/               # Unit tests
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

### Code Quality
```powershell
go vet ./...
gofmt -l .
```

## Roadmap

### Completed Milestones

#### Milestone 5 - Stability & Recovery ✅
- Core coordinator rewrite with proper lifecycle management
- Job state machine: QUEUED → RUNNING → COMPLETED/FAILED/CANCELLED
- Cancellation releases leases, rejects late results
- Idempotent duplicate result handling
- Startup recovery: expired leases requeued, counters reconciled
- SQLite single-connection deadlock fixes
- Real CPU/memory metrics via gopsutil v4
- 9 new reliability tests + WebSocket test

#### Milestone 6 - Dashboard & Guided Setup ✅
- Welcome screen with role selection
- Coordinator Setup Wizard (4 steps)
- Worker Setup Wizard (4 steps with mDNS discovery)
- Real-time cluster dashboard with WebSocket
- Process management (start/stop/restart via UI)
- Embedded assets (HTMX + Alpine.js) - single binary
- mDNS/DNS-SD coordinator discovery
- **Physical LAN validation: PENDING** (requires 4 laptops)

#### Milestone 7 - Benchmarks ✅
- 23 benchmarks across coordinator, worker, integration
- Automated benchmark runner script
- Baseline performance targets documented
- CI/CD integration ready

#### Milestone 8 - Mandelbrot Workload ✅
- Tile-based fractal rendering with configurable resolution
- Smooth HSV coloring with escape-time algorithm
- Result aggregation into complete image
- Worker handler registration

#### Milestone 9 - Advanced Scheduling ✅
- Weighted fair-share scheduling with virtual runtime tracking
- Priority aging to prevent starvation (cap at 10)
- Resource-aware worker matching (CPU, memory, cores, slots)
- Lease-specific slot reservations with heartbeat reconciliation
- Fair-share state persistence across coordinator restarts
- Dashboard: priority/share-weight inputs, scheduling info display
- 6 comprehensive unit tests for scheduling behavior

#### Milestone 10 - Fault Tolerance ✅
- Lease persistence with fencing tokens
- Heartbeat-based lease renewal with acknowledgements
- Task checkpointing with `CheckpointableTaskHandler` interface
- Monte Carlo Pi checkpoint/resume implementation
- Network partition handling with stale-worker fencing
- Faster dead-worker detection via heartbeat thresholds
- Coordinator restart recovery with checkpoint preservation
- Dashboard observability for recovery status

### Upcoming Milestones

| Milestone | Objective | Status |
|-----------|-----------|--------|
| M11 | Real Host/Worker & Cluster Management | 🟡 Planned |
| M12 | Universal Workload Runtime & Adapter SDK | 🟡 Planned |
| M13 | Security, Permissions & Execution Isolation | 🟡 Planned |
| M14 | Windows Desktop App (Wails/Tauri) | 🟡 Planned |
| M15 | Application & Process Discovery | 🟡 Planned |
| M16 | Workload Intelligence & Offloading Compatibility | 🟡 Planned |
| M17 | System-wide Automatic, Manual & Hybrid Distribution | 🟡 Planned |
| M18 | Native Application Integrations (Blender, FFmpeg, etc.) | 🟡 Planned |
| M19 | Distributed Image/3D Rendering | 🟡 Planned |
| M20 | Distributed Video Rendering | 🟡 Planned |
| M21 | Distributed AI Workloads | 🟡 Planned |

See [docs/ROADMAP.md](docs/ROADMAP.md) for detailed milestone breakdown.

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run full test suite
5. Submit pull request

## Support

For issues and questions, please use the issue tracker.