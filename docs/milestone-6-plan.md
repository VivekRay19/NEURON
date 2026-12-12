# Milestone 6: User-Friendly Cluster Management Dashboard & Guided Setup

## Implementation Plan

### Phase 1: Architecture & UX Planning ✓ (Current)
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
┌─────────────────────────────────────┐
│         NEXUS Cluster Computing     │
│                                     │
│  "Connect multiple computers        │
│   together to solve large           │
│   computing tasks as a team."       │
│                                     │
│  [ Create New Cluster ]  [primary]  │
│  [ Join Existing Cluster ] [secondary]
│                                     │
│  [ View Current Cluster ] [ghost]   │
│  [ Settings ] [ghost]               │
└─────────────────────────────────────┘
```

### Coordinator Setup Wizard
```
Step 1: Environment Check
├── Go binary detected ✓
├── Port 50051 available ✓
├── Port 8080 available ✓
├── Data directory writable ✓
└── [ Continue ]

Step 2: Network Configuration
├── Detected IP: 192.168.1.42
├── gRPC Port: 50051 (LAN)
├── HTTP Port: 8080 (localhost only)
├── [ Auto-detect ] [ Manual Entry ]
└── [ Continue ]

Step 3: Security
├── Generated token: abc123... (copy button)
├── [ Regenerate ] [ Save to file ]
└── [ Continue ]

Step 4: Starting Coordinator
├── Launching process... ✓
├── gRPC server listening ✓
├── HTTP server listening ✓
├── Database initialized ✓
└── [ Finish ]
```

### Worker Setup Wizard
```
Step 1: Coordinator Connection
├── [ Discover Automatically ] (mDNS)
├── [ Manual Entry: IP:Port ]
└── [ Test Connection ]

Step 2: Authentication
├── Enter cluster token: [__________]
└── [ Test Auth ]

Step 3: Resources
├── CPU Cores: 8 (detected)
├── Computing Slots: [4] (slider 1-8)
└── [ Continue ]

Step 4: Starting Worker
├── Connecting to coordinator... ✓
├── Authentication... ✓
├── Registered as worker-2 ✓
├── Heartbeat confirmed ✓
└── [ Finish ]
```

### Main Dashboard (Simple Mode)
```
┌─────────────────────────────────────────────────────────────┐
│ NEXUS Cluster          [Simple ▼] [Advanced] [Settings]    │
├─────────────────────────────────────────────────────────────┤
│ CLUSTER OVERVIEW                         WORKERS (3)       │
│ ┌─────────────────────────────────┐   ┌─────────────────┐  │
│ │ Status: ● RUNNING               │   │ worker-1        │  │
│ │ Coordinator: laptop-1.local     │   │ ● ONLINE  2/2   │  │
│ │ Workers: 3/3 online             │   │ 0% CPU  2 tasks │  │
│ │ Slots: 6 total, 6 available     │   │ Last: 2s ago    │  │
│ │ Jobs: 1 active, 12 completed    │   ├─────────────────┤  │
│ └─────────────────────────────────┘   │ worker-2        │  │
│                                       │ ● ONLINE  2/2   │  │
│ SUBMIT JOB                             │ 0% CPU  1 task  │  │
│ ┌─────────────────────────────────┐   │ Last: 5s ago    │  │
│ │ Monte Carlo Pi  [Quick] [Normal]│   ├─────────────────┤  │
│ │ Samples: [30,000,000 ▼]         │   │ worker-3        │  │
│ │ [ Start Job ] [primary]         │   │ ○ OFFLINE       │  │
│ └─────────────────────────────────┘   │ Last: 2h ago    │  │
│                                       └─────────────────┘  │
│ RECENT ACTIVITY                          [Manage Workers]  │
│ • 10:42:15  Job completed (Pi: 3.14159)                    │
│ • 10:41:03  worker-3 joined cluster                        │
│ • 10:39:22  worker-1 disconnected (recovering tasks)      │
└─────────────────────────────────────────────────────────────┘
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
nexus/
├── cmd/
│   ├── coordinator/main.go           # Updated: embed assets, add setup routes
│   ├── worker/main.go                # Minor: add process info endpoint
│   └── nexusctl/main.go              # Unchanged
├── internal/
│   ├── coordinator/                  # Unchanged (core logic)
│   ├── worker/                       # Unchanged (core logic)
│   ├── compute/                      # Unchanged
│   ├── storage/                      # Unchanged
│   ├── dashboard/
│   │   ├── http.go                   # Extended with new routes
│   │   └── templates/                # NEW: Go templates
│   ├── setup/                        # NEW: Setup wizards
│   │   ├── coordinator.go
│   │   ├── worker.go
│   │   └── state.go
│   ├── process/                      # NEW: Process management
│   │   ├── manager.go
│   │   └── windows.go                # Windows-specific process ops
│   ├── discovery/                    # NEW: mDNS discovery
│   │   ├── announce.go
│   │   └── browse.go
│   └── storage/                      # Unchanged
├── web/                              # NEW: Frontend source (for dev)
│   ├── static/
│   │   ├── css/dashboard.css
│   │   └── js/app.js
│   └── templates/
│       ├── base.html
│       ├── welcome.html
│       ├── setup-coordinator.html
│       ├── setup-worker.html
│       ├── dashboard.html
│       └── partials/
│           ├── worker-card.html
│           ├── job-form.html
│           └── activity-feed.html
├── scripts/                          # Updated build script
├── docs/
│   ├── milestone-6-plan.md           # This file
│   ├── user-guide.md                 # NEW: Non-technical guide
│   └── ...                           # Updated existing docs
└── tests/
    ├── unit/
    ├── integration/
    └── e2e/                          # NEW: End-to-end tests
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
| Localhost-only dashboard | ✓ Done | Already implemented |
| Auth token security | ✓ Done | No logging, secure copy |
| Existing tests pass | ✓ Done | 15 unit + 3 integration |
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