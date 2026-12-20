# Milestone 6: User-Friendly Cluster Management Dashboard & Guided Setup

## Implementation Plan

### Phase 1: Architecture & UX Planning âœ“ (Current)
- [x] Inspect existing project architecture
- [x] Choose frontend technology (Go templates + HTMX + Alpine.js)
- [x] Design new API endpoints
- [x] Plan process management layer
- [ ] Define data flows and state management

### Phase 2: Dashboard Foundation
- [ ] Embed HTMX + Alpine.js as static assets
- [ ] Create base layout template with navigation
- [ ] Implement welcome screen with role selection
- [ ] Add Simple/Advanced mode toggle
- [ ] Create reusable UI components (cards, modals, forms)
- [ ] Add loading/error/empty states

### Phase 3: Guided Setup Wizards
- [ ] Coordinator Setup Wizard
  - [ ] Environment validation
  - [ ] IP/port detection
  - [ ] Token generation/loading
  - [ ] Process start/verify
- [ ] Worker Setup Wizard
  - [ ] Coordinator discovery (manual + mDNS)
  - [ ] Connectivity test
  - [ ] Registration/verification
- [ ] Setup state persistence

### Phase 4: Cluster Management Dashboard
- [ ] Cluster overview (status, workers, jobs)
- [ ] Worker cards with real-time status
- [ ] Job submission UI (Monte Carlo Pi presets)
- [ ] Live progress via WebSocket
- [ ] Activity feed
- [ ] Process lifecycle controls (start/stop/restart)

### Phase 5: Process Management Layer
- [ ] Process manager service (start/stop/restart/monitor)
- [ ] Safe process argument handling
- [ ] Health checks and auto-recovery
- [ ] Graceful shutdown coordination

### Phase 6: Network & Discovery
- [ ] mDNS/DNS-SD for coordinator discovery
- [ ] Network diagnostics endpoint
- [ ] Connectivity validation UI

### Phase 7: Testing & Reliability
- [ ] Frontend unit tests
- [ ] Backend API tests for new endpoints
- [ ] Process lifecycle tests
- [ ] Integration tests for setup flows
- [ ] All existing tests still pass

### Phase 8: Packaging & Documentation
- [ ] Build single binary with embedded assets
- [ ] Update user documentation
- [ ] Create quick-start guide for non-technical users

---

## Technical Architecture

### Frontend Stack
- **Template Engine**: Go `html/template` with embedded assets
- **Interactivity**: HTMX 1.9+ (via CDN or embedded)
- **Reactive Components**: Alpine.js 3.13+ (via CDN or embedded)
- **Styling**: Custom CSS with CSS variables, responsive grid
- **Icons**: Heroicons or similar (embedded SVG)

### Backend Extensions
1. **SetupController** (`internal/setup/`)
   - Coordinator setup state machine
   - Worker setup state machine
   - Environment validation
   - Process lifecycle management

2. **ProcessManager** (`internal/process/`)
   - Safe process launch/termination
   - Health monitoring
   - Log capture
   - Graceful shutdown

3. **Extended HTTP API** (add to `internal/dashboard/`)
   - `POST /api/setup/coordinator/start` - Start coordinator setup
   - `GET /api/setup/coordinator/status` - Get setup progress
   - `POST /api/setup/worker/start` - Start worker setup
   - `GET /api/setup/worker/status` - Get worker setup progress
   - `POST /api/process/coordinator/start` - Start coordinator process
   - `POST /api/process/coordinator/stop` - Stop coordinator process
   - `POST /api/process/worker/start` - Start worker process
   - `POST /api/process/worker/stop` - Stop worker process
   - `GET /api/process/status` - Get all process statuses
   - `GET /api/network/discover` - Discover coordinators via mDNS
   - `POST /api/network/test` - Test connectivity to coordinator

4. **ClusterDiscovery** (`internal/discovery/`)
   - mDNS announcement for coordinator
   - mDNS browsing for workers
   - Fallback to manual entry

### Data Models

