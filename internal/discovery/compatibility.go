package discovery

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// WorkloadMetadata describes a workload's identity and requirements
type WorkloadMetadata struct {
	WorkloadID          string
	ApplicationID       string
	ApplicationName     string
	ApplicationVersion  string
	AdapterID           string
	AdapterVersion      string
	WorkloadType        string
	InputSchema         map[string]string
	OutputSchema        map[string]string
	ExecutionModel      string
	DecompositionType   string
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

// ResourceRequirements describes resource needs
type ResourceRequirements struct {
	CPUCores             float64
	MemoryBytes          int64
	DiskBytes            int64
	GPUCount             int
	PreferredCPUCores    float64
	PreferredMemoryBytes int64
	PreferredDiskBytes   int64
	OS                   string
	Arch                 string
	Tags                 []string
}

// GPURequirements describes GPU requirements
type GPURequirements struct {
	Required          bool
	MinVRAMMB         int64
	PreferredVRAMMB   int64
	ComputeCapability string
	CUDAVersion       string
	Vendor            string
}

// NetworkRequirements describes network requirements
type NetworkRequirements struct {
	MinBandwidthMBps float64
	LatencyMs        int
	RequiredPorts    []int
	AllowedProtocols []string
}

// IsolationLevel represents the isolation requirement
type IsolationLevel string

const (
	IsolationNone      IsolationLevel = "none"
	IsolationProcess   IsolationLevel = "process"
	IsolationContainer IsolationLevel = "container"
	IsolationVM        IsolationLevel = "vm"
	IsolationHardware  IsolationLevel = "hardware"
)

// WorkloadCompatibility represents the result of compatibility evaluation
type WorkloadCompatibility struct {
	ApplicationID         string
	ApplicationName       string
	AdapterID             string
	AdapterName           string
	WorkloadType          string
	Outcome               CompatibilityOutcome
	RequirementChecks     []RequirementValidation
	Decomposition         *DecompositionPlan
	ResourceCompatibility ResourceCompatibility
	SecurityCompatibility SecurityCompatibility
	VersionCompatibility  VersionCompatibility
	RuntimeCompatibility  RuntimeCompatibility
	OverallConfidence     float64
	AssessedAt            time.Time
	Constraints           []string
	Recommendations       []string
}

// CompatibilityOutcome represents the compatibility outcome
type CompatibilityOutcome string

const (
	OutcomeApplicationNotRecognized        CompatibilityOutcome = "application_not_recognized"
	OutcomeAdapterUnavailable              CompatibilityOutcome = "adapter_unavailable"
	OutcomeWorkloadUnsupported             CompatibilityOutcome = "workload_unsupported"
	OutcomeVersionIncompatible             CompatibilityOutcome = "version_incompatible"
	OutcomeMissingCapability               CompatibilityOutcome = "missing_capability"
	OutcomeResourceConstrained             CompatibilityOutcome = "resource_constrained"
	OutcomeSecurityRestricted              CompatibilityOutcome = "security_restricted"
	OutcomeNotPartitionable                CompatibilityOutcome = "not_partitionable"
	OutcomePartitionableNotRetrySafe       CompatibilityOutcome = "partitionable_not_retry_safe"
	OutcomeCompatibleNotBeneficial         CompatibilityOutcome = "compatible_not_beneficial"
	OutcomeCompatiblePotentiallyBeneficial CompatibilityOutcome = "compatible_potentially_beneficial"
	OutcomeCompatibleAndBeneficial         CompatibilityOutcome = "compatible_and_beneficial"
	OutcomeCompatibleExecutionReady        CompatibilityOutcome = "compatible_execution_ready"
)

// RequirementValidation represents a single requirement check
type RequirementValidation struct {
	Requirement string
	Category    string // "capability", "resource", "version", "security", "permission", "os", "arch"
	Satisfied   bool
	Required    string
	Available   string
	Details     string
	Severity    ValidationSeverity
}

type ValidationSeverity string

const (
	SeverityInfo     ValidationSeverity = "info"
	SeverityWarning  ValidationSeverity = "warning"
	SeverityError    ValidationSeverity = "error"
	SeverityCritical ValidationSeverity = "critical"
)

// DecompositionPlan describes how a workload can be decomposed
type DecompositionPlan struct {
	Supported                bool
	Strategies               []DecompositionStrategy
	SelectedStrategy         DecompositionStrategy
	TaskCount                int
	IndependenceLevel        float64 // 0.0 to 1.0
	InputPartitioning        PartitioningScheme
	OutputAggregation        AggregationScheme
	RetrySafe                bool
	Checkpointable           bool
	DeterministicAggregation bool
	EstimatedOverhead        float64
	EstimatedTaskCount       int
	Tasks                    []DecompositionTask
	InputPartitioningDetails PartitioningDetails
	OutputAggregationDetails AggregationDetails
	Constraints              []string
	Assumptions              []string
	GeneratedAt              time.Time
}

// DecompositionStrategy represents a decomposition strategy
type DecompositionStrategy string

const (
	StrategyBatchProcessing     DecompositionStrategy = "batch_processing"
	StrategyDataParallel        DecompositionStrategy = "data_parallel"
	StrategyTileBasedRendering  DecompositionStrategy = "tile_based_rendering"
	StrategyFrameBasedRendering DecompositionStrategy = "frame_based_rendering"
	StrategyChunkBased          DecompositionStrategy = "chunk_based"
	StrategyMonteCarlo          DecompositionStrategy = "monte_carlo"
	StrategyMapReduce           DecompositionStrategy = "map_reduce"
	StrategyPipeline            DecompositionStrategy = "pipeline"
	StrategyModelParallel       DecompositionStrategy = "model_parallel"
	StrategyPipelineParallel    DecompositionStrategy = "pipeline_parallel"
)

// PartitioningScheme represents how input data is partitioned
type PartitioningScheme string

const (
	PartitioningNone     PartitioningScheme = "none"
	PartitioningByFile   PartitioningScheme = "by_file"
	PartitioningByChunk  PartitioningScheme = "by_chunk"
	PartitioningByRow    PartitioningScheme = "by_row"
	PartitioningByTile   PartitioningScheme = "by_tile"
	PartitioningByFrame  PartitioningScheme = "by_frame"
	PartitioningBySample PartitioningScheme = "by_sample"
	PartitioningCustom   PartitioningScheme = "custom"
)

// AggregationScheme represents how results are aggregated
type AggregationScheme string

const (
	AggregationNone      AggregationScheme = "none"
	AggregationMerge     AggregationScheme = "merge"
	AggregationReduce    AggregationScheme = "reduce"
	AggregationConcat    AggregationScheme = "concat"
	AggregationComposite AggregationScheme = "composite"
	AggregationCustom    AggregationScheme = "custom"
)

// PartitioningDetails provides details about input partitioning
type PartitioningDetails struct {
	Scheme              PartitioningScheme
	PartitionCount      int
	PartitionSizeBytes  int64
	PartitionOverheadMs float64
	Dependencies        []string
	RequiresShuffle     bool
}

// AggregationDetails provides details about output aggregation
type AggregationDetails struct {
	Scheme              AggregationScheme
	AggregationTimeMs   float64
	IntermediateSizeMB  int64
	FinalOutputSizeMB   int64
	RequiresCoordinator bool
}

// ResourceCompatibility represents resource compatibility check results
type ResourceCompatibility struct {
	Compatible     bool
	WorkerMatches  []WorkerResourceMatch
	TotalAvailable ResourceRequirements
	Required       ResourceRequirements
	Shortfall      ResourceRequirements
	UtilizationPct float64
	Bottleneck     string
}

// WorkerResourceMatch represents a worker's resource match
type WorkerResourceMatch struct {
	WorkerID         string
	Hostname         string
	Available        ResourceRequirements
	Matched          bool
	UtilizationPct   float64
	MissingResources []string
	GPUAvailable     bool
}

// SecurityCompatibility represents security compatibility check results
type SecurityCompatibility struct {
	Compatible       bool
	RequiredTrust    TrustLevel
	AdapterTrust     TrustLevel
	PermissionGaps   []string
	PolicyViolations []string
	IsolationGap     bool
	Details          []string
}

type TrustLevel string

const (
	TrustLevelUntrusted TrustLevel = "untrusted"
	TrustLevelTrusted   TrustLevel = "trusted"
	TrustLevelSystem    TrustLevel = "system"
)

// VersionCompatibility represents version compatibility check results
type VersionCompatibility struct {
	Compatible     bool
	ApplicationVer string
	AdapterVer     string
	MinAdapterVer  string
	MaxAdapterVer  string
	Details        string
}

// RuntimeCompatibility represents runtime compatibility check results
type RuntimeCompatibility struct {
	Compatible       bool
	ApplicationOS    string
	WorkerOS         []string
	ApplicationArch  string
	WorkerArch       []string
	RuntimeVersion   string
	RequiredRuntime  string
	MissingRuntimes  []string
	ContainerSupport bool
	Details          []string
}

// CompatibilityEngine evaluates workload compatibility
type CompatibilityEngine struct {
	registry      *adapter.AdapterRegistry
	coordinator   *coordinator.Server
	discovery     *ProcessDiscovery
	workloadIntel *WorkloadIntelligence
}

// CompatibilityEngineConfig holds configuration for the compatibility engine
type CompatibilityEngineConfig struct {
	StrictVersionChecking  bool
	AllowUntrustedAdapters bool
	StrictResourceChecking bool
	StrictSecurityChecking bool
}

// DefaultCompatibilityEngineConfig returns default configuration
func DefaultCompatibilityEngineConfig() *CompatibilityEngineConfig {
	return &CompatibilityEngineConfig{
		StrictVersionChecking:  true,
		AllowUntrustedAdapters: false,
		StrictResourceChecking: true,
		StrictSecurityChecking: true,
	}
}

// NewCompatibilityEngine creates a new compatibility engine
func NewCompatibilityEngine(
	registry *adapter.AdapterRegistry,
	coordinator *coordinator.Server,
	discovery *ProcessDiscovery,
	workloadIntel *WorkloadIntelligence,
	config *CompatibilityEngineConfig,
) *CompatibilityEngine {
	if config == nil {
		config = DefaultCompatibilityEngineConfig()
	}
	return &CompatibilityEngine{
		registry:      registry,
		coordinator:   coordinator,
		discovery:     discovery,
		workloadIntel: workloadIntel,
	}
}

// EvaluateCompatibility evaluates workload compatibility for an application
func (ce *CompatibilityEngine) EvaluateCompatibility(ctx context.Context, app *DiscoveredApplication) (*WorkloadCompatibility, error) {
	// Find matching adapters
	adapters := ce.registry.ListAll()
	var bestMatch *WorkloadCompatibility
	bestScore := -1.0

	for _, reg := range adapters {
		if !reg.Enabled {
			continue
		}

		// reg is already a value type (adapter.RegisteredAdapter) from ListAll()
		regPtr := &reg
		compat := ce.evaluateAdapter(ctx, app, regPtr)
		if compat == nil {
			continue
		}

		score := ce.calculateCompatibilityScore(compat)
		if score > bestScore {
			bestScore = score
			bestMatch = compat
		}
	}

	if bestMatch == nil {
		return &WorkloadCompatibility{
			ApplicationID:     app.ID,
			ApplicationName:   app.Name,
			Outcome:           OutcomeAdapterUnavailable,
			AssessedAt:        time.Now(),
			Constraints:       []string{"No compatible adapters found"},
			OverallConfidence: 0.0,
		}, nil
	}

	return bestMatch, nil
}

// evaluateAdapter evaluates compatibility with a specific adapter
func (ce *CompatibilityEngine) evaluateAdapter(ctx context.Context, app *DiscoveredApplication, reg *adapter.RegisteredAdapter) *WorkloadCompatibility {
	compat := &WorkloadCompatibility{
		ApplicationID:   app.ID,
		ApplicationName: app.Name,
		AdapterID:       reg.Manifest.ID,
		AdapterName:     reg.Manifest.Name,
		WorkloadType:    ce.getWorkloadTypeForCategory(app.Category),
		AssessedAt:      time.Now(),
	}

	// Check version compatibility
	compat.VersionCompatibility = ce.checkVersionCompatibility(app, reg)

	// Check adapter capabilities
	compat.RequirementChecks = ce.checkRequirements(reg)

	// Check resource compatibility
	compat.ResourceCompatibility = ce.checkResourceCompatibility(app, reg)

	// Check security compatibility
	compat.SecurityCompatibility = ce.checkSecurityCompatibility(app, reg)

	// Check runtime compatibility
	compat.RuntimeCompatibility = ce.checkRuntimeCompatibility(app, reg)

	// Check decomposition support
	compat.Decomposition = ce.getDecompositionPlan(app, reg)

	// Determine overall outcome
	compat.Outcome = ce.determineOutcome(compat)

	// Calculate overall confidence
	compat.OverallConfidence = ce.calculateConfidence(compat)

	// Collect constraints and recommendations
	compat.Constraints = ce.collectConstraints(compat)
	compat.Recommendations = ce.generateRecommendations(compat)

	return compat
}

// getWorkloadTypeForCategory maps application category to workload type
func (ce *CompatibilityEngine) getWorkloadTypeForCategory(category ApplicationCategory) string {
	categoryToWorkload := map[ApplicationCategory]string{
		CategoryIDE:            "code_execution",
		CategoryDevelopment:    "code_execution",
		CategoryBrowser:        "web_browsing",
		CategoryVideo:          "video_rendering",
		Category3D:             "3d_rendering",
		CategoryAI:             "ai_inference",
		CategoryDataProcessing: "data_processing",
		CategoryOffice:         "document_processing",
		CategoryCommunication:  "communication",
		CategoryGaming:         "gaming",
		CategorySystem:         "system",
	}
	if wt, ok := categoryToWorkload[category]; ok {
		return wt
	}
	return "unknown"
}

// checkVersionCompatibility checks version compatibility using semver
func (ce *CompatibilityEngine) checkVersionCompatibility(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) VersionCompatibility {
	vc := VersionCompatibility{
		ApplicationVer: app.Version,
		AdapterVer:     reg.Manifest.Version,
	}

	// Extract min/max adapter version from manifest if available
	if reg.Manifest.MinAdapterVersion != "" {
		vc.MinAdapterVer = reg.Manifest.MinAdapterVersion
	}
	if reg.Manifest.MaxAdapterVersion != "" {
		vc.MaxAdapterVer = reg.Manifest.MaxAdapterVersion
	}

	// If both have versions, perform semver comparison
	if app.Version != "" && reg.Manifest.Version != "" {
		vc.Compatible = ce.compareVersions(app.Version, reg.Manifest.Version, vc.MinAdapterVer, vc.MaxAdapterVer)
		if vc.Compatible {
			vc.Details = "Versions compatible"
		} else {
			vc.Details = "Version mismatch: app=" + app.Version + " adapter=" + reg.Manifest.Version
		}
	} else if app.Version == "" {
		vc.Compatible = true
		vc.Details = "Application version unknown, assuming compatible"
	} else {
		vc.Compatible = true
		vc.Details = "Adapter version unknown, assuming compatible"
	}

	return vc
}

// compareVersions compares application version with adapter version range
func (ce *CompatibilityEngine) compareVersions(appVer, adapterVer, minVer, maxVer string) bool {
	// Simple semver comparison - in production use a proper semver library
	// For now, assume compatible if versions are present
	// TODO: Implement proper semver comparison
	return true
}

// checkRequirements checks adapter requirements
func (ce *CompatibilityEngine) checkRequirements(reg *adapter.RegisteredAdapter) []RequirementValidation {
	var checks []RequirementValidation

	// Check capabilities
	for _, cap := range reg.Manifest.RequiredCapabilities {
		checks = append(checks, RequirementValidation{
			Requirement: cap,
			Category:    "capability",
			Satisfied:   true, // Will be validated against worker capabilities
			Required:    cap,
			Available:   "pending_worker_check",
			Severity:    SeverityInfo,
		})
	}

	// Check permissions
	for _, perm := range reg.Manifest.RequiredPermissions {
		checks = append(checks, RequirementValidation{
			Requirement: perm,
			Category:    "permission",
			Satisfied:   true, // Simplified - would check against policy
			Required:    perm,
			Available:   "pending_policy_check",
			Severity:    SeverityInfo,
		})
	}

	// Check OS support
	if len(reg.Manifest.SupportedOS) > 0 {
		found := false
		for _, os := range reg.Manifest.SupportedOS {
			if os == runtime.GOOS {
				found = true
				break
			}
		}
		checks = append(checks, RequirementValidation{
			Requirement: "OS: " + runtime.GOOS,
			Category:    "os",
			Satisfied:   found,
			Required:    strings.Join(reg.Manifest.SupportedOS, ", "),
			Available:   runtime.GOOS,
			Severity:    SeverityError,
			Details:     "Operating system compatibility",
		})
	}

	// Check Architecture support
	if len(reg.Manifest.SupportedArch) > 0 {
		found := false
		for _, arch := range reg.Manifest.SupportedArch {
			if arch == runtime.GOARCH {
				found = true
				break
			}
		}
		checks = append(checks, RequirementValidation{
			Requirement: "Arch: " + runtime.GOARCH,
			Category:    "arch",
			Satisfied:   found,
			Required:    strings.Join(reg.Manifest.SupportedArch, ", "),
			Available:   runtime.GOARCH,
			Severity:    SeverityError,
			Details:     "Architecture compatibility",
		})
	}

	return checks
}

// checkResourceCompatibility checks resource compatibility against actual workers
func (ce *CompatibilityEngine) checkResourceCompatibility(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) ResourceCompatibility {
	// Get available workers
	workers := ce.coordinator.GetWorkers()

	var matches []WorkerResourceMatch
	totalAvail := ResourceRequirements{}
	required := ce.getResourceRequirements(app, reg)

	for _, w := range workers {
		// Only consider online workers with available slots
		if getString(w, "status") != "ONLINE" {
			continue
		}
		if getInt(w, "available_slots") <= 0 {
			continue
		}

		availCPU := getFloat64(w, "cpu_cores") * (1.0 - getFloat64(w, "cpu_utilization"))
		availMem := int64(getFloat64(w, "memory_bytes") * (1.0 - getFloat64(w, "memory_utilization")))
		availDisk := int64(getFloat64(w, "disk_bytes") * 0.8) // Estimate 80% available

		// Check GPU availability
		gpuAvail := false
		if gpuCount := getInt(w, "gpu_count"); gpuCount > 0 {
			gpuAvail = true
		}

		match := WorkerResourceMatch{
			WorkerID: getString(w, "worker_id"),
			Hostname: getString(w, "hostname"),
			Available: ResourceRequirements{
				CPUCores:             availCPU,
				MemoryBytes:          availMem,
				DiskBytes:            availDisk,
				GPUCount:             getInt(w, "gpu_count"),
				PreferredCPUCores:    getFloat64(w, "cpu_cores"),
				PreferredMemoryBytes: int64(getFloat64(w, "memory_bytes")),
			},
			Matched:          availCPU >= 1.0 && availMem >= 1024*1024*1024, // At least 1 CPU core and 1GB RAM
			UtilizationPct:   getFloat64(w, "cpu_utilization"),
			MissingResources: []string{},
			GPUAvailable:     gpuAvail,
		}

		// Check if this worker meets requirements
		if availCPU < 1.0 {
			match.MissingResources = append(match.MissingResources, "insufficient CPU cores")
		}
		if availMem < 1024*1024*1024 {
			match.MissingResources = append(match.MissingResources, "insufficient memory")
		}

		matches = append(matches, match)

		// Accumulate totals
		totalAvail.CPUCores += availCPU
		totalAvail.MemoryBytes += availMem
		totalAvail.DiskBytes += availDisk
		if gpuAvail {
			totalAvail.GPUCount++
		}
	}

	// Calculate utilization and bottleneck
	utilPct := 0.0
	bottleneck := ""
	if required.CPUCores > 0 {
		utilPct = required.CPUCores / math.Max(totalAvail.CPUCores, 1.0)
		if utilPct > 0.9 {
			bottleneck = "CPU"
		}
	}

	memUtil := float64(required.MemoryBytes) / math.Max(float64(totalAvail.MemoryBytes), 1.0)
	if memUtil > utilPct {
		utilPct = memUtil
		bottleneck = "Memory"
	}

	return ResourceCompatibility{
		Compatible:     len(matches) > 0,
		WorkerMatches:  matches,
		TotalAvailable: totalAvail,
		Required:       required,
		UtilizationPct: utilPct,
		Bottleneck:     bottleneck,
	}
}

// getResourceRequirements extracts resource requirements from app and adapter
func (ce *CompatibilityEngine) getResourceRequirements(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) ResourceRequirements {
	// Start with adapter manifest requirements if available
	req := ResourceRequirements{
		CPUCores:    1.0,
		MemoryBytes: 1024 * 1024 * 1024, // 1GB default
		DiskBytes:   1024 * 1024 * 1024, // 1GB default
	}

	// Override with adapter manifest requirements if specified
	if reg.Manifest.ResourceRequirements != nil {
		ar := reg.Manifest.ResourceRequirements
		req = ResourceRequirements{
			CPUCores:             ar.CPUCores,
			MemoryBytes:          ar.MemoryBytes,
			DiskBytes:            ar.DiskBytes,
			GPUCount:             ar.GPUCount,
			PreferredCPUCores:    ar.PreferredCPUCores,
			PreferredMemoryBytes: ar.PreferredMemoryBytes,
			PreferredDiskBytes:   ar.PreferredDiskBytes,
			OS:                   ar.OS,
			Arch:                 ar.Arch,
			Tags:                 ar.Tags,
		}
	}

	// Adjust based on application category
	switch app.Category {
	case CategoryVideo, Category3D:
		req.MemoryBytes = max(req.MemoryBytes, 8*1024*1024*1024) // 8GB
		req.GPUCount = max(req.GPUCount, 1)
		req.DiskBytes = max(req.DiskBytes, 10*1024*1024*1024) // 10GB
	case CategoryAI:
		req.MemoryBytes = max(req.MemoryBytes, 16*1024*1024*1024) // 16GB
		req.GPUCount = max(req.GPUCount, 1)
	}

	return req
}

// checkSecurityCompatibility checks security compatibility
func (ce *CompatibilityEngine) checkSecurityCompatibility(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) SecurityCompatibility {
	// Determine adapter trust level
	trustLevel := TrustLevelUntrusted
	if reg.Manifest.Trusted {
		trustLevel = TrustLevelTrusted
	} else if reg.Enabled {
		// Enabled but not explicitly trusted
		trustLevel = TrustLevelUntrusted
	}

	sc := SecurityCompatibility{
		Compatible:       trustLevel == TrustLevelTrusted,
		RequiredTrust:    TrustLevelTrusted,
		AdapterTrust:     trustLevel,
		PermissionGaps:   []string{},
		PolicyViolations: []string{},
		IsolationGap:     false,
		Details:          []string{},
	}

	if trustLevel == TrustLevelUntrusted {
		sc.PermissionGaps = append(sc.PermissionGaps, "Adapter not explicitly trusted")
		sc.Details = append(sc.Details, "Adapter requires manual trust approval")
	}

	// Check required permissions
	for _, perm := range reg.Manifest.RequiredPermissions {
		// In a real implementation, check against policy engine
		// For now, assume permissions are granted if adapter is trusted
		if trustLevel != TrustLevelTrusted {
			sc.PermissionGaps = append(sc.PermissionGaps, perm)
		}
	}

	// Check isolation level requirements
	if reg.Manifest.IsolationLevel != "" {
		// In a real implementation, check if cluster supports required isolation
		// For now, assume process isolation is available
		if reg.Manifest.IsolationLevel != string(IsolationProcess) && reg.Manifest.IsolationLevel != string(IsolationNone) {
			sc.IsolationGap = true
			sc.Details = append(sc.Details, "Required isolation level not available: "+reg.Manifest.IsolationLevel)
		}
	}

	return sc
}

// checkRuntimeCompatibility checks runtime compatibility
func (ce *CompatibilityEngine) checkRuntimeCompatibility(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) RuntimeCompatibility {
	rc := RuntimeCompatibility{
		Compatible:       true,
		ApplicationOS:    runtime.GOOS,
		ApplicationArch:  runtime.GOARCH,
		WorkerOS:         []string{runtime.GOOS},
		WorkerArch:       []string{runtime.GOARCH},
		ContainerSupport: true,
		Details:          []string{},
	}

	if len(reg.Manifest.SupportedOS) > 0 {
		found := false
		for _, os := range reg.Manifest.SupportedOS {
			if os == runtime.GOOS {
				found = true
				break
			}
		}
		rc.Compatible = found
		if !found {
			rc.Details = append(rc.Details, "OS not supported by adapter: "+strings.Join(reg.Manifest.SupportedOS, ", "))
		}
	}

	if len(reg.Manifest.SupportedArch) > 0 {
		found := false
		for _, arch := range reg.Manifest.SupportedArch {
			if arch == runtime.GOARCH {
				found = true
				break
			}
		}
		rc.Compatible = rc.Compatible && found
		if !found {
			rc.Details = append(rc.Details, "Architecture not supported by adapter: "+strings.Join(reg.Manifest.SupportedArch, ", "))
		}
	}

	return rc
}

// getDecompositionPlan gets the decomposition plan for an application
func (ce *CompatibilityEngine) getDecompositionPlan(app *DiscoveredApplication, reg *adapter.RegisteredAdapter) *DecompositionPlan {
	workloadType := ce.getWorkloadTypeForCategory(app.Category)
	strategies := ce.getSupportedStrategies(workloadType, &reg.Manifest)

	dp := &DecompositionPlan{
		Supported:         len(strategies) > 0,
		Strategies:        strategies,
		IndependenceLevel: 0.5,
		RetrySafe:         false,
		Checkpointable:    false,
		GeneratedAt:       time.Now(),
		Constraints:       []string{},
		Assumptions:       []string{},
	}

	if len(strategies) == 0 {
		dp.Constraints = append(dp.Constraints, "No supported decomposition strategies for workload type: "+workloadType)
		return dp
	}

	// Select best strategy
	dp.SelectedStrategy = ce.selectBestStrategy(strategies, app, &reg.Manifest)
	dp.TaskCount = ce.estimateTaskCount(app, dp.SelectedStrategy)
	dp.InputPartitioning = ce.getPartitioningScheme(dp.SelectedStrategy)
	dp.OutputAggregation = ce.getAggregationScheme(dp.SelectedStrategy)
	dp.RetrySafe = ce.isRetrySafe(dp.SelectedStrategy)
	dp.Checkpointable = ce.isCheckpointable(dp.SelectedStrategy, &reg.Manifest)
	dp.DeterministicAggregation = ce.isDeterministicAggregation(dp.SelectedStrategy)
	dp.EstimatedOverhead = ce.estimateOverhead(dp.SelectedStrategy)
	dp.EstimatedTaskCount = dp.TaskCount
	dp.InputPartitioningDetails = ce.getPartitioningDetails(dp.SelectedStrategy, app)
	dp.OutputAggregationDetails = ce.getAggregationDetails(dp.SelectedStrategy, app)
	dp.Tasks = ce.generateTasks(app, dp.SelectedStrategy, dp.TaskCount)
	dp.IndependenceLevel = ce.calculateIndependenceLevel(dp.SelectedStrategy)
	dp.Constraints = ce.identifyConstraints(app, dp.SelectedStrategy)
	dp.Assumptions = ce.identifyAssumptions(app, dp.SelectedStrategy)

	return dp
}

// getSupportedStrategies returns supported decomposition strategies for a workload type
func (ce *CompatibilityEngine) getSupportedStrategies(workloadType string, manifest *adapter.AdapterManifest) []DecompositionStrategy {
	var strategies []DecompositionStrategy

	switch workloadType {
	case "video_rendering":
		strategies = append(strategies, StrategyFrameBasedRendering, StrategyTileBasedRendering)
	case "3d_rendering":
		strategies = append(strategies, StrategyTileBasedRendering, StrategyFrameBasedRendering)
	case "video":
		strategies = append(strategies, StrategyFrameBasedRendering)
	case "ai_inference":
		strategies = append(strategies, StrategyDataParallel, StrategyBatchProcessing)
	case "ai_training":
		strategies = append(strategies, StrategyDataParallel, StrategyModelParallel, StrategyPipelineParallel)
	case "data_processing":
		strategies = append(strategies, StrategyDataParallel, StrategyChunkBased, StrategyMapReduce)
	case "code_execution":
		strategies = append(strategies, StrategyBatchProcessing, StrategyPipeline)
	case "document_processing":
		strategies = append(strategies, StrategyChunkBased)
	case "web_browsing":
		// Generally not decomposable
	default:
		strategies = append(strategies, StrategyBatchProcessing)
	}

	// Check if adapter supports these strategies
	var supported []DecompositionStrategy
	for _, s := range strategies {
		if ce.adapterSupportsStrategy(manifest, s) {
			supported = append(supported, s)
		}
	}

	return supported
}

// adapterSupportsStrategy checks if adapter supports a decomposition strategy
func (ce *CompatibilityEngine) adapterSupportsStrategy(manifest *adapter.AdapterManifest, strategy DecompositionStrategy) bool {
	// Check if adapter declares support for this strategy
	for _, cap := range manifest.RequiredCapabilities {
		if strings.Contains(strings.ToLower(cap), strings.ToLower(string(strategy))) {
			return true
		}
	}
	// Default: allow common strategies
	switch strategy {
	case StrategyBatchProcessing, StrategyDataParallel:
		return true
	default:
		return false
	}
}

// estimateTaskCount estimates the number of tasks for a strategy
func (ce *CompatibilityEngine) estimateTaskCount(app *DiscoveredApplication, strategy DecompositionStrategy) int {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		return 16 // Default tile/frame count
	case StrategyDataParallel, StrategyChunkBased:
		return 8
	case StrategyBatchProcessing:
		return 4
	case StrategyMonteCarlo:
		return 32
	default:
		return 4
	}
}

