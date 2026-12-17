package desktop

// Common response types

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// Cluster status types

// ClusterStatusDTO represents the cluster status for the frontend
type ClusterStatusDTO struct {
	ClusterName       string  `json:"cluster_name"`
	CoordinatorState  string  `json:"coordinator_state"`
	OnlineWorkers     int     `json:"online_workers"`
	OfflineWorkers    int     `json:"offline_workers"`
	TotalSlots        int32   `json:"total_slots"`
	AvailableSlots    int32   `json:"available_slots"`
	ActiveJobs        int     `json:"active_jobs"`
	CompletedJobs     int     `json:"completed_jobs"`
	FailedJobs        int     `json:"failed_jobs"`
	Version           string  `json:"version"`
	UptimeSeconds     float64 `json:"uptime_seconds"`
	SecurityEnabled   bool    `json:"security_enabled"`
	HostWorkerRunning bool    `json:"host_worker_running"`
}

// Worker types

// WorkerDTO represents a worker for the frontend
type WorkerDTO struct {
	WorkerID               string                 `json:"worker_id"`
	Hostname               string                 `json:"hostname"`
	CPUCores               int                    `json:"cpu_cores"`
	MaxConcurrentTasks     int32                  `json:"max_concurrent_tasks"`
	Status                 string                 `json:"status"`
	LastHeartbeat          int64                  `json:"last_heartbeat"`
	AvailableSlots         int32                  `json:"available_slots"`
	ActiveTasks            int32                  `json:"active_tasks"`
	CPUUtilization         float64                `json:"cpu_utilization"`
	MemoryUtilization      float64                `json:"memory_utilization"`
	RegisteredAt           int64                  `json:"registered_at"`
	TotalMemoryBytes       int64                  `json:"total_memory_bytes"`
	AvailableMemoryBytes   int64                  `json:"available_memory_bytes"`
	TotalDiskBytes         int64                  `json:"total_disk_bytes"`
	AvailableDiskBytes     int64                  `json:"available_disk_bytes"`
	OS                     string                 `json:"os"`
	Arch                   string                 `json:"arch"`
	GPUs                   []GPUInfoDTO           `json:"gpus"`
	SupportedWorkloadTypes []string               `json:"supported_workload_types"`
	RuntimeCapabilities    []RuntimeCapabilityDTO `json:"runtime_capabilities"`
}

// GPUInfoDTO represents GPU information
type GPUInfoDTO struct {
	DeviceID          int     `json:"device_id"`
	Name              string  `json:"name"`
	VRAMMB            int64   `json:"vram_mb"`
	ComputeCapability string  `json:"compute_capability"`
	DriverVersion     string  `json:"driver_version"`
	CUDAVersion       string  `json:"cuda_version"`
	UtilizationPct    float64 `json:"utilization_pct"`
}

// RuntimeCapabilityDTO represents runtime capability information
type RuntimeCapabilityDTO struct {
	RuntimeID          string            `json:"runtime_id"`
	Version            string            `json:"version"`
	ExecutablePath     string            `json:"executable_path"`
	SupportedDevices   []string          `json:"supported_devices"`
	SupportedWorkloads []string          `json:"supported_workloads"`
	MinCPUCores        int               `json:"min_cpu_cores"`
	MinMemoryBytes     int64             `json:"min_memory_bytes"`
	MinDiskBytes       int64             `json:"min_disk_bytes"`
	GPURequired        bool              `json:"gpu_required"`
	MinGPUVRAMMB       int64             `json:"min_gpu_vram_mb"`
	Properties         map[string]string `json:"properties"`
}

// Job types

// JobDTO represents a job for the frontend
type JobDTO struct {
	JobID          string `json:"job_id"`
	JobType        string `json:"job_type"`
	Status         string `json:"status"`
	Priority       int    `json:"priority"`
	TotalTasks     int    `json:"total_tasks"`
	CompletedTasks int    `json:"completed_tasks"`
	FailedTasks    int    `json:"failed_tasks"`
	CreatedAt      int64  `json:"created_at"`
	CompletedAt    *int64 `json:"completed_at,omitempty"`
}

// Task types

// TaskDTO represents a task for the frontend
type TaskDTO struct {
	TaskID            string  `json:"task_id"`
	JobID             string  `json:"job_id"`
	WorkerID          string  `json:"worker_id,omitempty"`
	Status            string  `json:"status"`
	CreatedAt         int64   `json:"created_at"`
	StartedAt         *int64  `json:"started_at,omitempty"`
	CompletedAt       *int64  `json:"completed_at,omitempty"`
	Retries           int     `json:"retries"`
	Error             string  `json:"error,omitempty"`
	CPUUtilization    float64 `json:"cpu_utilization,omitempty"`
	MemoryUtilization float64 `json:"memory_utilization,omitempty"`
}