```go
// SetupState represents the wizard progress
type SetupState struct {
    Step        string            `json:"step"`
    Status      string            `json:"status"` // pending, running, success, error
    Message     string            `json:"message"`
    Data        map[string]any    `json:"data"`
    Error       string            `json:"error,omitempty"`
}

// ProcessStatus represents a managed process
type ProcessStatus struct {
    Name        string    `json:"name"`
    Role        string    `json:"role"` // coordinator, worker
    PID         int       `json:"pid"`
    Status      string    `json:"status"` // stopped, starting, running, stopping, error
    StartedAt   time.Time `json:"started_at,omitempty"`
    Error       string    `json:"error,omitempty"`
    Config      map[string]any `json:"config,omitempty"`
}

// NetworkInfo for discovery
type NetworkInfo struct {
    LocalIPs    []string `json:"local_ips"`
    CoordinatorIP string  `json:"coordinator_ip,omitempty"`
    Port        int      `json:"port"`
    Reachable   bool     `json:"reachable"`
}
```

---

## UX Flow Design

### Welcome Screen
```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚         NEURON Cluster Computing     â”‚
â”‚                                     â”‚
â”‚  "Connect multiple computers        â”‚
â”‚   together to solve large           â”‚
â”‚   computing tasks as a team."       â”‚
â”‚                                     â”‚
â”‚  [ Create New Cluster ]  [primary]  â”‚
â”‚  [ Join Existing Cluster ] [secondary]
â”‚                                     â”‚
â”‚  [ View Current Cluster ] [ghost]   â”‚
â”‚  [ Settings ] [ghost]               â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Coordinator Setup Wizard
```
Step 1: Environment Check
â”œâ”€â”€ Go binary detected âœ“
â”œâ”€â”€ Port 50051 available âœ“
â”œâ”€â”€ Port 8080 available âœ“
â”œâ”€â”€ Data directory writable âœ“
â””â”€â”€ [ Continue ]

Step 2: Network Configuration
â”œâ”€â”€ Detected IP: 192.168.1.42
â”œâ”€â”€ gRPC Port: 50051 (LAN)
â”œâ”€â”€ HTTP Port: 8080 (localhost only)
â”œâ”€â”€ [ Auto-detect ] [ Manual Entry ]
â””â”€â”€ [ Continue ]

Step 3: Security
â”œâ”€â”€ Generated token: abc123... (copy button)
â”œâ”€â”€ [ Regenerate ] [ Save to file ]
â””â”€â”€ [ Continue ]

Step 4: Starting Coordinator
â”œâ”€â”€ Launching process... âœ“
â”œâ”€â”€ gRPC server listening âœ“
â”œâ”€â”€ HTTP server listening âœ“
â”œâ”€â”€ Database initialized âœ“
â””â”€â”€ [ Finish ]
```

### Worker Setup Wizard
```
Step 1: Coordinator Connection
â”œâ”€â”€ [ Discover Automatically ] (mDNS)
â”œâ”€â”€ [ Manual Entry: IP:Port ]
â””â”€â”€ [ Test Connection ]

Step 2: Authentication
â”œâ”€â”€ Enter cluster token: [__________]
â””â”€â”€ [ Test Auth ]

Step 3: Resources
â”œâ”€â”€ CPU Cores: 8 (detected)
â”œâ”€â”€ Computing Slots: [4] (slider 1-8)
â””â”€â”€ [ Continue ]

