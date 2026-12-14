package discovery

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/nexus/internal/coordinator"
	"github.com/nexus/pkg/adapter"
)

// EstimateSource represents the provenance of an estimate
type EstimateSource string

const (
	SourceMeasured       EstimateSource = "measured"
	SourceHistorical     EstimateSource = "historical"
	SourceAdapterProvided EstimateSource = "adapter_provided"
	SourceHeuristic      EstimateSource = "heuristic"
	SourceUnknown        EstimateSource = "unknown"
)

// Uncertainty represents the uncertainty bounds of an estimate
type Uncertainty struct {
	LowerBound    float64
	UpperBound    float64
	Confidence    float64 // 0.0 to 1.0
	Distribution  string  // "normal", "lognormal", "uniform", "unknown"
	Factors       []UncertaintyFactor
}

// UncertaintyFactor represents a source of uncertainty
type UncertaintyFactor struct {
	Name        string
	Impact      float64 // 0.0 to 1.0
	Description string
}

// OffloadBenefitEstimate represents a comprehensive offloading benefit estimate
type OffloadBenefitEstimate struct {
	ApplicationID           string
	ApplicationName         string
	WorkloadType            string

	// Local execution estimates
	LocalExecutionTimeSec   float64
	LocalExecutionUncertainty Uncertainty
	LocalExecutionSource    EstimateSource

	// Distributed execution estimates
	DistributedExecutionTimeSec float64
	DistributedUncertainty      Uncertainty
	DistributedSource           EstimateSource

	// Derived metrics
	EstimatedSpeedup          float64
	SpeedupUncertainty        Uncertainty
	EstimatedTimeSavedSec     float64
	TimeSavedUncertainty      Uncertainty

	// Overhead breakdown
	CommunicationOverheadSec  float64
	SchedulingOverheadSec     float64
	SerializationOverheadSec  float64
	TotalOverheadSec          float64
	OverheadUncertainty       Uncertainty

	// Break-even analysis
	BreakEvenTaskCount        int
	BreakEvenDataSizeMB       float64
	BreakEvenConfidence       float64

	// Resource impact
	LocalCPUFreedPercent      float64
	LocalMemoryFreedPercent   float64
	LocalGPUFreedPercent      float64

	// Cost estimation
	EstimatedCostUSD          float64
	CostUncertainty           Uncertainty

	// Confidence and metadata
	OverallConfidence         float64
	ConfidenceFactors         []ConfidenceFactor
	GeneratedAt               time.Time
	ValidUntil                time.Time
	EstimatorVersion          string
}

// ConfidenceFactor represents a factor contributing to overall confidence
type ConfidenceFactor struct {
	Name        string
	Value       float64 // 0.0 to 1.0
	Weight      float64
	Description string
}

// EstimatorConfig holds configuration for the estimator
type EstimatorConfig struct {
	DefaultNetworkLatencyMs      float64
	DefaultNetworkBandwidthMBps  float64
	DefaultSerializationMBps     float64
	SchedulingOverheadBaseMs     float64
	SchedulingOverheadPerTaskMs  float64
	MinBenefitThreshold          float64 // Minimum speedup to consider beneficial
	UncertaintyDefaultConfidence float64
	CacheTTL                     time.Duration
}

// DefaultEstimatorConfig returns default estimator configuration
func DefaultEstimatorConfig() *EstimatorConfig {
	return &EstimatorConfig{
		DefaultNetworkLatencyMs:      2.0,
		DefaultNetworkBandwidthMBps:  1000.0, // 1 GB/s
		DefaultSerializationMBps:     500.0,
		SchedulingOverheadBaseMs:     10.0,
		SchedulingOverheadPerTaskMs:  2.0,
		MinBenefitThreshold:          1.15, // 15% speedup minimum
		UncertaintyDefaultConfidence: 0.5,
		CacheTTL:                     2 * time.Minute,
	}
}

// BenefitEstimator provides enhanced offloading benefit estimation
type BenefitEstimator struct {
	mu       sync.RWMutex
	config   *EstimatorConfig
	cache    map[string]*OffloadBenefitEstimate
	coord    *coordinator.Server
	registry *adapter.AdapterRegistry
}

