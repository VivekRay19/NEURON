# M17: Workload Compatibility & Offloading Intelligence

## Overview

Milestone 17 introduces comprehensive workload compatibility analysis and offloading intelligence to the NEURON Distributed Computing Platform. This milestone enables the system to:

1. **Automatically discover applications** running on the host machine
2. **Match applications to compatible adapters** based on capabilities, versions, and trust
3. **Evaluate resource compatibility** against actual worker capabilities in the cluster
4. **Decompose workloads** into parallel tasks using appropriate strategies
5. **Estimate offloading benefits** including speedup, resource savings, and cost estimates
6. **Provide execution readiness assessment** for offloading decisions

## Architecture

### Core Components

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                    CompatibilityEngine                          â”‚
â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤
â”‚  â€¢ Adapter Registry Integration                                 â”‚
â”‚  â€¢ Worker Capability Matching                                   â”‚
â”‚  â€¢ Version Compatibility (SemVer)                               â”‚
â”‚  â€¢ Security & Trust Validation                                  â”‚
â”‚  â€¢ Runtime Compatibility (OS/Arch)                              â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
                              â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                  WorkloadIntelligence                           â”‚
â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤
â”‚  â€¢ Application Discovery                                        â”‚
â”‚  â€¢ Adapter Matching                                             â”‚
â”‚  â€¢ Workload Assessment Caching                                  â”‚
â”‚  â€¢ Offload Recommendations                                      â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
              â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
              â–¼               â–¼               â–¼
       â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
       â”‚Decompositionâ”‚ â”‚  Estimator  â”‚ â”‚  Matcher    â”‚
       â”‚  Engine     â”‚ â”‚             â”‚ â”‚             â”‚
       â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Data Flow

1. **Process Discovery** â†’ Discovers running applications via `ProcessDiscovery`
2. **Application Classification** â†’ Categorizes applications via `AppClassifier`
3. **Adapter Matching** â†’ Finds compatible adapters via `AdapterMatcher`
4. **Compatibility Evaluation** â†’ `CompatibilityEngine` evaluates:
   - Adapter capabilities & permissions
   - Version compatibility (SemVer)
   - Resource requirements vs worker capabilities
   - Security & trust levels
   - Runtime compatibility (OS/Arch/Container)
5. **Decomposition Analysis** â†’ `DecompositionEngine` determines:
   - Supported decomposition strategies
   - Task partitioning schemes
   - Output aggregation methods
   - Retry safety & checkpointing
6. **Benefit Estimation** â†’ `BenefitEstimator` calculates:
   - Local vs distributed execution time
   - Communication/scheduling/serialization overhead
   - Break-even analysis
   - Resource savings & cost estimates
7. **Worker Matching** â†’ `WorkerCapabilityMatcher` finds:
   - Compatible workers based on real capabilities
   - GPU availability & VRAM
   - Cluster capacity breakdown

## Key Types

### WorkloadCompatibility

The main result of compatibility evaluation:

```go
type WorkloadCompatibility struct {
    ApplicationID       string
    ApplicationName     string
    AdapterID           string
    AdapterName         string
    WorkloadType        string
    Outcome             CompatibilityOutcome
    RequirementChecks   []RequirementValidation
    Decomposition       *DecompositionPlan
    ResourceCompatibility ResourceCompatibility
    SecurityCompatibility SecurityCompatibility
    VersionCompatibility VersionCompatibility
    RuntimeCompatibility RuntimeCompatibility
    OverallConfidence   float64
    AssessedAt          time.Time
    Constraints         []string
    Recommendations     []string
}
```

### CompatibilityOutcome

Possible outcomes in priority order:

| Outcome | Description |
|---------|-------------|
| `application_not_recognized` | No matching application found |
| `adapter_unavailable` | No compatible adapter registered |
| `workload_unsupported` | Workload type not supported by any adapter |
| `version_incompatible` | Application/adapter version mismatch |
| `missing_capability` | Required capability not available |
| `resource_constrained` | Insufficient cluster resources |
| `security_restricted` | Trust/permission requirements not met |
| `not_partitionable` | Workload cannot be decomposed |
| `partitionable_not_retry_safe` | Decomposition not retry-safe |
| `compatible_not_beneficial` | Compatible but offloading not beneficial |
| `compatible_potentially_beneficial` | Compatible, may benefit from offloading |
| `compatible_and_beneficial` | Compatible and offloading recommended |
| `compatible_execution_ready` | Ready for immediate offloading |