Step 4: Starting Worker
â”œâ”€â”€ Connecting to coordinator... âœ“
â”œâ”€â”€ Authentication... âœ“
â”œâ”€â”€ Registered as worker-2 âœ“
â”œâ”€â”€ Heartbeat confirmed âœ“
â””â”€â”€ [ Finish ]
```

### Main Dashboard (Simple Mode)
```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ NEURON Cluster          [Simple â–¼] [Advanced] [Settings]    â”‚
â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤
â”‚ CLUSTER OVERVIEW                         WORKERS (3)       â”‚
â”‚ â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”‚
â”‚ â”‚ Status: â— RUNNING               â”‚   â”‚ worker-1        â”‚  â”‚
â”‚ â”‚ Coordinator: laptop-1.local     â”‚   â”‚ â— ONLINE  2/2   â”‚  â”‚
â”‚ â”‚ Workers: 3/3 online             â”‚   â”‚ 0% CPU  2 tasks â”‚  â”‚
â”‚ â”‚ Slots: 6 total, 6 available     â”‚   â”‚ Last: 2s ago    â”‚  â”‚
â”‚ â”‚ Jobs: 1 active, 12 completed    â”‚   â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤  â”‚
â”‚ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â”‚ worker-2        â”‚  â”‚
â”‚                                       â”‚ â— ONLINE  2/2   â”‚  â”‚
â”‚ SUBMIT JOB                             â”‚ 0% CPU  1 task  â”‚  â”‚
â”‚ â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”‚ Last: 5s ago    â”‚  â”‚
â”‚ â”‚ Monte Carlo Pi  [Quick] [Normal]â”‚   â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤  â”‚
â”‚ â”‚ Samples: [30,000,000 â–¼]         â”‚   â”‚ worker-3        â”‚  â”‚
â”‚ â”‚ [ Start Job ] [primary]         â”‚   â”‚ â—‹ OFFLINE       â”‚  â”‚
â”‚ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â”‚ Last: 2h ago    â”‚  â”‚
â”‚                                       â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â”‚
â”‚ RECENT ACTIVITY                          [Manage Workers]  â”‚
â”‚ â€¢ 10:42:15  Job completed (Pi: 3.14159)                    â”‚
â”‚ â€¢ 10:41:03  worker-3 joined cluster                        â”‚
â”‚ â€¢ 10:39:22  worker-1 disconnected (recovering tasks)      â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

---

## API Extensions

### Setup API
```
POST   /api/setup/coordinator/start     # Begin coordinator setup
GET    /api/setup/coordinator/status    # Get setup progress (SSE or polling)
POST   /api/setup/coordinator/step      # Complete a step
POST   /api/setup/worker/start          # Begin worker setup
GET    /api/setup/worker/status         # Get worker setup progress
POST   /api/setup/worker/step           # Complete worker step
```

### Process Management API
```
GET    /api/process/status              # All process statuses
POST   /api/process/coordinator/start   # Start coordinator
POST   /api/process/coordinator/stop    # Stop coordinator
POST   /api/process/coordinator/restart # Restart coordinator
POST   /api/process/worker/start        # Start worker
POST   /api/process/worker/stop         # Stop worker
POST   /api/process/worker/restart      # Restart worker
```

### Network & Discovery API
```
GET    /api/network/discover            # Discover coordinators (mDNS)
POST   /api/network/test                # Test connection to coordinator
  Body: { "host": "192.168.1.10", "port": 50051 }
  Response: { "reachable": true, "latency_ms": 2 }
```

---

## Implementation Priorities

1. **Week 1**: Base templates, HTMX/Alpine integration, welcome screen, role selection
2. **Week 2**: Setup wizards (coordinator + worker), process manager, extended API
3. **Week 4**: Dashboard components (cluster overview, workers, jobs), WebSocket integration
4. **Week 5**: Network discovery, process lifecycle, testing, packaging

---

## Risk Mitigation

| Risk | Mitigation |
|------|------------|
| Frontend complexity | Start with minimal HTMX, add Alpine only where needed |
| Process management on Windows | Use `os.StartProcess` with proper cleanup, test thoroughly |
| mDNS discovery reliability | Fallback to manual entry; don't block on discovery |
| Token security in UI | Never log tokens; use secure copy; clear on navigation |
| Process orphan on crash | PID file tracking; cleanup on dashboard restart |
| Asset embedding size | Minify CSS/JS; use CDN fallback for HTMX/Alpine |

---

## Dependencies (Zero-Cost)

| Dependency | Purpose | License |
|------------|---------|---------|
| github.com/gorilla/websocket | WebSocket (already used) | BSD-2 |
| github.com/grandcat/zeroconf | mDNS/DNS-SD discovery | MIT |
| HTMX (embedded) | Hypermedia interactions | BSD-0 |
| Alpine.js (embedded) | Reactive components | MIT |

All dependencies are free, open-source, and have permissive licenses.

---

## File Structure Changes

