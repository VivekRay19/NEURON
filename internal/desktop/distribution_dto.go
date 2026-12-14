package desktop

// M18: System-wide distribution DTOs

// Distribution mode constants shared with the frontend.
const (
	ModeManualDTO    = "manual"
	ModeAutomaticDTO = "automatic"
	ModeHybridDTO    = "hybrid"
)

// ResourceAllocationDTO represents resource limits for an application.
type ResourceAllocationDTO struct {
	CPUPercent         int   `json:"cpu_percent"`
	MemoryMB           int64 `json:"memory_mb"`
	DiskMB             int64 `json:"disk_mb"`
	GPUCount           int   `json:"gpu_count"`
	MaxConcurrentTasks int   `json:"max_concurrent_tasks"`
}

// NetworkConstraintsDTO represents network limits for an application.
type NetworkConstraintsDTO struct {
	MaxLatencyMs      int      `json:"max_latency_ms"`
	MinBandwidthMBps  float64  `json:"min_bandwidth_mbps"`
	AllowedWorkerIDs  []string `json:"allowed_worker_ids"`
	ExcludedWorkerIDs []string `json:"excluded_worker_ids"`
}

// DistributionPolicyDTO is the per-application distribution policy shown in
// the Distribution Control Centre.
type DistributionPolicyDTO struct {
	ApplicationID              string                `json:"application_id"`
	Mode                       string                `json:"mode"`
	Enabled                    bool                  `json:"enabled"`
	RequireApproval            bool                  `json:"require_approval"`
	AllowedWorkloadTypes       []string              `json:"allowed_workload_types"`
	ApprovedAdapterIDs         []string              `json:"approved_adapter_ids"`
	MinCompatibilityConfidence float64               `json:"min_compatibility_confidence"`
	MinBenefitThreshold        float64               `json:"min_benefit_threshold"`
	MaxResourceAllocation      ResourceAllocationDTO `json:"max_resource_allocation"`
	NetworkConstraints         NetworkConstraintsDTO `json:"network_constraints"`
	LocalExecutionPreference   bool                  `json:"local_execution_preference"`
	Priority                   int                   `json:"priority"`
	CreatedAt                  string                `json:"created_at"`
	UpdatedAt                  string                `json:"updated_at"`
}

// ResourceCheckResultDTO reports the resource portion of a distribution decision.
type ResourceCheckResultDTO struct {
	Passed         bool                    `json:"passed"`
	Available      ResourceAllocationDTO   `json:"available"`
	Required       ResourceAllocationDTO   `json:"required"`
	HostProtection HostProtectionStatusDTO `json:"host_protection"`
}

// NetworkCheckResultDTO reports the network portion of a distribution decision.
type NetworkCheckResultDTO struct {
	Passed              bool    `json:"passed"`
	EstimatedTransferMB float64 `json:"estimated_transfer_mb"`
	EstimatedLatencyMs  int     `json:"estimated_latency_ms"`
	TransferCostScore   float64 `json:"transfer_cost_score"`
}

// DistributionDecisionDTO is the result of evaluating an application's policy.
type DistributionDecisionDTO struct {
	ApplicationID    string                     `json:"application_id"`
	Allowed          bool                       `json:"allowed"`
	EffectiveMode    string                     `json:"effective_mode"`
	PolicyApplied    *DistributionPolicyDTO     `json:"policy_applied,omitempty"`
	CompatResult     *WorkloadCompatibilityDTO  `json:"compat_result,omitempty"`
	BenefitEstimate  *OffloadBenefitEstimateDTO `json:"benefit_estimate,omitempty"`
	ResourceCheck    ResourceCheckResultDTO     `json:"resource_check"`
	NetworkCheck     NetworkCheckResultDTO      `json:"network_check"`
	RequiresApproval bool                       `json:"requires_approval"`
	Explanation      string                     `json:"explanation"`
	Constraints      []string                   `json:"constraints"`
	EvaluatedAt      string                     `json:"evaluated_at"`
}