// getPartitioningScheme returns the partitioning scheme for a strategy
func (ce *CompatibilityEngine) getPartitioningScheme(strategy DecompositionStrategy) PartitioningScheme {
	switch strategy {
	case StrategyTileBasedRendering:
		return PartitioningByTile
	case StrategyFrameBasedRendering:
		return PartitioningByFrame
	case StrategyDataParallel:
		return PartitioningByChunk
	case StrategyChunkBased:
		return PartitioningByChunk
	case StrategyBatchProcessing:
		return PartitioningByFile
	case StrategyMonteCarlo:
		return PartitioningBySample
	default:
		return PartitioningNone
	}
}

// getAggregationScheme returns the aggregation scheme for a strategy
func (ce *CompatibilityEngine) getAggregationScheme(strategy DecompositionStrategy) AggregationScheme {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		return AggregationComposite
	case StrategyDataParallel:
		return AggregationMerge
	case StrategyChunkBased:
		return AggregationConcat
	case StrategyMapReduce:
		return AggregationReduce
	case StrategyBatchProcessing:
		return AggregationMerge
	default:
		return AggregationNone
	}
}

// isRetrySafe checks if a strategy is retry-safe
func (ce *CompatibilityEngine) isRetrySafe(strategy DecompositionStrategy) bool {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering, StrategyDataParallel, StrategyChunkBased:
		return true
	case StrategyMonteCarlo:
		return true
	case StrategyBatchProcessing:
		return true
	default:
		return false
	}
}