// Adapter types

// AdapterDTO represents an adapter for the frontend
type AdapterDTO struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Version                string   `json:"version"`
	Description            string   `json:"description"`
	Publisher              string   `json:"publisher"`
	Enabled                bool     `json:"enabled"`
	SupportsDiscovery      bool     `json:"supports_discovery"`
	SupportsAggregation    bool     `json:"supports_aggregation"`
	SupportsCheckpointing  bool     `json:"supports_checkpointing"`
	SupportedWorkloadTypes []string `json:"supported_workload_types"`
	RequiredCapabilities   []string `json:"required_capabilities"`
	RegisteredAt           int64    `json:"registered_at"`
	Trusted                bool     `json:"trusted"`
	Permissions            []string `json:"permissions"`
}

// Security types

// SecurityTLSConfigDTO represents TLS configuration status
type SecurityTLSConfigDTO struct {
	Enabled bool `json:"enabled"`
	MTLS    bool `json:"mtls"`
	DevMode bool `json:"dev_mode"`
}

// SecurityWorkerInfoDTO represents worker security information
type SecurityWorkerInfoDTO struct {
	WorkerID     string `json:"worker_id"`
	Status       string `json:"status"`
	CertVerified bool   `json:"cert_verified"`
}

// SecurityAdapterInfoDTO represents adapter security information
type SecurityAdapterInfoDTO struct {
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Trusted     bool     `json:"trusted"`
	Permissions []string `json:"permissions"`
}

// SecurityStatusDTO represents the security status for the frontend
type SecurityStatusDTO struct {
	TLS          SecurityTLSConfigDTO     `json:"tls"`
	Workers      []SecurityWorkerInfoDTO  `json:"workers"`
	Adapters     []SecurityAdapterInfoDTO `json:"adapters"`
	AuditEnabled bool                     `json:"audit_enabled"`
}

// Audit event types

// AuditEventDTO represents an audit event for the frontend
type AuditEventDTO struct {
	Timestamp int64  `json:"timestamp"`
	Level     string `json:"level"`
	Component string `json:"component"`
	Action    string `json:"action"`
	Actor     string `json:"actor"`
	Target    string `json:"target"`
	Result    string `json:"result"`
	Details   string `json:"details,omitempty"`
}

// Activity event types

// ActivityEventDTO represents an activity event for the frontend
type ActivityEventDTO struct {
	Timestamp int64             `json:"timestamp"`
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Coordinator discovery types

// DiscoveredCoordinatorDTO represents a discovered coordinator for the frontend
type DiscoveredCoordinatorDTO struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Address  string            `json:"address"`
	Port     int               `json:"port"`
	Metadata map[string]string `json:"metadata"`
	LastSeen string            `json:"last_seen"`
}

// Discovery types

// DiscoveredProcessDTO represents a discovered process for the frontend
type DiscoveredProcessDTO struct {
	PID           int32   `json:"pid"`
	Name          string  `json:"name"`
	ExePath       string  `json:"exe_path"`
	CmdLine       string  `json:"cmd_line"`
	PPID          int32   `json:"ppid"`
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	CreateTime    int64   `json:"create_time"`
	Status        string  `json:"status"`
	Username      string  `json:"username"`
	Priority      int32   `json:"priority"`
	NumThreads    int32   `json:"num_threads"`
}

// AdapterMatchDTO represents an adapter match for the frontend
type AdapterMatchDTO struct {
	AdapterID       string   `json:"adapter_id"`
	AdapterName     string   `json:"adapter_name"`
	AdapterVersion  string   `json:"adapter_version"`
	Trusted         bool     `json:"trusted"`
	Compatible      bool     `json:"compatible"`
	RequiredCaps    []string `json:"required_caps"`
	AvailableCaps   []string `json:"available_caps"`
	MatchConfidence float64  `json:"match_confidence"`
	MatchReason     string   `json:"match_reason"`
}

// WorkloadPotential type
type WorkloadPotential string

const (
	PotentialNotSupported WorkloadPotential = "not_supported"
	PotentialPotential    WorkloadPotential = "potential"
	PotentialReady        WorkloadPotential = "ready"
	PotentialActive       WorkloadPotential = "active"
	PotentialUnknown      WorkloadPotential = "unknown"
)

// ResourceEstimateDTO represents resource estimates for a workload
type ResourceEstimateDTO struct {
	EstimatedCPUPercent  float64 `json:"estimated_cpu_percent"`
	EstimatedMemoryMB    int64   `json:"estimated_memory_mb"`
	EstimatedGPUMemoryMB int64   `json:"estimated_gpu_memory_mb"`
	EstimatedDiskMB      int64   `json:"estimated_disk_mb"`
	EstimatedNetworkMBps float64 `json:"estimated_network_mbps"`
	EstimatedDurationSec int64   `json:"estimated_duration_sec"`
	Parallelizability    float64 `json:"parallelizability"`
	Checkpointable       bool    `json:"checkpointable"`
	PreferredWorkerCount int     `json:"preferred_worker_count"`
}