// NewBenefitEstimator creates a new benefit estimator
func NewBenefitEstimator(coord *coordinator.Server, registry *adapter.AdapterRegistry, config *EstimatorConfig) *BenefitEstimator {
	if config == nil {
		config = DefaultEstimatorConfig()
	}
	return &BenefitEstimator{
		config:   config,
		cache:    make(map[string]*OffloadBenefitEstimate),
		coord:    coord,
		registry: registry,
	}
}

// EstimateOffloadBenefits estimates the benefits of offloading a workload
func (be *BenefitEstimator) EstimateOffloadBenefits(
	ctx context.Context,
	app *DiscoveredApplication,
	compat *WorkloadCompatibility,
) *OffloadBenefitEstimate {
	cacheKey := app.ExecutablePath + ":" + compat.AdapterID

	be.mu.RLock()
	if cached, ok := be.cache[cacheKey]; ok && time.Since(cached.GeneratedAt) < be.config.CacheTTL {
		be.mu.RUnlock()
		return cached
	}
	be.mu.RUnlock()

	estimate := be.computeEstimate(ctx, app, compat)

	be.mu.Lock()
	be.cache[cacheKey] = estimate
	be.mu.Unlock()

	return estimate
}

// computeEstimate performs the actual benefit computation
func (be *BenefitEstimator) computeEstimate(
	ctx context.Context,
	app *DiscoveredApplication,
	compat *WorkloadCompatibility,
) *OffloadBenefitEstimate {
	now := time.Now()

	// Get resource estimates
	resourceEst := be.getResourceEstimate(app, compat)

	// Get worker information
	workers := be.coord.GetWorkers()
	compatibleWorkers := be.filterCompatibleWorkers(workers, compat.ResourceCompatibility.Required)

	// Calculate local execution time
	localTime, localUncertainty, localSource := be.estimateLocalExecution(app, resourceEst)

	// Calculate distributed execution time
	distTime, distUncertainty, distSource := be.estimateDistributedExecution(
		app, resourceEst, compat, compatibleWorkers)

	// Calculate overheads
	commOverhead, schedOverhead, serialOverhead, totalOverhead, overheadUncertainty := be.calculateOverheads(
		resourceEst, compat, compatibleWorkers)

	// Amdahl's law with overhead
	speedup, speedupUncertainty := be.calculateSpeedup(
		resourceEst.Parallelizability,
		len(compatibleWorkers),
		totalOverhead,
		localTime,
		distTime)

	timeSaved := localTime - distTime
	timeSavedUncertainty := be.propagateUncertainty(localUncertainty, distUncertainty)

	// Break-even analysis
	breakEvenTasks, breakEvenData, breakEvenConf := be.calculateBreakEven(
		resourceEst, totalOverhead, speedup)

	// Resource freed
	cpuFreed, memFreed, gpuFreed := be.estimateResourceFreed(app)

	// Cost estimation
	cost, costUncertainty := be.estimateCost(compatibleWorkers, distTime, resourceEst)

	// Confidence factors
	confidenceFactors := be.calculateConfidenceFactors(app, compat, compatibleWorkers, resourceEst)
	overallConfidence := be.computeOverallConfidence(confidenceFactors)

	estimate := &OffloadBenefitEstimate{
		ApplicationID:              app.ID,
		ApplicationName:            app.Name,
		WorkloadType:               compat.WorkloadType,

		LocalExecutionTimeSec:     localTime,
		LocalExecutionUncertainty: localUncertainty,
		LocalExecutionSource:      localSource,

		DistributedExecutionTimeSec: distTime,
		DistributedUncertainty:      distUncertainty,
		DistributedSource:           distSource,

		EstimatedSpeedup:        speedup,
		SpeedupUncertainty:      speedupUncertainty,
		EstimatedTimeSavedSec:   timeSaved,
		TimeSavedUncertainty:    timeSavedUncertainty,

		CommunicationOverheadSec: commOverhead,
		SchedulingOverheadSec:    schedOverhead,
		SerializationOverheadSec: serialOverhead,
		TotalOverheadSec:         totalOverhead,
		OverheadUncertainty:      overheadUncertainty,

		BreakEvenTaskCount:    breakEvenTasks,
		BreakEvenDataSizeMB:   breakEvenData,
		BreakEvenConfidence:   breakEvenConf,

		LocalCPUFreedPercent:  cpuFreed,
		LocalMemoryFreedPercent: memFreed,
		LocalGPUFreedPercent:  gpuFreed,

		EstimatedCostUSD:     cost,
		CostUncertainty:      costUncertainty,

		OverallConfidence:    overallConfidence,
		ConfidenceFactors:    confidenceFactors,
		GeneratedAt:          now,
		ValidUntil:           now.Add(be.config.CacheTTL),
		EstimatorVersion:     "1.0",
	}

	return estimate
}