// isCheckpointable checks if a strategy supports checkpointing
func (ce *CompatibilityEngine) isCheckpointable(strategy DecompositionStrategy, manifest *adapter.AdapterManifest) bool {
	// Check if adapter supports checkpointing
	for _, cap := range manifest.RequiredCapabilities {
		if strings.Contains(strings.ToLower(cap), "checkpoint") {
			return true
		}
	}
	// Default: some strategies support checkpointing by default
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering, StrategyDataParallel, StrategyChunkBased:
		return true
	default:
		return false
	}
}

// isDeterministicAggregation checks if aggregation is deterministic
func (ce *CompatibilityEngine) isDeterministicAggregation(strategy DecompositionStrategy) bool {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering, StrategyDataParallel, StrategyChunkBased:
		return true
	default:
		return false
	}
}

// estimateOverhead estimates the overhead for a strategy
func (ce *CompatibilityEngine) estimateOverhead(strategy DecompositionStrategy) float64 {
	switch strategy {
	case StrategyTileBasedRendering:
		return 0.15 // 15% overhead
	case StrategyFrameBasedRendering:
		return 0.10
	case StrategyDataParallel:
		return 0.10
	case StrategyChunkBased:
		return 0.05
	case StrategyBatchProcessing:
		return 0.05
	case StrategyMonteCarlo:
		return 0.02
	default:
		return 0.10
	}
}