// OffloadBenefitsDTO represents the benefits of offloading
type OffloadBenefitsDTO struct {
	EstimatedSpeedup      float64 `json:"estimated_speedup"`
	EstimatedTimeSavedSec int64   `json:"estimated_time_saved_sec"`
	LocalResourceFreed    string  `json:"local_resource_freed"`
	CostEstimate          float64 `json:"cost_estimate"`
	Confidence            float64 `json:"confidence"`
}

// WorkloadAssessmentDTO represents a workload assessment
type WorkloadAssessmentDTO struct {
	ApplicationID       string              `json:"application_id"`
	ApplicationName     string              `json:"application_name"`
	Category            string              `json:"category"`
	WorkloadPotential   WorkloadPotential   `json:"workload_potential"`
	Confidence          float64             `json:"confidence"`
	RecommendedAdapters []AdapterInfoDTO    `json:"recommended_adapters"`
	ResourceEstimate    ResourceEstimateDTO `json:"resource_estimate,omitempty"`
	OffloadBenefits     OffloadBenefitsDTO  `json:"offload_benefits,omitempty"`
	Constraints         []string            `json:"constraints"`
	AssessedAt          string              `json:"assessed_at"`
}

// AdapterInfoDTO represents adapter info for recommendations
type AdapterInfoDTO struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Version                string   `json:"version"`
	Description            string   `json:"description"`
	Publisher              string   `json:"publisher"`
	Enabled                bool     `json:"enabled"`
	SupportsDiscovery      bool     `json:"supports_discovery"`
	SupportsAggregation    bool     `json:"supports_aggregation"`
	SupportsCheckpointing  bool     `json:"supports_checkpointing"`
	SupportedWorkloadTypes []string `json:"supported_workload_types"`
	RequiredCapabilities   []string `json:"required_capabilities"`
	Trusted                bool     `json:"trusted"`
}

// DiscoveredApplicationDTO represents a discovered application for the frontend
type DiscoveredApplicationDTO struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	DisplayName        string                 `json:"display_name"`
	Category           string                 `json:"category"`
	ExecutablePath     string                 `json:"executable_path"`
	CategoryLabel      string                 `json:"category_label"`
	WorkloadPotential  WorkloadPotential      `json:"workload_potential"`
	AdapterMatch       AdapterMatchDTO        `json:"adapter_match,omitempty"`
	ProcessCount       int                    `json:"process_count"`
	CPUPercent         float64                `json:"cpu_percent"`
	MemoryPercent      float64                `json:"memory_percent"`
	LastSeen           string                 `json:"last_seen"`
	Assessment         WorkloadAssessmentDTO  `json:"assessment,omitempty"`
	Processes          []DiscoveredProcessDTO `json:"processes,omitempty"`
	CompatibleAdapters []AdapterInfoDTO       `json:"compatible_adapters,omitempty"`
}

// DiscoveryConfigDTO represents the discovery service configuration
type DiscoveryConfigDTO struct {
	RefreshInterval    string   `json:"refresh_interval"`
	EnabledCategories  []string `json:"enabled_categories"`
	MinCPUPercent      float64  `json:"min_cpu_percent"`
	MinMemoryPercent   float64  `json:"min_memory_percent"`
	IncludeSystemProcs bool     `json:"include_system_procs"`
	EnableAdapterMatch bool     `json:"enable_adapter_match"`
}

// DiscoveryStatusDTO represents the discovery service status
type DiscoveryStatusDTO struct {
	Started          bool               `json:"started"`
	StartedAt        string             `json:"started_at,omitempty"`
	Uptime           string             `json:"uptime"`
	Config           DiscoveryConfigDTO `json:"config"`
	ProcessDiscovery struct {
		ProcessCount int    `json:"process_count"`
		AppCount     int    `json:"app_count"`
		LastScan     string `json:"last_scan"`
		ScanCount    int64  `json:"scan_count"`
	} `json:"process_discovery"`
	AppRegistry struct {
		TotalApplications   int            `json:"total_applications"`
		ByCategory          map[string]int `json:"by_category"`
		WithAdapters        int            `json:"with_adapters"`
		TotalProcessRecords int            `json:"total_process_records"`
		LastScan            string         `json:"last_scan,omitempty"`
	} `json:"app_registry"`
	WorkloadIntelligence struct {
		TotalAssessments int `json:"total_assessments"`
		ReadyToOffload   int `json:"ready_to_offload"`
		PotentialOffload int `json:"potential_offload"`
	} `json:"workload_intelligence"`
}