### DecompositionPlan

Describes how a workload can be decomposed:

```go
type DecompositionPlan struct {
    Supported                bool
    Strategies               []DecompositionStrategy
    SelectedStrategy         DecompositionStrategy
    TaskCount                int
    IndependenceLevel        float64
    InputPartitioning        PartitioningScheme
    OutputAggregation        AggregationScheme
    RetrySafe                bool
    Checkpointable           bool
    DeterministicAggregation bool
    EstimatedOverhead        float64
    EstimatedTaskCount       int
    Tasks                    []DecompositionTask
    InputPartitioningDetails  PartitioningDetails
    OutputAggregationDetails AggregationDetails
    Constraints              []string
    Assumptions              []string
    GeneratedAt              time.Time
}
```

### Supported Decomposition Strategies

| Strategy | Description | Use Cases |
|----------|-------------|-----------|
| `batch_processing` | Sequential batch tasks | Code execution, document processing |
| `data_parallel` | Parallel data partitions | AI inference, data processing |
| `tile_based_rendering` | Image tiles | 3D rendering, video rendering |
| `frame_based_rendering` | Video frames | Video rendering |
| `chunk_based` | Data chunks | Large file processing |
| `monte_carlo` | Independent samples | Monte Carlo simulations |
| `map_reduce` | Map-reduce pattern | Distributed data processing |
| `pipeline` | Pipeline stages | Multi-stage processing |
| `model_parallel` | Model sharding | AI training |
| `pipeline_parallel` | Pipeline + model parallel | Large model training |

### OffloadBenefitEstimate

Comprehensive benefit estimation:

```go
type OffloadBenefitEstimate struct {
    ApplicationID           string
    ApplicationName         string
    WorkloadType            string
    LocalExecutionTimeSec   float64
    LocalExecutionUncertainty Uncertainty
    LocalExecutionSource    EstimateSource
    DistributedExecutionTimeSec float64
    DistributedUncertainty  Uncertainty
    DistributedSource       EstimateSource
    EstimatedSpeedup        float64
    SpeedupUncertainty      Uncertainty
    EstimatedTimeSavedSec   float64
    TimeSavedUncertainty    Uncertainty
    CommunicationOverheadSec float64
    SchedulingOverheadSec   float64
    SerializationOverheadSec float64
    TotalOverheadSec        float64
    OverheadUncertainty     Uncertainty
    BreakEvenTaskCount      int
    BreakEvenDataSizeMB     float64
    BreakEvenConfidence     float64
    LocalCPUFreedPercent    float64
    LocalMemoryFreedPercent float64
    LocalGPUFreedPercent    float64
    EstimatedCostUSD        float64
    CostUncertainty         Uncertainty
    OverallConfidence       float64
    ConfidenceFactors       []ConfidenceFactor
    GeneratedAt             time.Time
    ValidUntil              time.Time
    EstimatorVersion        string
    BenefitClassification   string
}
```

## Worker Capability Reporting

Workers now report their actual capabilities during registration and heartbeats:

### RegisterWorkerRequest (Extended)

```protobuf
message RegisterWorkerRequest {
    string worker_id = 1;
    string hostname = 2;
    int32 cpu_cores = 3;
    int32 max_concurrent_tasks = 4;
    string auth_token = 5;
    // System information
    int64 total_memory_bytes = 6;
    int64 total_disk_bytes = 7;
    string os = 8;
    string arch = 9;
    // GPU information
    repeated GPUInfo gpus = 10;
    // Supported workload types and adapters
    repeated string supported_workload_types = 11;
    repeated AdapterCapability adapter_capabilities = 12;
}
```

### HeartbeatRequest (Extended)

