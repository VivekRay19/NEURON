# M16: Application & Process Discovery Intelligence

## Overview

Milestone 16 establishes the foundation for application-aware workload distribution by implementing a comprehensive application and process discovery system. This milestone provides the intelligence layer that identifies running applications, classifies them into meaningful categories, matches them with available adapters, and assesses their offloading potential.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Application Discovery Service                │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────┐  │
│  │ Process Discovery│  │ App Classifier   │  │ App Registry │  │
│  │ (gopsutil v4)    │  │ (80+ rules)      │  │ (SQLite)     │  │
│  └────────┬─────────┘  └────────┬─────────┘  └──────┬───────┘  │
│           │                     │                    │          │
│           ▼                     ▼                    ▼          │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                    Adapter Matcher                          │ │
│  │  (Category/Executable/Name matching, Confidence scoring)   │ │
│  └────────────────────────────────────────────────────────────┘ │
│                            │                                     │
│                            ▼                                     │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                  Workload Intelligence                      │ │
│  │  (Offloadability, Resource estimates, Speedup prediction)  │ │
│  └────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Wails Desktop Integration                    │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │
│  │Applications  │  │  Search/     │  │  Detail View         │  │
│  │Page (React)  │  │  Filter/     │  │  (Processes, Adapter │  │
│  │              │  │  Sort        │  │   Match, Assessment) │  │
│  └──────────────┘  └──────────────┘  └──────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

## Components

### 1. Process Discovery Engine (`internal/discovery/process_discovery.go`)

Cross-platform process enumeration using gopsutil v4 with Windows-specific extensions:

- **Enumeration**: Lists all running processes with PID, name, executable path, command line, parent PID
- **Metrics**: CPU percentage, memory percentage, creation time, status, username
- **Windows Extensions**: Process priority, thread count
- **Filtering**: Configurable minimum CPU/memory thresholds, system process inclusion
- **Refresh Interval**: Default 30 seconds, configurable

### 2. Application Classification Registry (`internal/discovery/app_classifier.go`)

Rule-based classification with 80+ built-in rules across 12 categories:

| Category | Examples |
|----------|----------|
| **IDE** | VS Code, Visual Studio, JetBrains (GoLand, IntelliJ, PyCharm, WebStorm, Rider, CLion) |
| **Development** | Git, GitHub Desktop, Docker, Node.js, Go, Rust |
| **Browser** | Chrome, Edge, Firefox, Brave, Opera, Vivaldi |
| **Video** | DaVinci Resolve, Premiere Pro, After Effects, Vegas Pro, HitFilm |
| **3D** | Blender, Maya, 3ds Max, Cinema 4D, Houdini, Unreal Engine, Unity, Godot |
| **AI/ML** | Python, Jupyter, Anaconda, Ollama, LM Studio, llama.cpp, Stable Diffusion, ComfyUI |
| **Data Processing** | Excel, Power BI, Tableau, Power Query |
| **Office** | Word, PowerPoint, Outlook, OneNote |
| **Communication** | Teams, Slack, Discord, Zoom, Skype, Telegram, WhatsApp |
| **Gaming** | Steam, Epic Games, Origin, EA App, Ubisoft Connect, GOG Galaxy, Battle.net |
| **System** | svchost, lsass, csrss, wininit, services, explorer, dwm, etc. |
| **Unknown** | Unclassified processes |

**Extensibility**: Custom rules can be added via `AppClassifier.AddRule()` with priority-based evaluation.

### 3. Application Registry (`internal/discovery/app_registry.go`)

SQLite-based persistence for discovered applications:

- **Schema**: Applications table with ID, name, category, executable path, version, publisher, timestamps, process count, aggregated metrics
- **Process History**: Separate table tracking process snapshots per scan
- **CRUD Operations**: Save, retrieve, list with filtering by category, pagination
- **Statistics**: Total applications, by category, with adapters, process records
- **Cleanup**: TTL-based cleanup of old process records (default 7 days)

### 4. Adapter Matcher (`internal/discovery/adapter_matcher.go`)

Matches discovered applications to registered adapters:

- **Matching Strategies**:
  - Executable path (exact)
  - Application name (case-insensitive)
  - Category → Workload type mapping
- **Confidence Scoring**: 0.0-1.0 based on match type and adapter trust status
- **Caching**: 5-minute TTL cache for performance
- **Compatibility Check**: Verifies adapter supports the workload type and is enabled/trusted

**Category to Workload Type Mapping**:
- IDE/Development → `code_execution`
- Browser → `web_browsing`
- Video → `video_rendering`
- 3D → `3d_rendering`
- AI → `ai_inference`
- Data Processing → `data_processing`
- Office → `document_processing`
- Communication → `communication`
- Gaming → `gaming`
- System → `system`

### 5. Workload Intelligence (`internal/discovery/workload_intelligence.go`)

Assesses offloading potential for each application:

**Offloadability Levels**:
- `not_supported` - No adapter, system process, or fundamental incompatibility
- `potential` - Adapter exists but not trusted/configured
- `ready` - Adapter available, trusted, compatible
- `active` - Currently running distributed workload
- `unknown` - Insufficient data