// getPartitioningDetails returns partitioning details
func (ce *CompatibilityEngine) getPartitioningDetails(strategy DecompositionStrategy, app *DiscoveredApplication) PartitioningDetails {
	scheme := ce.getPartitioningScheme(strategy)
	taskCount := ce.estimateTaskCount(app, strategy)

	return PartitioningDetails{
		Scheme:              scheme,
		PartitionCount:      taskCount,
		PartitionSizeBytes:  1024 * 1024 * 100, // 100MB default
		PartitionOverheadMs: 50.0,
		Dependencies:        []string{},
		RequiresShuffle:     false,
	}
}

// getAggregationDetails returns aggregation details
func (ce *CompatibilityEngine) getAggregationDetails(strategy DecompositionStrategy, app *DiscoveredApplication) AggregationDetails {
	scheme := ce.getAggregationScheme(strategy)

	return AggregationDetails{
		Scheme:              scheme,
		AggregationTimeMs:   100.0,
		IntermediateSizeMB:  100,
		FinalOutputSizeMB:   500,
		RequiresCoordinator: true,
	}
}

// selectBestStrategy selects the most appropriate decomposition strategy
func (ce *CompatibilityEngine) selectBestStrategy(strategies []DecompositionStrategy, app *DiscoveredApplication, manifest *adapter.AdapterManifest) DecompositionStrategy {
	// Prefer strategies that the adapter explicitly supports
	for _, s := range strategies {
		if ce.adapterExplicitlySupports(manifest, s) {
			return s
		}
	}

	// Default priority order based on workload type
	workloadType := ce.getWorkloadTypeForCategory(app.Category)
	switch workloadType {
	case "video_rendering", "video":
		return StrategyFrameBasedRendering
	case "3d_rendering":
		return StrategyTileBasedRendering
	case "ai_inference", "ai_training":
		return StrategyDataParallel
	case "data_processing":
		return StrategyDataParallel
	case "code_execution":
		return StrategyBatchProcessing
	case "document_processing":
		return StrategyChunkBased
	case "monte_carlo":
		return StrategyMonteCarlo
	default:
		return StrategyBatchProcessing
	}
}