func (be *BenefitEstimator) getResourceEstimate(app *DiscoveredApplication, compat *WorkloadCompatibility) *ResourceEstimate {
	// Use existing workload intelligence if available
	// For now, create estimate from compatibility data
	parallelizability := 0.5
	if compat.Decomposition != nil {
		parallelizability = compat.Decomposition.IndependenceLevel
	}

	estimate := &ResourceEstimate{
		EstimatedCPUPercent:    50,
		EstimatedMemoryMB:      4096,
		EstimatedGPUMemoryMB:   0,
		EstimatedDiskMB:        1024,
		EstimatedNetworkMBps:   10,
		EstimatedDurationSec:   3600,
		Parallelizability:      parallelizability,
		Checkpointable:         compat.Decomposition != nil && compat.Decomposition.Checkpointable,
		PreferredWorkerCount:   compat.Decomposition.EstimatedTaskCount,
	}

	// Adjust based on category
	switch app.Category {
	case CategoryVideo, Category3D:
		estimate.EstimatedGPUMemoryMB = 4096
		estimate.Parallelizability = 0.9
	case CategoryAI:
		estimate.EstimatedGPUMemoryMB = 8192
		estimate.Parallelizability = 0.8
	case CategoryDataProcessing:
		estimate.Parallelizability = 0.8
	case CategoryOffice, CategoryCommunication:
		estimate.Parallelizability = 0.1
	case CategorySystem:
		estimate.Parallelizability = 0.0
	}

	if app.AdapterMatch != nil && app.AdapterMatch.Compatible {
		estimate.PreferredWorkerCount = max(estimate.PreferredWorkerCount, 2)
	}

	return estimate
}

func (be *BenefitEstimator) filterCompatibleWorkers(workers []map[string]any, required ResourceRequirements) []map[string]any {
	var compatible []map[string]any
	for _, w := range workers {
		if w["status"] != "ONLINE" {
			continue
		}

		availableSlots := getInt(w, "available_slots")
		if availableSlots <= 0 {
			continue
		}

		cpuCores := getFloat64(w, "cpu_cores")
		memoryBytes := int64(getFloat64(w, "memory_bytes"))

		if cpuCores >= required.CPUCores && memoryBytes >= required.MemoryBytes {
			compatible = append(compatible, w)
		}
	}
	return compatible
}

