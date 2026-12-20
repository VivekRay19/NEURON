# Application Adapter Architecture

## Overview

This document describes the architecture for integrating applications with NEURON through adapters. The adapter system bridges the gap between discovered applications and the NEURON Distributed Computing Platform.

## Adapter Integration Flow

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚  Discovered     â”‚â”€â”€â”€â”€â–¶â”‚  Adapter        â”‚â”€â”€â”€â”€â–¶â”‚  Workload       â”‚
â”‚  Application    â”‚     â”‚  Matcher        â”‚     â”‚  Intelligence   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜     â””â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”˜     â””â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                                 â”‚                       â”‚
                                 â–¼                       â–¼
                        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
                        â”‚  Adapter        â”‚     â”‚  Offloading     â”‚
                        â”‚  Registry       â”‚     â”‚  Decision       â”‚
                        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜     â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

## Adapter Manifest Extensions

For application discovery integration, adapters declare supported applications in their manifest:

```json
{
  "id": "com.neuron.adapters.blender",
  "name": "Blender Render Farm",
  "version": "2.1.0",
  "description": "Distributed Blender rendering via tile-based parallelization",
  "publisher": "NEURON Team",
  "supported_workload_types": ["3d_rendering"],
  "supported_applications": [
    {
      "id": "blender",
      "display_name": "Blender",
      "executable": "blender.exe",
      "version": "4.0",
      "process_ids": [],
      "os": "windows",
      "arch": "amd64"
    }
  ],
  "required_capabilities": [
    "submit_workloads",
    "remote_execution", 
    "request_cpu",
    "request_memory",
    "request_gpu"
  ],
  "supports_discovery": true,
  "supports_aggregation": true,
  "supports_checkpointing": true
}
```

## Discovery-to-Adapter Matching

### Matching Strategies

1. **Executable Path Match** (Highest Confidence)
   - Exact match of discovered executable path to adapter's `supported_applications[].executable`
   - Confidence: 0.95

2. **Application Name Match** (High Confidence)
   - Case-insensitive match of discovered process name to adapter's `supported_applications[].id` or `display_name`
   - Confidence: 0.85

3. **Category Match** (Medium Confidence)
   - Map application category to workload type, match adapters supporting that workload type
   - Confidence: 0.70

### Confidence Calculation

```go
type AdapterMatch struct {
    AdapterID       string
    AdapterName     string
    AdapterVersion  string
    Trusted         bool
    Compatible      bool
    RequiredCaps    []string
    AvailableCaps   []string
    MatchConfidence float64  // 0.0 - 1.0
    MatchReason     string
}
```

**Trust Factor**: If adapter is trusted, confidence += 0.1. If not trusted, confidence -= 0.2.

## Workload Offloading Decision

### Offloadability Levels

| Level | Description | Action |
|-------|-------------|--------|
| `not_supported` | No adapter, system process, or fundamental incompatibility | Show as informational only |
| `potential` | Adapter exists but not trusted/configured | Show with warning, require manual approval |
| `ready` | Adapter available, trusted, compatible | Enable offloading in UI |
| `active` | Currently running distributed workload | Show status, allow monitoring/control |
| `unknown` | Insufficient data | Show as unknown, suggest re-scan |

### Decision Factors

1. **Adapter Availability**: At least one compatible adapter registered
2. **Adapter Trust**: Adapter must be trusted (or user explicitly approves)
3. **Capability Match**: Adapter provides all required capabilities
3. **Resource Compatibility**: Worker has required CPU/GPU/memory
4. **Cost-Benefit**: Estimated speedup > 1.2x (configurable threshold)

## Adapter Capabilities for Discovery

### Required Capabilities

| Capability | Description |
|------------|-------------|
| `submit_workloads` | Ability to submit workloads to coordinator |
| `remote_execution` | Execute code on remote workers |
| `request_cpu` | Request CPU resources |
| `request_memory` | Request memory resources |
| `request_gpu` | Request GPU resources (for 3D/AI/Video) |

### Optional Capabilities

| Capability | Description |
|------------|-------------|
| `read_input_assets` | Read input files from shared storage |
| `write_output_assets` | Write output files to shared storage |
| `checkpointing` | Support for task checkpointing |
| `streaming` | Real-time data streaming |
| `dependencies` | Handle inter-task dependencies |

## Adapter Registration for Discovery

### Automatic Registration

Adapters supporting discovery should:

1. Set `supports_discovery: true` in manifest
2. Declare `supported_applications` with executable names/paths
3. Implement `DiscoverWorkloads()` method (optional, for automatic workload detection)

```go
type ApplicationAdapter interface {
    Manifest() AdapterManifest
    Execute(ctx context.Context, task WorkloadTask) (any, error)
    DiscoverWorkloads(ctx context.Context) ([]WorkloadPlan, error) // Optional
}
```

### Workload Plan