```protobuf
message HeartbeatRequest {
    string worker_id = 1;
    repeated string active_task_ids = 2;
    repeated string active_lease_ids = 3;
    int32 available_slots = 4;
    double cpu_utilization = 5;
    double memory_utilization = 6;
    int64 timestamp = 7;
    // Optional capability updates
    int64 available_memory_bytes = 8;
    int64 available_disk_bytes = 9;
    repeated GPUInfo gpus = 10;
    repeated AdapterCapability adapter_capabilities = 11;
}
```

### GPUInfo

```protobuf
message GPUInfo {
    int32 device_id = 1;
    string name = 2;
    int64 vram_bytes = 3;
    string compute_capability = 4;
    string driver_version = 5;
    string cuda_version = 6;
}
```

### AdapterCapability

```protobuf
message AdapterCapability {
    string adapter_id = 1;
    string adapter_name = 2;
    repeated string supported_workload_types = 3;
    bool enabled = 4;
    bool trusted = 5;
}
```

## Adapter SDK Compatibility

Adapters can now provide compatibility information:

### AdapterManifest Extensions

```go
type AdapterManifest struct {
    // ... existing fields ...
    MinAdapterVersion       string
    MaxAdapterVersion       string
    ResourceRequirements    *ResourceRequirements
    Trusted                 bool
    IsolationLevel          string
}
```

### WorkloadMetadata

Adapters receive detailed workload metadata for validation:

```go
type WorkloadMetadata struct {
    WorkloadID          string
    ApplicationID       string
    ApplicationName     string
    ApplicationVersion  string
    WorkloadType        string
    CPURequirements     ResourceRequirements
    MemoryRequirements  ResourceRequirements
    GPURequirements     GPURequirements
    NetworkRequirements NetworkRequirements
    DataTransferSize    int64
    EstimatedDuration   time.Duration
    Checkpointable      bool
    Retryable           bool
    Deterministic       bool
    RequiredPermissions []string
    IsolationLevel      IsolationLevel
    SupportedOS         []string
    RequiredArch        []string
}
```

## Frontend Integration

### WorkloadIntelligence Page

The desktop application includes a new **Workload Intelligence** page with four tabs:

1. **Compatibility** - Detailed compatibility analysis with requirement checks
2. **Decomposition** - Supported strategies, task breakdown, partitioning details
3. **Benefit Estimate** - Speedup projections, overhead breakdown, break-even analysis
4. **Execution Readiness** - Cluster capacity, compatible workers, deployment status

### API Bindings (Wails)

```typescript
// Get discovered applications
GetDiscoveredApplications(): Promise<DiscoveredApplicationDTO[]>

// Get compatibility analysis for an application
GetWorkloadCompatibility(appID: string): Promise<WorkloadCompatibilityDTO>

// Get decomposition plan
GetDecompositionPlan(appID: string): Promise<DecompositionPlanDTO>

// Get benefit estimate
GetOffloadBenefitEstimate(appID: string): Promise<OffloadBenefitEstimateDTO>

// Get cluster capacity
GetClusterCapacity(): Promise<ClusterCapacityDTO>

// Get compatible workers
GetCompatibleWorkers(appID: string): Promise<WorkerCapabilitiesDTO[]>
```

## Configuration

### CompatibilityEngineConfig

```go
type CompatibilityEngineConfig struct {
    StrictVersionChecking   bool  // Default: true
    AllowUntrustedAdapters  bool  // Default: false
    StrictResourceChecking  bool  // Default: true
    StrictSecurityChecking  bool  // Default: true
}
```

### WorkerCapabilityMatcher Cache

```go
type WorkerCapabilityMatcher struct {
    cacheTTL time.Duration  // Default: 30 seconds
}
```

## Migration Guide

### For Worker Developers

Update worker registration to include new capability fields:

```go
req := &v1.RegisterWorkerRequest{
    WorkerId:              workerID,
    Hostname:              hostname,
    CpuCores:              cpuCores,
    MaxConcurrentTasks:    maxTasks,
    AuthToken:             authToken,
    // New fields
    TotalMemoryBytes:      totalMem,
    TotalDiskBytes:        totalDisk,
    Os:                    runtime.GOOS,
    Arch:                  runtime.GOARCH,
    Gpus:                  gpuInfos,
    SupportedWorkloadTypes: workloadTypes,
    AdapterCapabilities:   adapterCaps,
}
```

### For Adapter Developers

1. Add version constraints to manifest:
```go
manifest := AdapterManifest{
    // ... existing fields ...
    MinAdapterVersion: "1.0.0",
    MaxAdapterVersion: "2.0.0",
    ResourceRequirements: &ResourceRequirements{
        CPUCores: 2.0,
        MemoryBytes: 4 * 1024 * 1024 * 1024,
    },
    Trusted: true,
    IsolationLevel: "process",
}
```

2. Implement optional validation interface:
```go
type WorkloadValidator interface {
    ValidateWorkloadCompatibility(ctx context.Context, metadata *WorkloadMetadata) *AdapterCompatibilityResult
    GetSupportedDecompositionStrategies() []DecompositionStrategy
    GetResourceRequirements(workloadType string) *ResourceRequirements
}
```

## Testing

Run the full test suite:

```bash
go test ./...
go vet ./...
cd desktop/frontend && npm run build
wails build -platform windows -clean
```

## Limitations & Future Work

### Current Limitations

1. **SemVer Comparison** - Basic version comparison; full SemVer support planned
2. **GPU Scheduling** - Basic VRAM checking; advanced GPU scheduling in M18
3. **Network Topology** - Bandwidth/latency not yet considered in placement
4. **Historical Estimation** - Currently uses heuristics; measured/historical data in M18
5. **Adapter Validation** - Optional interface not yet enforced

### M18 Plans

- Transparent task offloading execution
- Advanced GPU scheduling with MIG support
- Network-aware placement
- Measured/historical benefit estimation
- Adapter validation enforcement
- Checkpoint/restore for interrupted tasks

## API Reference

### CompatibilityEngine

```go
func NewCompatibilityEngine(
    registry *adapter.AdapterRegistry,
    coordinator *coordinator.Server,
    discovery *ProcessDiscovery,
    workloadIntel *WorkloadIntelligence,
    config *CompatibilityEngineConfig,
) *CompatibilityEngine

func (ce *CompatibilityEngine) EvaluateCompatibility(
    ctx context.Context, 
    app *DiscoveredApplication
) (*WorkloadCompatibility, error)
```

### WorkloadIntelligence

```go
func NewWorkloadIntelligence(
    coord *coordinator.Server,
    registry *adapter.AdapterRegistry,
    matcher *AdapterMatcher,
    discovery *ProcessDiscovery,
    classifier *AppClassifier,
) *WorkloadIntelligence

func (wi *WorkloadIntelligence) AssessWorkload(
    ctx context.Context, 
    app *DiscoveredApplication
) (*WorkloadAssessment, error)

func (wi *WorkloadIntelligence) GetOffloadRecommendations(
    ctx context.Context
) ([]*DiscoveredApplication, error)
```

### WorkerCapabilityMatcher

```go
func NewWorkerCapabilityMatcher(server *Server) *WorkerCapabilityMatcher

func (wcm *WorkerCapabilityMatcher) GetWorkerCapabilities(
    ctx context.Context, 
    workerID string
) (*WorkerCapabilities, bool)

func (wcm *WorkerCapabilityMatcher) FilterCompatibleWorkers(
    ctx context.Context,
    requirements adapter.ResourceRequirements,
) []string

func (wcm *WorkerCapabilityMatcher) GetClusterCapacity(
    ctx context.Context
) *ClusterCapacity

func (wcm *WorkerCapabilityMatcher) CanScheduleWorkload(
    ctx context.Context,
    workloadType string,
    requirements adapter.ResourceRequirements,
) (bool, []string)

func (wcm *WorkerCapabilityMatcher) GetCompatibleWorkers(
    ctx context.Context,
    workloadType string,
    requirements adapter.ResourceRequirements,
) []*WorkerCapabilities
```