```
neuron/
â”œâ”€â”€ cmd/
â”‚   â”œâ”€â”€ coordinator/main.go           # Updated: embed assets, add setup routes
â”‚   â”œâ”€â”€ worker/main.go                # Minor: add process info endpoint
â”‚   â””â”€â”€ neuronctl/main.go              # Unchanged
â”œâ”€â”€ internal/
â”‚   â”œâ”€â”€ coordinator/                  # Unchanged (core logic)
â”‚   â”œâ”€â”€ worker/                       # Unchanged (core logic)
â”‚   â”œâ”€â”€ compute/                      # Unchanged
â”‚   â”œâ”€â”€ storage/                      # Unchanged
â”‚   â”œâ”€â”€ dashboard/
â”‚   â”‚   â”œâ”€â”€ http.go                   # Extended with new routes
â”‚   â”‚   â””â”€â”€ templates/                # NEW: Go templates
â”‚   â”œâ”€â”€ setup/                        # NEW: Setup wizards
â”‚   â”‚   â”œâ”€â”€ coordinator.go
â”‚   â”‚   â”œâ”€â”€ worker.go
â”‚   â”‚   â””â”€â”€ state.go
â”‚   â”œâ”€â”€ process/                      # NEW: Process management
â”‚   â”‚   â”œâ”€â”€ manager.go
â”‚   â”‚   â””â”€â”€ windows.go                # Windows-specific process ops
â”‚   â”œâ”€â”€ discovery/                    # NEW: mDNS discovery
â”‚   â”‚   â”œâ”€â”€ announce.go
â”‚   â”‚   â””â”€â”€ browse.go
â”‚   â””â”€â”€ storage/                      # Unchanged
â”œâ”€â”€ web/                              # NEW: Frontend source (for dev)
â”‚   â”œâ”€â”€ static/
â”‚   â”‚   â”œâ”€â”€ css/dashboard.css
â”‚   â”‚   â””â”€â”€ js/app.js
â”‚   â””â”€â”€ templates/
â”‚       â”œâ”€â”€ base.html
â”‚       â”œâ”€â”€ welcome.html
â”‚       â”œâ”€â”€ setup-coordinator.html
â”‚       â”œâ”€â”€ setup-worker.html
â”‚       â”œâ”€â”€ dashboard.html
â”‚       â””â”€â”€ partials/
â”‚           â”œâ”€â”€ worker-card.html
â”‚           â”œâ”€â”€ job-form.html
â”‚           â””â”€â”€ activity-feed.html
â”œâ”€â”€ scripts/                          # Updated build script
â”œâ”€â”€ docs/
â”‚   â”œâ”€â”€ milestone-6-plan.md           # This file
â”‚   â”œâ”€â”€ user-guide.md                 # NEW: Non-technical guide
â”‚   â””â”€â”€ ...                           # Updated existing docs
â””â”€â”€ tests/
    â”œâ”€â”€ unit/
    â”œâ”€â”€ integration/
    â””â”€â”€ e2e/                          # NEW: End-to-end tests
```

---

## Acceptance Criteria Tracking

| Criterion | Status | Notes |
|-----------|--------|-------|
| Graphical launcher | Planned | Single binary with embedded UI |
| Role selection (Coordinator/Worker) | Planned | Welcome screen |
| Coordinator setup wizard | Planned | 4-step guided flow |
| Worker setup wizard | Planned | Discovery + manual entry |
| Network validation | Planned | Connectivity test endpoint |
| Dashboard reflects actual state | Planned | WebSocket + polling |
| Job submission via UI | Planned | Monte Carlo Pi presets |
| Live progress | Planned | WebSocket updates |
| Worker monitoring | Planned | Worker cards with metrics |
| Error handling | Planned | User-friendly messages |
| Localhost-only dashboard | âœ“ Done | Already implemented |
| Auth token security | âœ“ Done | No logging, secure copy |
| Existing tests pass | âœ“ Done | 15 unit + 3 integration |
| New tests for new features | Planned | API, process, setup tests |
| Physical LAN testing | Pending | Requires 4 laptops |
| Documentation | Planned | User guide + updated docs |

---

## Next Steps

1. **Immediate**: Create `internal/setup/`, `internal/process/`, `internal/discovery/` packages
2. **Immediate**: Add HTMX + Alpine.js as embedded assets
3. **Immediate**: Create base Go template structure
4. **Then**: Implement welcome screen and role selection
5. **Then**: Build coordinator setup wizard
6. **Then**: Build worker setup wizard
7. **Then**: Main dashboard with live updates
8. **Finally**: Testing, packaging, documentation

---

*This plan will be updated as implementation progresses.*