**Resource Estimation**: Category-based heuristics for CPU%, RAM, GPU VRAM, disk, network, duration, parallelizability, checkpointability, preferred worker count

**Speedup Calculation**: Amdahl's law approximation based on parallelizability and worker count

**Cost Estimation**: $0.01 per process-hour (placeholder)

**Constraint Identification**: GPU requirements, interactive nature, real-time constraints, adapter trust status

**Confidence Scoring**: Combines adapter match quality, category confidence, process count

### 6. Application Discovery Service (`internal/discovery/app_discovery.go`)

Unified service orchestrating all components:

- **Lifecycle**: Start/Stop with context cancellation
- **Background Tasks**: 60-second periodic registry updates, workload assessments, cache cleanup
- **Status Reporting**: Comprehensive status including process discovery stats, registry stats, workload intelligence stats
- **Public API**: GetApplicationsWithAssessments, GetApplicationDetail, GetStatus, GetOffloadRecommendations

### 7. Desktop Integration

**Frontend** (`desktop/frontend/src/pages/Applications.tsx`):
- Search by name, executable path, category
- Filter by category (12 options) and offload potential (6 options)
- Sort by name, category, CPU%, memory%, potential (ascending/descending)
- Expandable cards showing detail view with:
  - Basic info (ID, category, potential, last seen)
  - Adapter match details (name, version, compatibility, trust, confidence, reason)
  - Workload assessment (confidence, speedup, time saved, resource estimates, constraints, recommended adapters)
  - Running processes table (PID, name, CPU%, memory%, status, threads)

**Backend Bindings** (`internal/desktop/app.go`):
- `GetDiscoveredApplications()` - List all applications with assessments
- `GetApplicationDetail(exePath)` - Detailed view for single application
- `GetDiscoveryStatus()` - Service status and statistics
- `StartDiscovery()` / `StopDiscovery()` - Lifecycle control
- `GetOffloadRecommendations()` - List of applications ready/potential for offloading

**Navigation**: Added "Applications" to View menu with Zap icon

## Security Considerations

- **No Credential Collection**: Discovery only reads process metadata (name, path, CPU, memory)
- **No Memory Reading**: Does not read process memory or inject code
- **No Process Modification**: Does not suspend, terminate, or modify processes
- **Windows ACLs**: Respects process access permissions; gracefully handles "Access Denied"
- **No Network Exposure**: Discovery runs locally; no data sent externally
- **SQLite Registry**: Local file at `data/discovery.db`; no network database

## Configuration

```go
DiscoveryConfig {
    RefreshInterval:     30 * time.Second,    // Process scan interval
    EnabledCategories:   []ApplicationCategory{}, // Empty = all categories
    MinCPUPercent:       0.1,                 // Minimum CPU% to include
    MinMemoryPercent:    0.1,                 // Minimum Memory% to include
    IncludeSystemProcs:  false,               // Include system processes
    EnableAdapterMatch:  true,                // Enable adapter matching
}
```

## Usage

### Starting Discovery

```go
// Via Wails binding
await window.go.main.App.StartDiscovery()

// Or programmatically
appDiscoverySvc.Start(ctx)
```

### Getting Applications

```go
// Via Wails binding
const apps = await window.go.main.App.GetDiscoveredApplications()

// Or programmatically
apps := appDiscoverySvc.GetApplicationsWithAssessments()
```

### Getting Offload Recommendations

```go
// Via Wails binding
const recommendations = await window.go.main.App.GetOffloadRecommendations()

// Or programmatically
assessments := workloadIntel.GetOffloadRecommendations(ctx)
ready := workloadIntel.GetReadyToOffload(ctx)
potential := workloadIntel.GetPotentialOffload(ctx)
```

## Limitations

1. **No Execution Offloading**: M16 establishes discovery and intelligence only. Actual workload offloading requires M17+.
2. **Heuristic Classification**: Rules-based classification may misclassify unknown applications.
3. **Category-Based Estimates**: Resource estimates use category heuristics, not per-application measurement.
4. **Adapter Trust Required**: Untrusted adapters require manual approval before offloading.
5. **Fixed Registry Path**: SQLite database at `data/discovery.db` (not yet configurable).
6. **No GPU Detection**: GPU vendor/capability detection not implemented (category heuristics only).

## Future Work (M17+)

- **M17**: Workload Intelligence & Offloading Compatibility - Adapter framework, task compatibility, benefit estimation
- **M18**: System-wide Automatic, Manual & Hybrid Distribution - User preferences, dynamic allocation, host protection
- **M19**: Native Application Integrations - Blender, FFmpeg, Python, IDE adapters
- **M20**: Distributed Image/3D Rendering - Blender tile/frame/sample rendering
- **M21**: Distributed Video Rendering - FFmpeg frame distribution, assembly, encoding
- **M22**: Distributed AI Workloads - Independent inference, model management

## Testing

```bash
# Unit tests
go test ./internal/discovery/... -count=1

# Integration tests
go test ./tests/integration/... -count=1

# All tests
go test ./... -count=1

# Go vet
go vet ./...
```

## Build Verification

```bash
# Go build
go build ./...

# Frontend build
cd desktop/frontend && npm run build

# Wails build
wails build
```