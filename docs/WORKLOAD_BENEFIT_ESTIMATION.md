# Workload Benefit Estimation

## Overview

The NEURON platform includes a comprehensive benefit estimation system that predicts the performance, resource, and cost implications of offloading workloads to the distributed cluster. This document describes the estimation methodology, formulas, and configuration.

## Estimation Methodology

### Core Formula

The estimated speedup for offloading a workload is calculated as:

```
Speedup = LocalExecutionTime / (DistributedExecutionTime + TotalOverhead)
```

Where:
- **LocalExecutionTime** - Time to execute the workload locally
- **DistributedExecutionTime** - Time to execute on the cluster (parallelized)
- **TotalOverhead** = CommunicationOverhead + SchedulingOverhead + SerializationOverhead

### Time Estimations

#### Local Execution Time

```
LocalExecutionTime = BaseComputeTime Ã— ComplexityFactor Ã— DataSizeFactor
```

- **BaseComputeTime** - Adapter-provided or historical baseline
- **ComplexityFactor** - Workload-specific complexity multiplier
- **DataSizeFactor** - Scaling factor based on input data size

#### Distributed Execution Time

```
DistributedExecutionTime = (BaseComputeTime / EffectiveParallelism) Ã— LoadBalanceFactor
```

- **EffectiveParallelism** = min(TaskCount, AvailableWorkers) Ã— IndependenceLevel
- **LoadBalanceFactor** - Accounts for stragglers (typically 1.1-1.3)

### Overhead Components

#### Communication Overhead

```
CommunicationOverhead = DataTransferSize / EffectiveBandwidth + Latency Ã— RoundTrips
```

- **DataTransferSize** - Input + output data size
- **EffectiveBandwidth** - Network bandwidth adjusted for protocol overhead
- **Latency** - Round-trip time to workers
- **RoundTrips** - Number of communication rounds (depends on decomposition strategy)

#### Scheduling Overhead

```
SchedulingOverhead = QueueWaitTime + DispatchTime Ã— TaskCount + AggregationTime
```

- **QueueWaitTime** - Time waiting for available slots
- **DispatchTime** - Per-task dispatch latency (~10-50ms)
- **AggregationTime** - Time to collect and merge results

#### Serialization Overhead

```
SerializationOverhead = (InputSize + OutputSize) / SerializationThroughput
```

- **SerializationThroughput** - Adapter-specific (JSON: ~50MB/s, Protobuf: ~200MB/s, Custom: varies)

## Uncertainty Modeling

Each estimate includes uncertainty bounds:

```go
type Uncertainty struct {
    LowerBound    float64  // P10 estimate
    UpperBound    float64  // P90 estimate
    Confidence    float64  // 0.0 to 1.0
    Distribution  string   // "normal", "lognormal", "uniform", "unknown"
    Factors       []UncertaintyFactor
}
```

### Uncertainty Factors

| Factor | Impact | Description |
|--------|--------|-------------|
| `data_size_variance` | 0.1-0.3 | Input data size variability |
| `worker_heterogeneity` | 0.05-0.2 | Worker performance differences |
| `network_jitter` | 0.05-0.15 | Network latency/bandwidth variance |
| `scheduler_contention` | 0.1-0.25 | Queue wait time variability |
| `serialization_format` | 0.05-0.1 | Format efficiency variance |
| `adapter_estimation` | 0.1-0.3 | Adapter-provided estimate accuracy |

### Confidence Calculation

```
OverallConfidence = BaseConfidence Ã— âˆ(1 - FactorImpact)
```

Where BaseConfidence depends on estimate source:
- **Measured**: 0.95 (actual historical runs)
- **Historical**: 0.85 (similar workloads)
- **AdapterProvided**: 0.75 (adapter hints)
- **Heuristic**: 0.50 (algorithmic estimation)
- **Unknown**: 0.30 (fallback)

## Estimate Sources