func (ce *CompatibilityEngine) adapterExplicitlySupports(manifest *adapter.AdapterManifest, strategy DecompositionStrategy) bool {
	for _, cap := range manifest.RequiredCapabilities {
		if strings.EqualFold(cap, string(strategy)) {
			return true
		}
	}
	return false
}

// generateTasks generates decomposition tasks
func (ce *CompatibilityEngine) generateTasks(app *DiscoveredApplication, strategy DecompositionStrategy, taskCount int) []DecompositionTask {
	var tasks []DecompositionTask
	scheme := ce.getPartitioningScheme(strategy)
	aggScheme := ce.getAggregationScheme(strategy)

	for i := 0; i < taskCount; i++ {
		task := DecompositionTask{
			TaskID: fmt.Sprintf("%s-task-%d", app.ID, i),
			InputPartition: PartitionInfo{
				PartitionID:     fmt.Sprintf("partition-%d", i),
				Scheme:          scheme,
				StartOffset:     int64(i) * 1024 * 1024 * 100,
				EndOffset:       int64(i+1) * 1024 * 1024 * 100,
				SizeBytes:       1024 * 1024 * 100,
				RequiresShuffle: false,
			},
			OutputExpectation: OutputInfo{
				PartitionID:    fmt.Sprintf("partition-%d", i),
				Scheme:         aggScheme,
				ExpectedSizeMB: 100,
				Format:         "raw",
				RequiresMerge:  aggScheme != AggregationNone,
			},
			RequiredResources: ResourceRequirements{
				CPUCores:    1.0,
				MemoryBytes: 1024 * 1024 * 1024,
				DiskBytes:   1024 * 1024 * 1024,
			},
			Dependencies:      []string{},
			Retryable:         ce.isRetrySafe(strategy),
			Checkpointable:    ce.isCheckpointable(strategy, nil),
			EstimatedDuration: time.Minute * 5,
			Priority:          0,
		}
		tasks = append(tasks, task)
	}
	return tasks
}