// OffloadRecommendationDTO represents an offloading recommendation
type OffloadRecommendationDTO struct {
	ApplicationID       string              `json:"application_id"`
	ApplicationName     string              `json:"application_name"`
	Category            string              `json:"category"`
	WorkloadPotential   WorkloadPotential   `json:"workload_potential"`
	Confidence          float64             `json:"confidence"`
	RecommendedAdapters []AdapterInfoDTO    `json:"recommended_adapters"`
	ResourceEstimate    ResourceEstimateDTO `json:"resource_estimate,omitempty"`
	OffloadBenefits     OffloadBenefitsDTO  `json:"offload_benefits,omitempty"`
	Constraints         []string            `json:"constraints"`
	AssessedAt          string              `json:"assessed_at"`
}

// Config types

// AppSettingsDTO represents the application settings
type AppSettingsDTO struct {
	Theme                string `json:"theme"`
	StartMinimized       bool   `json:"start_minimized"`
	AutoStart            bool   `json:"auto_start"`
	CloseToTray          bool   `json:"close_to_tray"`
	Notifications        bool   `json:"notifications"`
	CheckUpdates         bool   `json:"check_updates"`
	UpdateChannel        string `json:"update_channel"`
	HostWorkerEnabled    bool   `json:"host_worker_enabled"`
	HostWorkerSlots      int    `json:"host_worker_slots"`
	HostWorkerTaskTypes  string `json:"host_worker_task_types"`
	HostWorkerCpuPercent int    `json:"host_worker_cpu_percent"`
	RequireMTLS          bool   `json:"require_mtls"`
	InsecureDevMode      bool   `json:"insecure_dev_mode"`
}

// AppConfigDTO represents the application config
type AppConfigDTO struct {
	DataDir string `json:"data_dir"`
}

// Version info

// VersionInfoDTO represents version information
type VersionInfoDTO struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
}

// SubmitJobRequest represents a job submission request
type SubmitJobRequest struct {
	JobType       string          `json:"job_type"`
	Config        SubmitJobConfig `json:"config"`
	TaskBatchSize int             `json:"task_batch_size"`
}

// ExecutionConstraintsDTO represents execution constraints for a job
type ExecutionConstraintsDTO struct {
	MaxCPUCores    float64  `json:"max_cpu_cores,omitempty"`
	MaxMemoryMB    int64    `json:"max_memory_mb,omitempty"`
	MaxDiskMB      int64    `json:"max_disk_mb,omitempty"`
	MaxGPUCount    int      `json:"max_gpu_count,omitempty"`
	RequiredOS     string   `json:"required_os,omitempty"`
	RequiredArch   string   `json:"required_arch,omitempty"`
	AllowedWorkers []string `json:"allowed_workers,omitempty"`
	RequiredTags   []string `json:"required_tags,omitempty"`
}

// SubmitJobConfig represents the job configuration
type SubmitJobConfig struct {
	Priority             int                      `json:"priority,omitempty"`
	ShareWeight          int                      `json:"share_weight,omitempty"`
	ExecutionConstraints *ExecutionConstraintsDTO `json:"execution_constraints,omitempty"`
	Metadata             map[string]string        `json:"metadata,omitempty"`
	AdditionalConfig     map[string]any           `json:"additional_config,omitempty"`
}