func (be *BenefitEstimator) estimateLocalExecution(app *DiscoveredApplication, resourceEst *ResourceEstimate) (float64, Uncertainty, EstimateSource) {
	// Base estimate from resource estimate
	baseTime := float64(resourceEst.EstimatedDurationSec)

	// Adjust based on observed process metrics
	observedTime := 0.0
	hasObserved := false
	if len(app.Processes) > 0 {
		// If we have running processes, we can estimate based on current CPU usage
		totalCPU := 0.0
		for range app.Processes {
			// Would need process discovery to get actual CPU
			totalCPU += 10.0 // placeholder
		}
		if totalCPU > 0 {
			observedTime = baseTime * (totalCPU / 100.0)
			hasObserved = true
		}
	}

	if hasObserved {
		return observedTime, Uncertainty{
			LowerBound:   observedTime * 0.8,
			UpperBound:   observedTime * 1.3,
			Confidence:   0.7,
			Distribution: "lognormal",
			Factors: []UncertaintyFactor{
				{Name: "process_variability", Impact: 0.2, Description: "CPU usage varies over time"},
				{Name: "thermal_throttling", Impact: 0.1, Description: "Sustained load may throttle"},
			},
		}, SourceMeasured
	}

	// Heuristic estimate
	return baseTime, Uncertainty{
		LowerBound:   baseTime * 0.5,
		UpperBound:   baseTime * 2.0,
		Confidence:   0.4,
		Distribution: "lognormal",
		Factors: []UncertaintyFactor{
			{Name: "category_based", Impact: 0.3, Description: "Based on application category averages"},
			{Name: "no_measurement", Impact: 0.4, Description: "No actual measurements available"},
		},
	}, SourceHeuristic
}

func (be *BenefitEstimator) estimateDistributedExecution(
	app *DiscoveredApplication,
	resourceEst *ResourceEstimate,
	compat *WorkloadCompatibility,
	workers []map[string]any,
) (float64, Uncertainty, EstimateSource) {
	if len(workers) == 0 {
		return float64(resourceEst.EstimatedDurationSec), Uncertainty{
			LowerBound:   float64(resourceEst.EstimatedDurationSec),
			UpperBound:   float64(resourceEst.EstimatedDurationSec) * 2,
			Confidence:   0.1,
			Distribution: "unknown",
		}, SourceUnknown
	}

	// Calculate effective parallel workers
	effectiveWorkers := float64(len(workers))
	if resourceEst.PreferredWorkerCount > 0 {
		effectiveWorkers = math.Min(effectiveWorkers, float64(resourceEst.PreferredWorkerCount))
	}

	// Amdahl's law
	serialFraction := 1.0 - resourceEst.Parallelizability
	idealSpeedup := 1.0 / (serialFraction + (1.0-serialFraction)/effectiveWorkers)

	// Account for overhead
	overheadFactor := 1.0 + be.estimateOverheadFraction(resourceEst, compat, workers)
	distTime := float64(resourceEst.EstimatedDurationSec) / idealSpeedup * overheadFactor

	return distTime, Uncertainty{
		LowerBound:   distTime * 0.7,
		UpperBound:   distTime * 1.5,
		Confidence:   0.5,
		Distribution: "lognormal",
		Factors: []UncertaintyFactor{
			{Name: "worker_heterogeneity", Impact: 0.2, Description: "Workers have different performance"},
			{Name: "network_variability", Impact: 0.2, Description: "Network conditions affect transfer times"},
			{Name: "scheduler_overhead", Impact: 0.1, Description: "Task scheduling adds latency"},
		},
	}, SourceHeuristic
}

func (be *BenefitEstimator) calculateOverheads(
	resourceEst *ResourceEstimate,
	compat *WorkloadCompatibility,
	workers []map[string]any,
) (comm, sched, serial, total float64, uncertainty Uncertainty) {
	workerCount := float64(len(workers))
	if workerCount == 0 {
		workerCount = 1
	}

	// Communication overhead: data transfer time
	dataSizeMB := float64(resourceEst.EstimatedMemoryMB) * 0.1 // Assume 10% of memory as input
	bandwidth := be.config.DefaultNetworkBandwidthMBps
	commOverhead := (dataSizeMB / bandwidth) * workerCount * 2 // Send + receive

	// Scheduling overhead
	schedOverhead := be.config.SchedulingOverheadBaseMs/1000.0 +
		be.config.SchedulingOverheadPerTaskMs/1000.0*float64(resourceEst.PreferredWorkerCount)

	// Serialization overhead
	serialOverhead := dataSizeMB / be.config.DefaultSerializationMBps

	total = commOverhead + schedOverhead + serialOverhead

	uncertainty = Uncertainty{
		LowerBound:   total * 0.5,
		UpperBound:   total * 3.0,
		Confidence:   0.4,
		Distribution: "lognormal",
		Factors: []UncertaintyFactor{
			{Name: "network_conditions", Impact: 0.3, Description: "Variable network bandwidth and latency"},
			{Name: "serialization_format", Impact: 0.2, Description: "Depends on data format and compression"},
			{Name: "scheduler_load", Impact: 0.1, Description: "Coordinator load affects scheduling latency"},
		},
	}

	return commOverhead, schedOverhead, serialOverhead, total, uncertainty
}