// HostProtectionStatusDTO is the live host-protection status.
type HostProtectionStatusDTO struct {
	CPUPressure    bool    `json:"cpu_pressure"`
	MemoryPressure bool    `json:"memory_pressure"`
	GPUPressure    bool    `json:"gpu_pressure"`
	ForegroundApp  string  `json:"foreground_app"`
	ThrottleLevel  float64 `json:"throttle_level"`
}

// HostResourceProtectionDTO combines host-protection settings with live status.
type HostResourceProtectionDTO struct {
	ReservedCPUPercent         int                     `json:"reserved_cpu_percent"`
	ReservedMemoryMB           int64                   `json:"reserved_memory_mb"`
	ReservedGPUMB              int64                   `json:"reserved_gpu_mb"`
	MaxBackgroundCPUPercent    float64                 `json:"max_background_cpu_percent"`
	MaxBackgroundMemoryPercent float64                 `json:"max_background_memory_percent"`
	CurrentStatus              HostProtectionStatusDTO `json:"current_status"`
	CurrentCPUPercent          float64                 `json:"current_cpu_percent"`
	CurrentMemoryPercent       float64                 `json:"current_memory_percent"`
	CurrentGPUPercent          float64                 `json:"current_gpu_percent"`
	TotalMemoryMB              int64                   `json:"total_memory_mb"`
	NumCPU                     int                     `json:"num_cpu"`
}

// NetworkHealthDTO describes connectivity to one worker.
type NetworkHealthDTO struct {
	WorkerID         string  `json:"worker_id"`
	LatencyMs        float64 `json:"latency_ms"`
	BandwidthMBps    float64 `json:"bandwidth_mbps"`
	PacketLossPct    float64 `json:"packet_loss_pct"`
	LastMeasurement  string  `json:"last_measurement"`
	MeasurementCount int     `json:"measurement_count"`
	IsStale          bool    `json:"is_stale"`
	Measured         bool    `json:"measured"`
}

// RebalanceMoveDTO describes one task move in a rebalance plan.
type RebalanceMoveDTO struct {
	TaskID             string  `json:"task_id"`
	SourceWorkerID     string  `json:"source_worker_id"`
	DestWorkerID       string  `json:"dest_worker_id"`
	Reason             string  `json:"reason"`
	EstimatedBenefit   float64 `json:"estimated_benefit"`
	RequiresCheckpoint bool    `json:"requires_checkpoint"`
}

// RebalanceSafetyCheckDTO describes one safety validation.
type RebalanceSafetyCheckDTO struct {
	Name        string `json:"name"`
	Passed      bool   `json:"passed"`
	Description string `json:"description"`
}

// RebalanceResourceDeltaDTO describes expected resource changes.
type RebalanceResourceDeltaDTO struct {
	CPUCoresDelta    int32   `json:"cpu_cores_delta"`
	MemoryBytesDelta int64   `json:"memory_bytes_delta"`
	SlotsDelta       int32   `json:"slots_delta"`
	NetworkCostDelta float64 `json:"network_cost_delta"`
}

// RebalanceNetworkImpactDTO describes the expected network cost of a plan.
type RebalanceNetworkImpactDTO struct {
	EstimatedTransferTimeSec float64 `json:"estimated_transfer_time_sec"`
	EstimatedTransferSizeMB  float64 `json:"estimated_transfer_size_mb"`
	NetworkCostScore         float64 `json:"network_cost_score"`
}

// RebalancerPlanDTO is a complete rebalance plan.
type RebalancerPlanDTO struct {
	ID               string                    `json:"id"`
	Trigger          string                    `json:"trigger"`
	Moves            []RebalanceMoveDTO        `json:"moves"`
	EstimatedBenefit float64                   `json:"estimated_benefit"`
	RequiresApproval bool                      `json:"requires_approval"`
	SafetyChecks     []RebalanceSafetyCheckDTO `json:"safety_checks"`
	ResourceDelta    RebalanceResourceDeltaDTO `json:"resource_delta"`
	NetworkImpact    RebalanceNetworkImpactDTO `json:"network_impact"`
	CreatedAt        string                    `json:"created_at"`
}

// DistributionActivityDTO is a distribution-related activity event.
type DistributionActivityDTO struct {
	Timestamp int64  `json:"timestamp"`
	Kind      string `json:"kind"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
}