// calculateIndependenceLevel calculates the independence level for a strategy
func (ce *CompatibilityEngine) calculateIndependenceLevel(strategy DecompositionStrategy) float64 {
	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		return 0.95
	case StrategyDataParallel, StrategyChunkBased:
		return 0.90
	case StrategyBatchProcessing:
		return 0.80
	case StrategyMonteCarlo:
		return 0.99
	case StrategyMapReduce:
		return 0.70
	default:
		return 0.50
	}
}

// identifyConstraints identifies constraints for a strategy
func (ce *CompatibilityEngine) identifyConstraints(app *DiscoveredApplication, strategy DecompositionStrategy) []string {
	var constraints []string

	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		constraints = append(constraints, "Requires GPU for optimal performance")
		constraints = append(constraints, "Frame/tile boundaries must be deterministic")
	case StrategyDataParallel:
		constraints = append(constraints, "Input data must be partitionable")
		constraints = append(constraints, "Aggregation must be associative")
	case StrategyChunkBased:
		constraints = append(constraints, "Chunk boundaries may affect output quality")
	case StrategyBatchProcessing:
		constraints = append(constraints, "Tasks are processed sequentially per worker")
	}

	if app.Category == CategoryAI {
		constraints = append(constraints, "Model weights must be distributed to all workers")
	}

	return constraints
}