func (be *BenefitEstimator) estimateOverheadFraction(
	resourceEst *ResourceEstimate,
	compat *WorkloadCompatibility,
	workers []map[string]any,
) float64 {
	// Decomposition overhead
	decompOverhead := 0.1
	if compat.Decomposition != nil {
		decompOverhead = compat.Decomposition.EstimatedOverhead
	}

	// Communication overhead fraction
	_, _, _, totalOverhead, _ := be.calculateOverheads(resourceEst, compat, workers)
	commFraction := totalOverhead / float64(resourceEst.EstimatedDurationSec)

	return decompOverhead + commFraction
}

func (be *BenefitEstimator) calculateSpeedup(
	parallelizability float64,
	workerCount int,
	overhead float64,
	localTime, distTime float64,
) (float64, Uncertainty) {
	if workerCount <= 1 || parallelizability <= 0 {
		return 1.0, Uncertainty{LowerBound: 1.0, UpperBound: 1.0, Confidence: 1.0}
	}

	effectiveWorkers := float64(workerCount)
	serialFraction := 1.0 - parallelizability
	idealSpeedup := 1.0 / (serialFraction + (1.0-serialFraction)/effectiveWorkers)

	// Apply overhead
	actualSpeedup := idealSpeedup / (1.0 + overhead/math.Max(localTime, 1.0))

	// Ensure minimum
	if actualSpeedup < 1.0 {
		actualSpeedup = 1.0
	}

	return actualSpeedup, Uncertainty{
		LowerBound:   actualSpeedup * 0.7,
		UpperBound:   math.Min(actualSpeedup*1.3, effectiveWorkers),
		Confidence:   0.5,
		Distribution: "lognormal",
	}
}

func (be *BenefitEstimator) propagateUncertainty(u1, u2 Uncertainty) Uncertainty {
	// Simple uncertainty propagation for difference
	return Uncertainty{
		LowerBound:   u1.LowerBound - u2.UpperBound,
		UpperBound:   u1.UpperBound - u2.LowerBound,
		Confidence:   math.Min(u1.Confidence, u2.Confidence) * 0.8,
		Distribution: "unknown",
	}
}

func (be *BenefitEstimator) calculateBreakEven(
	resourceEst *ResourceEstimate,
	overhead float64,
	speedup float64,
) (int, float64, float64) {
	// Break-even task count: when parallel benefit exceeds overhead
	if speedup <= 1.0 {
		return -1, -1, 0.1
	}

	// Minimum tasks to overcome scheduling overhead
	minTasks := int(math.Ceil(be.config.SchedulingOverheadBaseMs / 1000.0 / float64(resourceEst.EstimatedDurationSec) * speedup))
	minTasks = max(minTasks, 2)

	// Data size break-even
	dataSizeMB := float64(resourceEst.EstimatedMemoryMB) * 0.1
	breakEvenData := dataSizeMB * overhead / (speedup - 1.0)

	confidence := 0.5
	if speedup > 2.0 {
		confidence = 0.7
	}

	return minTasks, breakEvenData, confidence
}

func (be *BenefitEstimator) estimateResourceFreed(app *DiscoveredApplication) (cpu, mem, gpu float64) {
	totalCPU := 0.0
	totalMem := 0.0
	for range app.Processes {
		// Would need process discovery for actual values
		totalCPU += 10.0
		totalMem += 5.0
	}
	return totalCPU, totalMem, 0.0
}