// InputAssetReference represents a staged input asset reference for workload submission
type InputAssetReference struct {
	AssetID     string `json:"asset_id"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
	OriginalName string `json:"original_name"`
	Name        string `json:"name,omitempty"`
}

// SubmitWorkloadRequest represents a workload submission request through the adapter runtime
type SubmitWorkloadRequest struct {
	WorkloadID           string                   `json:"workload_id,omitempty"`
	AdapterID            string                   `json:"adapter_id,omitempty"`
	WorkloadType         string                   `json:"workload_type"`
	Priority             int                      `json:"priority,omitempty"`
	ShareWeight          int                      `json:"share_weight,omitempty"`
	Config               map[string]any           `json:"config,omitempty"`
	ExecutionConstraints *ExecutionConstraintsDTO `json:"execution_constraints,omitempty"`
	Metadata             map[string]string        `json:"metadata,omitempty"`
	InputAssets          []InputAssetReference    `json:"input_assets,omitempty"`
	OwnerID              string                   `json:"owner_id,omitempty"`
}

// SubmitJobResponse represents a job submission response
type SubmitJobResponse struct {
	JobID string `json:"job_id"`
	Error string `json:"error,omitempty"`
}

// Generic response types

// StringResponse represents a simple string response
type StringResponse struct {
	Value string `json:"value"`
	Error string `json:"error,omitempty"`
}

// M17: Workload Compatibility & Offloading Intelligence DTOs

// CompatibilityOutcomeDTO represents the compatibility outcome
type CompatibilityOutcomeDTO string

const (
	OutcomeApplicationNotRecognized        CompatibilityOutcomeDTO = "application_not_recognized"
	OutcomeAdapterUnavailable              CompatibilityOutcomeDTO = "adapter_unavailable"
	OutcomeWorkloadUnsupported             CompatibilityOutcomeDTO = "workload_unsupported"
	OutcomeVersionIncompatible             CompatibilityOutcomeDTO = "version_incompatible"
	OutcomeMissingCapability               CompatibilityOutcomeDTO = "missing_capability"
	OutcomeResourceConstrained             CompatibilityOutcomeDTO = "resource_constrained"
	OutcomeSecurityRestricted              CompatibilityOutcomeDTO = "security_restricted"
	OutcomeNotPartitionable                CompatibilityOutcomeDTO = "not_partitionable"
	OutcomePartitionableNotRetrySafe       CompatibilityOutcomeDTO = "partitionable_not_retry_safe"
	OutcomeCompatibleNotBeneficial         CompatibilityOutcomeDTO = "compatible_not_beneficial"
	OutcomeCompatiblePotentiallyBeneficial CompatibilityOutcomeDTO = "compatible_potentially_beneficial"
	OutcomeCompatibleAndBeneficial         CompatibilityOutcomeDTO = "compatible_and_beneficial"
	OutcomeCompatibleExecutionReady        CompatibilityOutcomeDTO = "compatible_execution_ready"
)

// RequirementValidationDTO represents a single requirement check
type RequirementValidationDTO struct {
	Requirement string `json:"requirement"`
	Category    string `json:"category"`
	Satisfied   bool   `json:"satisfied"`
	Required    string `json:"required"`
	Available   string `json:"available"`
	Details     string `json:"details"`
	Severity    string `json:"severity"`
}

// DecompositionStrategyDTO represents a decomposition strategy
type DecompositionStrategyDTO string

const (
	StrategyBatchProcessing     DecompositionStrategyDTO = "batch_processing"
	StrategyDataParallel        DecompositionStrategyDTO = "data_parallel"
	StrategyTileBasedRendering  DecompositionStrategyDTO = "tile_based_rendering"
	StrategyFrameBasedRendering DecompositionStrategyDTO = "frame_based_rendering"
	StrategyChunkBased          DecompositionStrategyDTO = "chunk_based"
	StrategyMonteCarlo          DecompositionStrategyDTO = "monte_carlo"
	StrategyMapReduce           DecompositionStrategyDTO = "map_reduce"
	StrategyPipeline            DecompositionStrategyDTO = "pipeline"
	StrategyModelParallel       DecompositionStrategyDTO = "model_parallel"
	StrategyPipelineParallel    DecompositionStrategyDTO = "pipeline_parallel"
)

// PartitioningSchemeDTO represents how input data is partitioned
type PartitioningSchemeDTO string

const (
	PartitioningNone     PartitioningSchemeDTO = "none"
	PartitioningByFile   PartitioningSchemeDTO = "by_file"
	PartitioningByChunk  PartitioningSchemeDTO = "by_chunk"
	PartitioningByRow    PartitioningSchemeDTO = "by_row"
	PartitioningByTile   PartitioningSchemeDTO = "by_tile"
	PartitioningByFrame  PartitioningSchemeDTO = "by_frame"
	PartitioningBySample PartitioningSchemeDTO = "by_sample"
	PartitioningCustom   PartitioningSchemeDTO = "custom"
)

// AggregationSchemeDTO represents how results are aggregated
type AggregationSchemeDTO string

const (
	AggregationNone      AggregationSchemeDTO = "none"
	AggregationMerge     AggregationSchemeDTO = "merge"
	AggregationReduce    AggregationSchemeDTO = "reduce"
	AggregationConcat    AggregationSchemeDTO = "concat"
	AggregationComposite AggregationSchemeDTO = "composite"
	AggregationCustom    AggregationSchemeDTO = "custom"
)

// PartitioningDetailsDTO provides details about input partitioning
type PartitioningDetailsDTO struct {
	Scheme              PartitioningSchemeDTO `json:"scheme"`
	PartitionCount      int                   `json:"partition_count"`
	PartitionSizeBytes  int64                 `json:"partition_size_bytes"`
	PartitionOverheadMs float64               `json:"partition_overhead_ms"`
	Dependencies        []string              `json:"dependencies"`
	RequiresShuffle     bool                  `json:"requires_shuffle"`
}

// AggregationDetailsDTO provides details about output aggregation
type AggregationDetailsDTO struct {
	Scheme              AggregationSchemeDTO `json:"scheme"`
	AggregationTimeMs   float64              `json:"aggregation_time_ms"`
	IntermediateSizeMB  int64                `json:"intermediate_size_mb"`
	FinalOutputSizeMB   int64                `json:"final_output_size_mb"`
	RequiresCoordinator bool                 `json:"requires_coordinator"`
}

// DecompositionTaskDTO represents a single decomposed task
type DecompositionTaskDTO struct {
	TaskID               string                  `json:"task_id"`
	InputPartition       PartitionInfoDTO        `json:"input_partition"`
	OutputExpectation    OutputInfoDTO           `json:"output_expectation"`
	RequiredResources    ResourceRequirementsDTO `json:"required_resources"`
	Dependencies         []string                `json:"dependencies"`
	Retryable            bool                    `json:"retryable"`
	Checkpointable       bool                    `json:"checkpointable"`
	EstimatedDurationSec int64                   `json:"estimated_duration_sec"`
	Priority             int                     `json:"priority"`
}

// PartitionInfoDTO describes a single input partition
type PartitionInfoDTO struct {
	PartitionID     string                `json:"partition_id"`
	Scheme          PartitioningSchemeDTO `json:"scheme"`
	StartOffset     int64                 `json:"start_offset"`
	EndOffset       int64                 `json:"end_offset"`
	SizeBytes       int64                 `json:"size_bytes"`
	Metadata        map[string]string     `json:"metadata"`
	RequiresShuffle bool                  `json:"requires_shuffle"`
}

// OutputInfoDTO describes expected output for a task
type OutputInfoDTO struct {
	PartitionID    string               `json:"partition_id"`
	Scheme         AggregationSchemeDTO `json:"scheme"`
	ExpectedSizeMB int64                `json:"expected_size_mb"`
	Format         string               `json:"format"`
	RequiresMerge  bool                 `json:"requires_merge"`
}

// DecompositionPlanDTO describes how a workload can be decomposed
type DecompositionPlanDTO struct {
	Supported                bool                       `json:"supported"`
	Strategies               []DecompositionStrategyDTO `json:"strategies"`
	SelectedStrategy         DecompositionStrategyDTO   `json:"selected_strategy"`
	TaskCount                int                        `json:"task_count"`
	IndependenceLevel        float64                    `json:"independence_level"`
	InputPartitioning        PartitioningSchemeDTO      `json:"input_partitioning"`
	OutputAggregation        AggregationSchemeDTO       `json:"output_aggregation"`
	RetrySafe                bool                       `json:"retry_safe"`
	Checkpointable           bool                       `json:"checkpointable"`
	DeterministicAggregation bool                       `json:"deterministic_aggregation"`
	EstimatedOverhead        float64                    `json:"estimated_overhead"`
	EstimatedTaskCount       int                        `json:"estimated_task_count"`
	Tasks                    []DecompositionTaskDTO     `json:"tasks"`
	InputPartitioningDetails PartitioningDetailsDTO     `json:"input_partitioning_details"`
	OutputAggregationDetails AggregationDetailsDTO      `json:"output_aggregation_details"`
	Constraints              []string                   `json:"constraints"`
	Assumptions              []string                   `json:"assumptions"`
	GeneratedAt              string                     `json:"generated_at"`
}

// WorkloadCompatibilityDTO represents the result of compatibility evaluation
type WorkloadCompatibilityDTO struct {
	ApplicationID         string                     `json:"application_id"`
	ApplicationName       string                     `json:"application_name"`
	AdapterID             string                     `json:"adapter_id"`
	AdapterName           string                     `json:"adapter_name"`
	WorkloadType          string                     `json:"workload_type"`
	Outcome               CompatibilityOutcomeDTO    `json:"outcome"`
	RequirementChecks     []RequirementValidationDTO `json:"requirement_checks"`
	Decomposition         *DecompositionPlanDTO      `json:"decomposition,omitempty"`
	ResourceCompatibility ResourceCompatibilityDTO   `json:"resource_compatibility"`
	SecurityCompatibility SecurityCompatibilityDTO   `json:"security_compatibility"`
	VersionCompatibility  VersionCompatibilityDTO    `json:"version_compatibility"`
	RuntimeCompatibility  RuntimeCompatibilityDTO    `json:"runtime_compatibility"`
	OverallConfidence     float64                    `json:"overall_confidence"`
	AssessedAt            string                     `json:"assessed_at"`
	Constraints           []string                   `json:"constraints"`
	Recommendations       []string                   `json:"recommendations"`
}

// ResourceCompatibilityDTO represents resource compatibility check results
type ResourceCompatibilityDTO struct {
	Compatible     bool                     `json:"compatible"`
	WorkerMatches  []WorkerResourceMatchDTO `json:"worker_matches"`
	TotalAvailable ResourceRequirementsDTO  `json:"total_available"`
	Required       ResourceRequirementsDTO  `json:"required"`
	Shortfall      ResourceRequirementsDTO  `json:"shortfall"`
	UtilizationPct float64                  `json:"utilization_pct"`
	Bottleneck     string                   `json:"bottleneck"`
}

// WorkerResourceMatchDTO represents a worker's resource match
type WorkerResourceMatchDTO struct {
	WorkerID         string                  `json:"worker_id"`
	Hostname         string                  `json:"hostname"`
	Available        ResourceRequirementsDTO `json:"available"`
	Matched          bool                    `json:"matched"`
	UtilizationPct   float64                 `json:"utilization_pct"`
	MissingResources []string                `json:"missing_resources"`
	GPUAvailable     bool                    `json:"gpu_available"`
}

// ResourceRequirementsDTO describes resource needs
type ResourceRequirementsDTO struct {
	CPUCores             float64  `json:"cpu_cores"`
	MemoryBytes          int64    `json:"memory_bytes"`
	DiskBytes            int64    `json:"disk_bytes"`
	GPUCount             int      `json:"gpu_count"`
	PreferredCPUCores    float64  `json:"preferred_cpu_cores"`
	PreferredMemoryBytes int64    `json:"preferred_memory_bytes"`
	PreferredDiskBytes   int64    `json:"preferred_disk_bytes"`
	OS                   string   `json:"os"`
	Arch                 string   `json:"arch"`
	Tags                 []string `json:"tags"`
}

// SecurityCompatibilityDTO represents security compatibility check results
type SecurityCompatibilityDTO struct {
	Compatible       bool     `json:"compatible"`
	RequiredTrust    string   `json:"required_trust"`
	AdapterTrust     string   `json:"adapter_trust"`
	PermissionGaps   []string `json:"permission_gaps"`
	PolicyViolations []string `json:"policy_violations"`
	IsolationGap     bool     `json:"isolation_gap"`
	Details          []string `json:"details"`
}

// VersionCompatibilityDTO represents version compatibility check results
type VersionCompatibilityDTO struct {
	Compatible     bool   `json:"compatible"`
	ApplicationVer string `json:"application_ver"`
	AdapterVer     string `json:"adapter_ver"`
	MinAdapterVer  string `json:"min_adapter_ver"`
	MaxAdapterVer  string `json:"max_adapter_ver"`
	Details        string `json:"details"`
}

// RuntimeCompatibilityDTO represents runtime compatibility check results
type RuntimeCompatibilityDTO struct {
	Compatible       bool     `json:"compatible"`
	ApplicationOS    string   `json:"application_os"`
	WorkerOS         []string `json:"worker_os"`
	ApplicationArch  string   `json:"application_arch"`
	WorkerArch       []string `json:"worker_arch"`
	RuntimeVersion   string   `json:"runtime_version"`
	RequiredRuntime  string   `json:"required_runtime"`
	MissingRuntimes  []string `json:"missing_runtimes"`
	ContainerSupport bool     `json:"container_support"`
	Details          []string `json:"details"`
}

// EstimateSourceDTO represents the provenance of an estimate
type EstimateSourceDTO string

const (
	SourceMeasured        EstimateSourceDTO = "measured"
	SourceHistorical      EstimateSourceDTO = "historical"
	SourceAdapterProvided EstimateSourceDTO = "adapter_provided"
	SourceHeuristic       EstimateSourceDTO = "heuristic"
	SourceUnknown         EstimateSourceDTO = "unknown"
)

// UncertaintyDTO represents the uncertainty bounds of an estimate
type UncertaintyDTO struct {
	LowerBound   float64                `json:"lower_bound"`
	UpperBound   float64                `json:"upper_bound"`
	Confidence   float64                `json:"confidence"`
	Distribution string                 `json:"distribution"`
	Factors      []UncertaintyFactorDTO `json:"factors"`
}

// UncertaintyFactorDTO represents a source of uncertainty
type UncertaintyFactorDTO struct {
	Name        string  `json:"name"`
	Impact      float64 `json:"impact"`
	Description string  `json:"description"`
}

// ConfidenceFactorDTO represents a factor contributing to overall confidence
type ConfidenceFactorDTO struct {
	Name        string  `json:"name"`
	Value       float64 `json:"value"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}

