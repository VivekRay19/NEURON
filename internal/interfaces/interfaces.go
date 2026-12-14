package interfaces

import (
	"time"
)

// ResourceCheckResult represents the result of resource availability checks
type ResourceCheckResult struct {
	Passed         bool
	Available      ResourceAllocation
	Required       ResourceAllocation
	HostProtection HostProtectionStatus
}

// NetworkCheckResult represents the result of network condition checks
type NetworkCheckResult struct {
	Passed             bool
	EstimatedTransferMB float64
	EstimatedLatencyMs  int
	TransferCostScore   float64
}

// HostProtectionStatus represents the current host protection status
type HostProtectionStatus struct {
	CPUPressure    bool
	MemoryPressure bool
	GPUPressure    bool
	ForegroundApp  string
	ThrottleLevel  float64 // 0.0-1.0
}

// DistributionDecision represents the result of a distribution evaluation
// CompatResult and BenefitEstimate use 'any' to avoid import cycles.
// Concrete types are *discovery.WorkloadCompatibility and *discovery.OffloadBenefitEstimate.
type DistributionDecision struct {
	ApplicationID     string
	Allowed           bool
	EffectiveMode     DistributionMode
	PolicyApplied     *DistributionPolicy
	CompatResult      any
	BenefitEstimate   any
	ResourceCheck     ResourceCheckResult
	NetworkCheck      NetworkCheckResult
	RequiresApproval  bool
	Explanation       string
	Constraints       []string
	EvaluatedAt       time.Time
}

// DistributionMode represents the distribution operating mode
type DistributionMode string

const (
	ModeManual     DistributionMode = "manual"
	ModeAutomatic  DistributionMode = "automatic"
	ModeHybrid     DistributionMode = "hybrid"
)

// DistributionPolicy represents a distribution policy for an application
type DistributionPolicy struct {
	ApplicationID             string
	Mode                      DistributionMode
	Enabled                   bool
	RequireApproval           bool
	AllowedWorkloadTypes      []string
	ApprovedAdapterIDs        []string
	MinCompatibilityConfidence float64
	MinBenefitThreshold       float64
	MaxResourceAllocation     ResourceAllocation
	NetworkConstraints        NetworkConstraints
	LocalExecutionPreference  bool
	Priority                  int
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

// ResourceAllocation represents resource allocation limits (for policies)
type ResourceAllocation struct {
	CPUPercent           int
	MemoryMB             int64
	DiskMB               int64
	GPUCount             int
	MaxConcurrentTasks   int
}

// NetworkConstraints represents network-related constraints
type NetworkConstraints struct {
	MaxLatencyMs      int
	MinBandwidthMBps  float64
	AllowedWorkerIDs  []string
	ExcludedWorkerIDs []string
}

// HostProtection interface for host resource protection
type HostProtection interface {
	GetStatus() HostProtectionStatus
	UpdateMetrics(m SystemMetrics)
	CanAllocateBackground(resources ResourceAllocation) bool
	GetReservation() ResourceAllocation
}

// SystemMetrics represents system resource metrics
type SystemMetrics struct {
	CPUPercent    float64
	MemoryPercent float64
	GPUPercent    float64
}

// NetworkMonitor interface for network condition monitoring
type NetworkMonitor interface {
	GetHealth(workerID string) *NetworkHealth
	RecordMeasurement(m NetworkMeasurement)
	EstimateTransferCost(workerID string, dataSizeBytes int64) TransferCostEstimate
	GetAllHealth() map[string]*NetworkHealth
	StartPeriodicMeasurement(provider WorkerProvider, interval time.Duration)
}

// NetworkHealth represents network health for a worker
type NetworkHealth struct {
	WorkerID          string
	LatencyMs         float64
	BandwidthMBps     float64
	PacketLossPct     float64
	LastMeasurement   time.Time
	MeasurementCount  int
	IsStale           bool
}

// NetworkMeasurement represents a network measurement
type NetworkMeasurement struct {
	WorkerID       string
	LatencyMs      float64
	BandwidthMBps  float64
	PacketLossPct  float64
	Timestamp      time.Time
}

// TransferCostEstimate represents estimated transfer cost
type TransferCostEstimate struct {
	TransferTimeSec float64
	CostScore       float64
	DataSizeMB      float64
	BandwidthMBps   float64
	LatencyMs       float64
	OverheadPct     float64
}

// ResourceRequirements represents resource needs (for workloads)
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

// WorkerInfo holds minimal worker information needed for network monitoring.
type WorkerInfo struct {
	ID              string
	CPUUtilization  float64
}

// WorkerProvider is an interface for accessing worker information.
// This avoids importing the concrete coordinator package.
type WorkerProvider interface {
	GetOnlineWorkers() []*WorkerInfo
}