func (be *BenefitEstimator) estimateCost(workers []map[string]any, distTime float64, resourceEst *ResourceEstimate) (float64, Uncertainty) {
	// Simple cost model: $0.01 per worker-hour
	workerHours := float64(len(workers)) * distTime / 3600.0
	cost := workerHours * 0.01

	return cost, Uncertainty{
		LowerBound:   cost * 0.5,
		UpperBound:   cost * 2.0,
		Confidence:   0.3,
		Distribution: "lognormal",
		Factors: []UncertaintyFactor{
			{Name: "pricing_model", Impact: 0.4, Description: "Simplified cost model"},
			{Name: "actual_duration", Impact: 0.3, Description: "Duration may vary"},
		},
	}
}

func (be *BenefitEstimator) calculateConfidenceFactors(
	app *DiscoveredApplication,
	compat *WorkloadCompatibility,
	workers []map[string]any,
	resourceEst *ResourceEstimate,
) []ConfidenceFactor {
	factors := []ConfidenceFactor{}

	// Adapter match confidence
	if compat.AdapterID != "" {
		factors = append(factors, ConfidenceFactor{
			Name:        "adapter_match",
			Value:       compat.OverallConfidence,
			Weight:      0.3,
			Description: "Adapter compatibility and trust",
		})
	}

	// Worker availability
	workerFactor := 0.5
	if len(workers) >= resourceEst.PreferredWorkerCount {
		workerFactor = 0.9
	} else if len(workers) > 0 {
		workerFactor = 0.7
	}
	factors = append(factors, ConfidenceFactor{
		Name:        "worker_availability",
		Value:       workerFactor,
		Weight:      0.25,
		Description: "Sufficient compatible workers available",
	})

	// Resource estimate quality
	resourceFactor := 0.4
	if app.AdapterMatch != nil && app.AdapterMatch.Compatible {
		resourceFactor = 0.7
	}
	factors = append(factors, ConfidenceFactor{
		Name:        "resource_estimation",
		Value:       resourceFactor,
		Weight:      0.2,
		Description: "Quality of resource requirement estimates",
	})

	// Parallelizability confidence
	parallelFactor := resourceEst.Parallelizability
	factors = append(factors, ConfidenceFactor{
		Name:        "parallelizability",
		Value:       parallelFactor,
		Weight:      0.15,
		Description: "Workload parallelizability estimate",
	})

	// Decomposition support
	decompFactor := 0.3
	if compat.Decomposition != nil && compat.Decomposition.Supported {
		decompFactor = 0.8
	}
	factors = append(factors, ConfidenceFactor{
		Name:        "decomposition_support",
		Value:       decompFactor,
		Weight:      0.1,
		Description: "Workload decomposition capability",
	})

	return factors
}

func (be *BenefitEstimator) computeOverallConfidence(factors []ConfidenceFactor) float64 {
	totalWeight := 0.0
	weightedSum := 0.0
	for _, f := range factors {
		weightedSum += f.Value * f.Weight
		totalWeight += f.Weight
	}
	if totalWeight == 0 {
		return 0.5
	}
	confidence := weightedSum / totalWeight
	return math.Max(0.0, math.Min(1.0, confidence))
}

// IsBeneficial determines if offloading is beneficial based on the estimate
func (be *BenefitEstimator) IsBeneficial(estimate *OffloadBenefitEstimate) bool {
	return estimate.EstimatedSpeedup >= be.config.MinBenefitThreshold &&
		estimate.OverallConfidence >= 0.4 &&
		estimate.EstimatedTimeSavedSec > 0
}

// GetBenefitClassification returns a human-readable classification
func (be *BenefitEstimator) GetBenefitClassification(estimate *OffloadBenefitEstimate) string {
	if !be.IsBeneficial(estimate) {
		if estimate.EstimatedSpeedup < be.config.MinBenefitThreshold {
			return "not_beneficial"
		}
		return "uncertain"
	}

	if estimate.EstimatedSpeedup >= 5.0 && estimate.OverallConfidence >= 0.7 {
		return "highly_beneficial"
	}
	if estimate.EstimatedSpeedup >= 2.0 && estimate.OverallConfidence >= 0.6 {
		return "beneficial"
	}
	return "marginally_beneficial"
}