```go
type WorkloadPlan struct {
    ApplicationID   string
    WorkloadType    string
    Tasks           []WorkloadTask
    InputAssets     []AssetRef
    OutputAssets    []AssetRef
    ResourceReqs    ResourceRequirements
    EstimatedCost   float64
    EstimatedSpeedup float64
}
```

## Desktop UI Integration

### Applications Page

The Applications page shows:

1. **Application List**: Filterable, sortable table of discovered applications
2. **Offloadability Badge**: Color-coded indicator (Ready/Potential/Not Supported)
3. **Detail View**: Expandable card showing:
   - Process list with CPU/memory per process
   - Adapter match details (name, version, trust, compatibility)
   - Workload assessment (confidence, speedup, resource estimates, constraints)
   - Recommended adapters with install/enable actions

### Adapter Management

From the Applications page, users can:
- View adapter details (version, capabilities, trust status)
- Enable/disable trusted adapters
- Request trust approval for untrusted adapters
- Configure adapter-specific settings

## Security Model

### Adapter Trust Levels

| Level | Description | Offloading Allowed |
|-------|-------------|-------------------|
| System | Built-in, neuron-maintained | Yes, automatic |
| Trusted | User/admin approved | Yes, automatic |
| Untrusted | Not yet approved | No, requires approval |

### Permission Enforcement

1. **Submission Time**: Validate adapter has required capabilities
2. **Execution Time**: Worker validates adapter permissions before task execution
3. **Audit Logging**: All offloading decisions logged with adapter ID, user, timestamp

## Implementation Status

### Completed (M16)
- [x] Process Discovery Engine
- [x] Application Classification Registry (80+ rules, 12 categories)
- [x] Application Registry (SQLite persistence)
- [x] Adapter Matcher (executable/name/category matching)
- [x] Workload Intelligence (5 offloadability levels, resource estimation, speedup calculation)
- [x] Application Discovery Service (unified orchestration)
- [x] Desktop Integration (Applications page, 7 Wails bindings)
- [x] mDNS Service Separation (MDNSDiscoveryService)

### Planned (M17+)
- [ ] WorkloadPlan generation from adapters
- [ ] Automatic workload detection via `DiscoverWorkloads()`
- [ ] Per-application resource profiling
- [ ] GPU vendor/capability detection
- [ ] User-configurable classification rules
- [ ] Adapter trust management UI
- [ ] Offloading execution engine

## API Reference

### Wails Bindings (Desktop)

```typescript
// Get all discovered applications with assessments
GetDiscoveredApplications(): Promise<DiscoveredApplication[]>

// Get detailed application info
GetApplicationDetail(exePath: string): Promise<ApplicationDetail>

// Get discovery service status
GetDiscoveryStatus(): Promise<DiscoveryStatus>

// Start/stop discovery service
StartDiscovery(): Promise<void>
StopDiscovery(): Promise<void>

// Get offloading recommendations
GetOffloadRecommendations(): Promise<OffloadRecommendation[]>
```

### Go API (Internal)

```go
// Create discovery service
svc, err := discovery.NewAppDiscoveryService(config, coord, registry, procManager)

// Start/stop
svc.Start(ctx)
svc.Stop()

// Get applications
apps := svc.GetApplicationsWithAssessments()

// Get detail
detail := svc.GetApplicationDetail(exePath)

// Get status
status := svc.GetStatus()

// Get workload intelligence
wi := svc.GetWorkloadIntelligence()
assessments := wi.GetOffloadRecommendations(ctx)
ready := wi.GetReadyToOffload(ctx)
potential := wi.GetPotentialOffload(ctx)
```

## Configuration

```go
type DiscoveryConfig struct {
    RefreshInterval:     30 * time.Second,
    EnabledCategories:   []ApplicationCategory{}, // Empty = all
    MinCPUPercent:       0.1,
    MinMemoryPercent:    0.1,
    IncludeSystemProcs:  false,
    EnableAdapterMatch:  true,
}
```

## Troubleshooting

### No Applications Discovered

1. Check if discovery service is running: `GetDiscoveryStatus().started`
2. Verify process permissions (run as admin for system processes)
3. Check `IncludeSystemProcs` setting
4. Verify `MinCPUPercent`/`MinMemoryPercent` thresholds

### Adapter Not Matching

1. Verify adapter manifest declares `supported_applications`
2. Check executable name/path matches exactly
3. Verify adapter is enabled and trusted
4. Check category mapping matches workload type

### High Resource Usage

1. Increase `RefreshInterval` (default 30s)
2. Raise `MinCPUPercent`/`MinMemoryPercent` thresholds
3. Enable `IncludeSystemProcs: false` (default)

## Future Extensions

1. **ML-Based Classification**: Train classifier on process features
2. **Behavioral Analysis**: Monitor process behavior patterns (I/O, network, GPU)
3. **Cross-Platform**: Linux/macOS process discovery parity
4. **Container Support**: Discover applications in Docker/Podman containers
5. **Remote Discovery**: Discover applications on worker machines