// OffloadBenefitEstimateDTO represents a comprehensive offloading benefit estimate
type OffloadBenefitEstimateDTO struct {
	ApplicationID   string `json:"application_id"`
	ApplicationName string `json:"application_name"`
	WorkloadType    string `json:"workload_type"`

	LocalExecutionTimeSec     float64           `json:"local_execution_time_sec"`
	LocalExecutionUncertainty UncertaintyDTO    `json:"local_execution_uncertainty"`
	LocalExecutionSource      EstimateSourceDTO `json:"local_execution_source"`

	DistributedExecutionTimeSec float64           `json:"distributed_execution_time_sec"`
	DistributedUncertainty      UncertaintyDTO    `json:"distributed_uncertainty"`
	DistributedSource           EstimateSourceDTO `json:"distributed_source"`

	EstimatedSpeedup      float64        `json:"estimated_speedup"`
	SpeedupUncertainty    UncertaintyDTO `json:"speedup_uncertainty"`
	EstimatedTimeSavedSec float64        `json:"estimated_time_saved_sec"`
	TimeSavedUncertainty  UncertaintyDTO `json:"time_saved_uncertainty"`

	CommunicationOverheadSec float64        `json:"communication_overhead_sec"`
	SchedulingOverheadSec    float64        `json:"scheduling_overhead_sec"`
	SerializationOverheadSec float64        `json:"serialization_overhead_sec"`
	TotalOverheadSec         float64        `json:"total_overhead_sec"`
	OverheadUncertainty      UncertaintyDTO `json:"overhead_uncertainty"`

	BreakEvenTaskCount  int     `json:"break_even_task_count"`
	BreakEvenDataSizeMB float64 `json:"break_even_data_size_mb"`
	BreakEvenConfidence float64 `json:"break_even_confidence"`

	LocalCPUFreedPercent    float64 `json:"local_cpu_freed_percent"`
	LocalMemoryFreedPercent float64 `json:"local_memory_freed_percent"`
	LocalGPUFreedPercent    float64 `json:"local_gpu_freed_percent"`

	EstimatedCostUSD float64        `json:"estimated_cost_usd"`
	CostUncertainty  UncertaintyDTO `json:"cost_uncertainty"`

	OverallConfidence float64               `json:"overall_confidence"`
	ConfidenceFactors []ConfidenceFactorDTO `json:"confidence_factors"`
	GeneratedAt       string                `json:"generated_at"`
	ValidUntil        string                `json:"valid_until"`
	EstimatorVersion  string                `json:"estimator_version"`

	BenefitClassification string `json:"benefit_classification"`
}

