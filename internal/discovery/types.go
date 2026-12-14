package discovery

import (
	"time"
)

// ApplicationCategory represents the category of an application
type ApplicationCategory string

const (
	CategoryDevelopment    ApplicationCategory = "development"
	CategoryIDE            ApplicationCategory = "ide"
	CategoryBrowser        ApplicationCategory = "browser"
	CategoryVideo          ApplicationCategory = "video"
	Category3D             ApplicationCategory = "3d"
	CategoryAI             ApplicationCategory = "ai"
	CategoryDataProcessing ApplicationCategory = "data_processing"
	CategoryOffice         ApplicationCategory = "office"
	CategoryCommunication  ApplicationCategory = "communication"
	CategoryGaming         ApplicationCategory = "gaming"
	CategorySystem         ApplicationCategory = "system"
	CategoryUnknown        ApplicationCategory = "unknown"
)

// String returns the string representation of the application category
func (c ApplicationCategory) String() string {
	return string(c)
}

// DiscoveredProcess represents a discovered process
type DiscoveredProcess struct {
	PID           int32
	Name          string
	ExePath       string
	CmdLine       string
	PPID          int32
	CPUPercent    float64
	MemoryPercent float64
	CreateTime    int64
	Status        string
	Username      string
	// Windows-specific
	Priority   int32
	NumThreads int32
}

// DiscoveredApplication represents a discovered application
type DiscoveredApplication struct {
	ID                string
	Name              string
	DisplayName       string
	ExecutablePath    string
	Category          ApplicationCategory
	Publisher         string
	Version           string
	InstallPath       string
	FirstSeen         time.Time
	LastSeen          time.Time
	Processes         []int32 // PIDs of running processes for this app
	AdapterMatch      *AdapterMatch
	WorkloadPotential WorkloadPotential
	// Aggregated metrics
	ProcessCount       int
	TotalCPUPercent    float64
	TotalMemoryPercent float64
	// Metadata
	Description string
	IconPath    string
}

// AdapterMatch represents a match between a discovered application and a registered adapter
type AdapterMatch struct {
	AdapterID       string
	AdapterName     string
	AdapterVersion  string
	Trusted         bool
	Compatible      bool
	RequiredCaps    []string
	AvailableCaps   []string
	MatchConfidence float64
	MatchReason     string
}

// WorkloadPotential represents the potential for workload offloading
type WorkloadPotential string

const (
	PotentialNotSupported WorkloadPotential = "not_supported"
	PotentialPotential    WorkloadPotential = "potential"
	PotentialReady        WorkloadPotential = "ready"
	PotentialActive       WorkloadPotential = "active"
	PotentialUnknown      WorkloadPotential = "unknown"
)

// DiscoveredApplicationSummary is a summary for API responses
type DiscoveredApplicationSummary struct {
	ID                string
	Name              string
	DisplayName       string
	Category          ApplicationCategory
	ExecutablePath    string
	CategoryLabel     string
	WorkloadPotential WorkloadPotential
	AdapterMatch      *AdapterMatch
	ProcessCount      int
	CPUPercent        float64
	MemoryPercent     float64
	LastSeen          time.Time
}

// DiscoveryConfig holds configuration for the discovery service
type DiscoveryConfig struct {
	RefreshInterval     time.Duration
	EnabledCategories   []ApplicationCategory
	MinCPUPercent       float64
	MinMemoryPercent    float64
	IncludeSystemProcs  bool
	EnableAdapterMatch  bool
}

// DefaultDiscoveryConfig returns the default discovery configuration
func DefaultDiscoveryConfig() *DiscoveryConfig {
	return &DiscoveryConfig{
		RefreshInterval:    30 * time.Second,
		EnabledCategories:  []ApplicationCategory{},
		MinCPUPercent:      0.1,
		MinMemoryPercent:   0.1,
		IncludeSystemProcs: false,
		EnableAdapterMatch: true,
	}
}

// AdapterInfo represents an adapter from the registry
type AdapterInfo struct {
	ID                     string
	Name                   string
	Version                string
	Description            string
	Publisher              string
	Enabled                bool
	SupportsDiscovery      bool
	SupportsAggregation    bool
	SupportsCheckpointing  bool
	SupportedWorkloadTypes []string
	RequiredCapabilities   []string
	Trusted                bool
}

// AppDiscoveryConfig holds configuration for application discovery
type AppDiscoveryConfig struct {
	RefreshInterval     time.Duration
	EnabledCategories   []ApplicationCategory
	MinCPUPercent       float64
	MinMemoryPercent    float64
	IncludeSystemProcs  bool
	EnableAdapterMatch  bool
	ClassifiersPath     string
}