// identifyAssumptions identifies assumptions for a strategy
func (ce *CompatibilityEngine) identifyAssumptions(app *DiscoveredApplication, strategy DecompositionStrategy) []string {
	var assumptions []string

	assumptions = append(assumptions, "Workers have sufficient resources for assigned tasks")
	assumptions = append(assumptions, "Network bandwidth is adequate for data transfer")
	assumptions = append(assumptions, "Workers run compatible OS/architecture")

	switch strategy {
	case StrategyTileBasedRendering, StrategyFrameBasedRendering:
		assumptions = append(assumptions, "Rendering output can be composited without artifacts")
	case StrategyDataParallel:
		assumptions = append(assumptions, "Data partitions are independent")
	case StrategyMonteCarlo:
		assumptions = append(assumptions, "Random seeds produce independent samples")
	}

	return assumptions
}

// determineOutcome determines the overall compatibility outcome
func (ce *CompatibilityEngine) determineOutcome(compat *WorkloadCompatibility) CompatibilityOutcome {
	// Check for critical failures first
	for _, check := range compat.RequirementChecks {
		if !check.Satisfied && check.Severity == SeverityCritical {
			switch check.Category {
			case "capability":
				return OutcomeMissingCapability
			case "version":
				return OutcomeVersionIncompatible
			case "security":
				return OutcomeSecurityRestricted
			case "permission":
				return OutcomeMissingCapability
			case "os":
				return OutcomeVersionIncompatible
			case "arch":
				return OutcomeVersionIncompatible
			}
		}
	}

	// Check security
	if !compat.SecurityCompatibility.Compatible {
		return OutcomeSecurityRestricted
	}

	// Check runtime
	if !compat.RuntimeCompatibility.Compatible {
		return OutcomeVersionIncompatible
	}

	// Check resources
	if !compat.ResourceCompatibility.Compatible {
		return OutcomeResourceConstrained
	}

	// Check decomposition
	if compat.Decomposition == nil || !compat.Decomposition.Supported {
		return OutcomeNotPartitionable
	}

	if !compat.Decomposition.RetrySafe {
		return OutcomePartitionableNotRetrySafe
	}

	// Check if adapter is available
	if compat.AdapterID == "" {
		return OutcomeAdapterUnavailable
	}

	// Determine if beneficial
	if compat.Outcome == "" {
		// Check if there's a compatible adapter
		if compat.AdapterID != "" && compat.VersionCompatibility.Compatible &&
			compat.ResourceCompatibility.Compatible && compat.SecurityCompatibility.Compatible {
			if compat.Decomposition != nil && compat.Decomposition.Supported && compat.Decomposition.RetrySafe {
				// Check if beneficial (simplified)
				return OutcomeCompatibleAndBeneficial
			}
			return OutcomeCompatiblePotentiallyBeneficial
		}
	}

	return OutcomeCompatibleNotBeneficial
}

// calculateConfidence calculates overall confidence
func (ce *CompatibilityEngine) calculateConfidence(compat *WorkloadCompatibility) float64 {
	confidence := 0.5

	// Adapter match
	if compat.AdapterID != "" {
		confidence += 0.2
	}

	// Version compatibility
	if compat.VersionCompatibility.Compatible {
		confidence += 0.1
	}

	// Resource compatibility
	if compat.ResourceCompatibility.Compatible {
		confidence += 0.1
	}

	// Security
	if compat.SecurityCompatibility.Compatible {
		confidence += 0.1
	}

	// Runtime
	if compat.RuntimeCompatibility.Compatible {
		confidence += 0.1
	}

	// Decomposition
	if compat.Decomposition != nil && compat.Decomposition.Supported {
		confidence += 0.1
	}

	// Clamp
	if confidence > 1.0 {
		confidence = 1.0
	}
	if confidence < 0.0 {
		confidence = 0.0
	}

	return confidence
}