// ClusterCapacityDTO represents the total cluster capacity
type ClusterCapacityDTO struct {
	TotalWorkers         int            `json:"total_workers"`
	OnlineWorkers        int            `json:"online_workers"`
	TotalCPUCores        int            `json:"total_cpu_cores"`
	AvailableCPUCores    float64        `json:"available_cpu_cores"`
	TotalMemoryMB        int64          `json:"total_memory_mb"`
	AvailableMemoryMB    int64          `json:"available_memory_mb"`
	TotalDiskMB          int64          `json:"total_disk_mb"`
	AvailableDiskMB      int64          `json:"available_disk_mb"`
	TotalGPUs            int            `json:"total_gpus"`
	TotalGPUVRAMMB       int64          `json:"total_gpu_vram_mb"`
	AvailableGPUVRAMMB   int64          `json:"available_gpu_vram_mb"`
	TotalSlots           int            `json:"total_slots"`
	AvailableSlots       int            `json:"available_slots"`
	WorkloadTypeCapacity map[string]int `json:"workload_type_capacity"`
	ByOS                 map[string]int `json:"by_os"`
	ByArch               map[string]int `json:"by_arch"`
	LastUpdated          string         `json:"last_updated"`
}

// WorkerCapabilitiesDTO represents the capabilities of a worker
type WorkerCapabilitiesDTO struct {
	WorkerID               string       `json:"worker_id"`
	Hostname               string       `json:"hostname"`
	CPUCores               int          `json:"cpu_cores"`
	AvailableCPU           float64      `json:"available_cpu"`
	TotalMemoryMB          int64        `json:"total_memory_mb"`
	AvailableMemoryMB      int64        `json:"available_memory_mb"`
	TotalDiskMB            int64        `json:"total_disk_mb"`
	AvailableDiskMB        int64        `json:"available_disk_mb"`
	GPUInfo                []GPUInfoDTO `json:"gpu_info"`
	OS                     string       `json:"os"`
	Arch                   string       `json:"arch"`
	MaxConcurrentTasks     int          `json:"max_concurrent_tasks"`
	AvailableSlots         int          `json:"available_slots"`
	CurrentLoad            float64      `json:"current_load"`
	SupportedWorkloadTypes []string     `json:"supported_workload_types"`
	LastUpdated            string       `json:"last_updated"`
}

// DecompositionPlanDTO alias for frontend
type WorkloadDecompositionDTO = DecompositionPlanDTO

// BoolResponse represents a boolean response
type BoolResponse struct {
	Value bool   `json:"value"`
	Error string `json:"error,omitempty"`
}

// NotificationActionDTO represents a notification action
type NotificationActionDTO struct {
	Label   string `json:"label"`
	Handler string `json:"handler,omitempty"`
}

// NotificationDTO represents a notification
type NotificationDTO struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Timestamp int64                  `json:"timestamp"`
	Read      bool                   `json:"read"`
	Action    *NotificationActionDTO `json:"action,omitempty"`
}
