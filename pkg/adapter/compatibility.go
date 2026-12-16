package adapter

import (
	"context"
	"time"
)

// WorkloadMetadata describes a workload's identity and requirements for adapter validation
type WorkloadMetadata struct {
	WorkloadID          string
	ApplicationID       string
	ApplicationName     string
	ApplicationVersion  string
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

// CompatibilityOutcome represents the compatibility outcome
type CompatibilityOutcome string

const (
	OutcomeCompatible                CompatibilityOutcome = "compatible"
	OutcomeCompatibleWithConstraints CompatibilityOutcome = "compatible_with_constraints"
	OutcomeIncompatible              CompatibilityOutcome = "incompatible"
	OutcomeUnknown                   CompatibilityOutcome = "unknown"
	OutcomeRequiresApproval          CompatibilityOutcome = "requires_approval"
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

// AdapterCompatibilityResult represents the result of adapter compatibility validation
type AdapterCompatibilityResult struct {
	AdapterID           string
	AdapterName         string
	AdapterVersion      string
	WorkloadID          string
	Outcome             CompatibilityOutcome
	RequirementChecks   []RequirementValidation
	SupportedStrategies []DecompositionStrategy
	ResourceMatch       ResourceCompatibility
	VersionMatch        VersionCompatibility
	RuntimeMatch        RuntimeCompatibility
	SecurityMatch       SecurityCompatibility
	OverallConfidence   float64
	Constraints         []string
	Recommendations     []string
	EvaluatedAt         time.Time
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

// CompatibilityValidator provides adapter-level compatibility validation
type CompatibilityValidator interface {
	// ValidateWorkloadCompatibility validates if this adapter can handle the workload
	ValidateWorkloadCompatibility(ctx context.Context, workload WorkloadMetadata) AdapterCompatibilityResult

	// GetSupportedDecompositionStrategies returns strategies this adapter supports
	GetSupportedDecompositionStrategies() []DecompositionStrategy

	// GetResourceRequirements returns the resource requirements for this adapter
	GetResourceRequirements() ResourceRequirements

	// ValidateRequirements validates specific requirements against this adapter
	ValidateRequirements(ctx context.Context, workload WorkloadMetadata) []RequirementValidation
}

// OptionalCapabilityAdapter is an optional interface for adapters that support compatibility validation
type OptionalCapabilityAdapter interface {
	ApplicationAdapter
	CompatibilityValidator
}

// DecompositionStrategyInfo provides metadata about a decomposition strategy
type DecompositionStrategyInfo struct {
	Strategy                 DecompositionStrategy
	Description              string
	SupportedWorkloadTypes   []string
	RequiresGPU              bool
	RequiresCheckpointing    bool
	TypicalTaskCount         int
	TypicalOverheadPct       float64
	RetrySafe                bool
	Checkpointable           bool
	DeterministicAggregation bool
	InputPartitioning        PartitioningScheme
	OutputAggregation        AggregationScheme
}

// StandardDecompositionStrategies returns standard decomposition strategy metadata
func StandardDecompositionStrategies() []DecompositionStrategyInfo {
	return []DecompositionStrategyInfo{
		{
			Strategy:                 StrategyBatchProcessing,
			Description:              "Process independent batches of work in parallel",
			SupportedWorkloadTypes:   []string{"batch_processing", "code_execution", "data_processing"},
			RequiresGPU:              false,
			RequiresCheckpointing:    false,
			TypicalTaskCount:         4,
			TypicalOverheadPct:       5.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByFile,
			OutputAggregation:        AggregationMerge,
		},
		{
			Strategy:                 StrategyDataParallel,
			Description:              "Divide dataset into chunks processed independently",
			SupportedWorkloadTypes:   []string{"ai_inference", "ai_training", "data_processing", "image_processing"},
			RequiresGPU:              false,
			RequiresCheckpointing:    false,
			TypicalTaskCount:         8,
			TypicalOverheadPct:       10.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByChunk,
			OutputAggregation:        AggregationMerge,
		},
		{
			Strategy:                 StrategyTileBasedRendering,
			Description:              "Divide rendering into independent tiles",
			SupportedWorkloadTypes:   []string{"3d_rendering", "video_rendering", "image_processing"},
			RequiresGPU:              true,
			RequiresCheckpointing:    true,
			TypicalTaskCount:         16,
			TypicalOverheadPct:       15.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByTile,
			OutputAggregation:        AggregationComposite,
		},
		{
			Strategy:                 StrategyFrameBasedRendering,
			Description:              "Process video frames or frame ranges independently",
			SupportedWorkloadTypes:   []string{"video_rendering", "video"},
			RequiresGPU:              true,
			RequiresCheckpointing:    true,
			TypicalTaskCount:         30,
			TypicalOverheadPct:       10.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByFrame,
			OutputAggregation:        AggregationComposite,
		},
		{
			Strategy:                 StrategyChunkBased,
			Description:              "Divide data into chunks for parallel processing",
			SupportedWorkloadTypes:   []string{"data_processing", "document_processing"},
			RequiresGPU:              false,
			RequiresCheckpointing:    false,
			TypicalTaskCount:         8,
			TypicalOverheadPct:       5.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByChunk,
			OutputAggregation:        AggregationConcat,
		},
		{
			Strategy:                 StrategyMonteCarlo,
			Description:              "Distribute independent Monte Carlo samples",
			SupportedWorkloadTypes:   []string{"monte_carlo", "ai_training"},
			RequiresGPU:              false,
			RequiresCheckpointing:    true,
			TypicalTaskCount:         32,
			TypicalOverheadPct:       2.0,
			RetrySafe:                true,
			Checkpointable:           true,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningBySample,
			OutputAggregation:        AggregationReduce,
		},
		{
			Strategy:                 StrategyMapReduce,
			Description:              "Map-reduce pattern for large-scale data processing",
			SupportedWorkloadTypes:   []string{"data_processing"},
			RequiresGPU:              false,
			RequiresCheckpointing:    false,
			TypicalTaskCount:         16,
			TypicalOverheadPct:       20.0,
			RetrySafe:                true,
			Checkpointable:           false,
			DeterministicAggregation: true,
			InputPartitioning:        PartitioningByChunk,
			OutputAggregation:        AggregationReduce,
		},
		{
			Strategy:                 StrategyModelParallel,
			Description:              "Split model across workers for distributed training",
			SupportedWorkloadTypes:   []string{"ai_training"},
			RequiresGPU:              true,
			RequiresCheckpointing:    true,
			TypicalTaskCount:         4,
			TypicalOverheadPct:       25.0,
			RetrySafe:                false,
			Checkpointable:           true,
			DeterministicAggregation: false,
			InputPartitioning:        PartitioningByChunk,
			OutputAggregation:        AggregationMerge,
		},
		{
			Strategy:                 StrategyPipelineParallel,
			Description:              "Pipeline stages across workers",
			SupportedWorkloadTypes:   []string{"ai_training", "video_rendering"},
			RequiresGPU:              true,
			RequiresCheckpointing:    true,
			TypicalTaskCount:         4,
			TypicalOverheadPct:       15.0,
			RetrySafe:                false,
			Checkpointable:           true,
			DeterministicAggregation: false,
			InputPartitioning:        PartitioningByChunk,
			OutputAggregation:        AggregationMerge,
		},
	}
}