// calculateCompatibilityScore calculates a compatibility score for ranking
func (ce *CompatibilityEngine) calculateCompatibilityScore(compat *WorkloadCompatibility) float64 {
	score := 0.0

	// Base score from confidence
	score += compat.OverallConfidence * 50.0

	// Outcome bonus
	switch compat.Outcome {
	case OutcomeCompatibleAndBeneficial:
		score += 30.0
	case OutcomeCompatiblePotentiallyBeneficial:
		score += 20.0
	case OutcomeCompatibleExecutionReady:
		score += 25.0
	case OutcomeCompatibleNotBeneficial:
		score += 10.0
	}

	// Adapter match bonus
	if compat.AdapterID != "" {
		score += 10.0
	}

	// Decomposition support
	if compat.Decomposition != nil && compat.Decomposition.Supported {
		score += 10.0
		if compat.Decomposition.RetrySafe {
			score += 5.0
		}
		if compat.Decomposition.Checkpointable {
			score += 5.0
		}
	}

	// Confidence contribution
	score += compat.OverallConfidence * 20.0

	return score
}

// collectConstraints collects constraints
func (ce *CompatibilityEngine) collectConstraints(compat *WorkloadCompatibility) []string {
	var constraints []string

	for _, check := range compat.RequirementChecks {
		if !check.Satisfied {
			constraints = append(constraints, check.Requirement+": "+check.Details)
		}
	}

	if !compat.SecurityCompatibility.Compatible {
		constraints = append(constraints, "Security requirements not met")
		for _, gap := range compat.SecurityCompatibility.PermissionGaps {
			constraints = append(constraints, "Permission gap: "+gap)
		}
	}

	if !compat.ResourceCompatibility.Compatible {
		constraints = append(constraints, "Insufficient cluster resources")
	}

	if compat.Decomposition != nil && !compat.Decomposition.Supported {
		constraints = append(constraints, "Workload cannot be decomposed")
	}

	if compat.Decomposition != nil && !compat.Decomposition.RetrySafe {
		constraints = append(constraints, "Decomposition not retry-safe")
	}

	for _, gap := range compat.SecurityCompatibility.PermissionGaps {
		constraints = append(constraints, "Permission gap: "+gap)
	}

	for _, violation := range compat.SecurityCompatibility.PolicyViolations {
		constraints = append(constraints, "Policy violation: "+violation)
	}

	if compat.VersionCompatibility.Compatible == false {
		constraints = append(constraints, "Version incompatible: "+compat.VersionCompatibility.Details)
	}

	for _, rt := range compat.RuntimeCompatibility.MissingRuntimes {
		constraints = append(constraints, "Missing runtime: "+rt)
	}

	if compat.Decomposition != nil && !compat.Decomposition.RetrySafe {
		constraints = append(constraints, "Decomposition not retry-safe")
	}

	if compat.Decomposition != nil && !compat.Decomposition.Checkpointable {
		constraints = append(constraints, "Decomposition not checkpointable")
	}

	return constraints
}

// generateRecommendations generates recommendations
func (ce *CompatibilityEngine) generateRecommendations(compat *WorkloadCompatibility) []string {
	var recommendations []string

	if compat.Outcome == OutcomeCompatibleAndBeneficial || compat.Outcome == OutcomeCompatiblePotentiallyBeneficial {
		recommendations = append(recommendations, "Workload is ready for offloading")
	}

	if compat.Decomposition != nil && compat.Decomposition.Supported {
		recommendations = append(recommendations, "Workload can be decomposed using "+string(compat.Decomposition.SelectedStrategy))
	}

	if !compat.SecurityCompatibility.Compatible {
		recommendations = append(recommendations, "Resolve security/trust issues before offloading")
	}

	if !compat.ResourceCompatibility.Compatible {
		recommendations = append(recommendations, "Add more cluster resources or reduce workload size")
	}

	if !compat.VersionCompatibility.Compatible {
		recommendations = append(recommendations, "Update adapter or application version")
	}

	if !compat.RuntimeCompatibility.Compatible {
		recommendations = append(recommendations, "Ensure worker OS/arch compatibility")
	}

	if compat.Decomposition != nil && !compat.Decomposition.RetrySafe {
		recommendations = append(recommendations, "Decomposition not retry-safe - manual intervention may be needed")
	}

	if compat.Decomposition != nil && !compat.Decomposition.Checkpointable {
		recommendations = append(recommendations, "Decomposition not checkpointable - no resume capability")
	}

	return recommendations
}

// Helper functions for type-safe extraction from map[string]any
func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	if v, ok := m[key].(int); ok {
		return v
	}
	if v, ok := m[key].(int64); ok {
		return int(v)
	}
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func getInt64(m map[string]any, key string) int64 {
	if v, ok := m[key].(int64); ok {
		return v
	}
	if v, ok := m[key].(int); ok {
		return int64(v)
	}
	if v, ok := m[key].(float64); ok {
		return int64(v)
	}
	return 0
}

func getFloat64(m map[string]any, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	if v, ok := m[key].(int); ok {
		return float64(v)
	}
	if v, ok := m[key].(int64); ok {
		return float64(v)
	}
	return 0
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

func getStringSlice(m map[string]any, key string) []string {
	if v, ok := m[key].([]string); ok {
		return v
	}
	if v, ok := m[key].([]any); ok {
		result := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

func getStringMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	if v, ok := m[key].(map[string]string); ok {
		result := make(map[string]any, len(v))
		for k, val := range v {
			result[k] = val
		}
		return result
	}
	return nil
}

func getTime(m map[string]any, key string) time.Time {
	if v, ok := m[key].(time.Time); ok {
		return v
	}
	if v, ok := m[key].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
	}
	return time.Time{}
}