### SourceMeasured (Highest Confidence)
- Actual execution time measurements from previous runs
- Stored per workload type, data size, and cluster configuration
- Automatically updated after each successful offload

### SourceHistorical
- Aggregated statistics from similar workloads
- Grouped by workload type, adapter, and data size range
- Requires minimum sample count (default: 5 runs)

### SourceAdapterProvided
- Adapter declares expected performance characteristics
- Includes base compute time, parallelism limits, overhead estimates
- Adapter must implement `GetResourceRequirements` and `GetPerformanceHints`

### SourceHeuristic (Default)
- Algorithmic estimation based on:
  - Workload category (video, AI, data processing, etc.)
  - Decomposition strategy characteristics
  - Cluster resource availability
  - Network topology (if known)

### SourceUnknown
- Fallback when no other source available
- Uses conservative defaults with high uncertainty

## Break-Even Analysis

The system calculates break-even points to determine when offloading becomes beneficial:

### Break-Even Task Count

```
BreakEvenTaskCount = TotalOverhead / (LocalTimePerTask - DistributedTimePerTask)
```

If actual task count < break-even, local execution is faster.

### Break-Even Data Size

```
BreakEvenDataSize = (OverheadPerByte Ã— TaskCount) / (LocalTimePerByte - DistributedTimePerByte)
```

If actual data size < break-even, local execution is faster.

### Break-Even Confidence

Confidence in break-even calculation based on uncertainty of overhead and time estimates.

## Resource Savings Estimation

### Local CPU Freed

```
LocalCPUFreedPercent = (LocalExecutionTime - LocalOverheadTime) / LocalExecutionTime Ã— 100
```

Where LocalOverheadTime is the time spent on local coordination (typically 1-5%).

### Local Memory Freed

```
LocalMemoryFreedPercent = (PeakLocalMemory - ResidentMemory) / PeakLocalMemory Ã— 100
```

- **PeakLocalMemory** - Memory needed for full local execution
- **ResidentMemory** - Memory kept for coordination/checkpointing

### Local GPU Freed

```
LocalGPUFreedPercent = 100% (if GPU workload offloaded)
```

Assumes full GPU offload; partial offload calculated proportionally.

## Cost Estimation

### Cloud/Cluster Cost Model

```
EstimatedCostUSD = Î£(WorkerHourCost Ã— WorkerHours) + DataTransferCost + StorageCost
```

- **WorkerHourCost** - Per-worker hourly rate (configurable)
- **WorkerHours** = (DistributedTime + Overhead) Ã— WorkerCount / 3600
- **DataTransferCost** - Egress/ingress costs (if applicable)
- **StorageCost** - Temporary storage for intermediate results

### Cost Uncertainty

Propagated from time and resource estimate uncertainties.

## Benefit Classification

The system classifies offloading benefit:

| Classification | Speedup Range | Criteria |
|----------------|---------------|----------|
| `highly_beneficial` | > 5x | High parallelizability, low overhead |
| `beneficial` | 2x - 5x | Good parallelizability, moderate overhead |
| `marginally_beneficial` | 1.2x - 2x | Limited parallelizability or high overhead |
| `not_beneficial` | < 1.2x | Low parallelizability or overhead exceeds gains |
| `not_recommended` | < 1.0x | Local execution faster |

## Configuration

### EstimatorConfig

```go
type EstimatorConfig struct {
    // Network assumptions
    DefaultBandwidthMBps    float64  // Default: 1000 (1 Gbps)
    DefaultLatencyMs        int      // Default: 1
    SerializationThroughputMBps float64 // Default: 100
    
    // Scheduling assumptions
    DefaultQueueWaitSec     float64  // Default: 5
    DispatchOverheadMs      float64  // Default: 20
    AggregationOverheadMs   float64  // Default: 100
    
    // Confidence thresholds
    MinConfidenceForBeneficial float64 // Default: 0.6
    MinSpeedupForBeneficial    float64 // Default: 1.5
    
    // Break-even defaults
    DefaultTaskCount        int      // Default: 4
    DefaultDataSizeMB       float64  // Default: 100
}
```

### Per-Adapter Overrides

Adapters can provide custom estimation hints:

```go
type PerformanceHints struct {
    BaseComputeTimeSec      float64
    ComplexityFactor        float64
    Parallelizability       float64  // 0.0 to 1.0
    PreferredTaskCount      int
    SerializationFormat     string   // "json", "protobuf", "custom"
    SerializationThroughputMBps float64
    EstimatedOverheadPercent float64  // 0.0 to 1.0
    SupportsStreaming       bool
    SupportsCheckpointing   bool
}
```

## API Usage

### Getting Benefit Estimates

```go
// Via CompatibilityEngine (includes benefit estimation)
compat, err := engine.EvaluateCompatibility(ctx, app)
if err != nil {
    return err
}
estimate := compat.OffloadBenefits

// Direct estimator access
estimator := discovery.NewBenefitEstimator(coordinator, registry)
estimate, err := estimator.EstimateOffloadBenefit(ctx, workloadMeta, workerCaps)
```

### Frontend (TypeScript)

```typescript
const estimate = await GetOffloadBenefitEstimate(appId);
// estimate contains:
// - estimatedSpeedup: number
// - estimatedTimeSavedSec: number
// - communicationOverheadSec: number
// - schedulingOverheadSec: number
// - serializationOverheadSec: number
// - breakEvenTaskCount: number
// - breakEvenDataSizeMB: number
// - overallConfidence: number
// - benefitClassification: string
// - confidenceFactors: ConfidenceFactorDTO[]
```

## Validation & Testing

### Estimation Accuracy Metrics

Track prediction accuracy over time:

```go
type EstimationAccuracy struct {
    WorkloadType       string
    EstimatedSpeedup   float64
    ActualSpeedup      float64
    ErrorPercent       float64
    SampleCount        int
    LastUpdated        time.Time
}
```

Target: **MAPE (Mean Absolute Percentage Error) < 20%** for heuristic estimates, **< 10%** for measured/historical.

### Unit Tests

Key test cases:
1. **Zero overhead** - Pure compute workloads should approach ideal speedup
2. **High overhead** - Small data, many tasks should show overhead dominance
3. **Break-even** - Verify break-even calculations match manual computation
4. **Uncertainty bounds** - Verify actual results fall within P10-P90 range
5. **Source confidence** - Verify confidence matches estimate source

### Integration Tests

```bash
# Run estimation accuracy tests
go test ./tests/integration -run TestBenefitEstimation -v

# Compare estimates vs actual runs
go test ./tests/integration -run TestEstimationAccuracy -v
```

## Troubleshooting

### Common Issues

| Symptom | Likely Cause | Solution |
|---------|--------------|----------|
| Speedup always ~1.0 | Overhead overestimated | Check network/serialization assumptions |
| Speedup unrealistic (>100x) | Parallelizability overestimated | Verify task independence, reduce task count |
| Break-even never reached | Local time underestimated | Increase base compute time, check complexity factor |
| Confidence always low | No historical data | Run calibration workloads, enable adapter hints |

### Debugging Estimates

Enable debug logging:

```go
estimator := discovery.NewBenefitEstimator(coordinator, registry)
estimator.SetDebugMode(true)
// Logs detailed breakdown of each estimate component
```

### Calibration

Run calibration workloads to improve heuristic estimates:

```bash
# Run calibration suite
neuronctl calibration run --workload-types video,ai,data --iterations 10
```

This populates historical data for better future estimates.

## Future Enhancements

### M18+
- **ML-based estimation** - Train models on historical data
- **Dynamic network profiling** - Real-time bandwidth/latency measurement
- **Worker performance profiling** - Per-worker compute benchmarks
- **Adaptive confidence** - Adjust confidence based on prediction accuracy
- **Cost optimization** - Find optimal worker count for cost/speed tradeoff
- **Multi-cluster estimation** - Estimate across cluster boundaries
