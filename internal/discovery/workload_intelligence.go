package discovery

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nexus/internal/coordinator"
	"github.com/nexus/pkg/adapter"
)

// WorkloadIntelligence provides workload offloading intelligence
type WorkloadIntelligence struct {
	mu           sync.RWMutex
	coord        *coordinator.Server
	registry     *adapter.AdapterRegistry
	matcher      *AdapterMatcher
	discovery    *ProcessDiscovery
	classifier   *AppClassifier
	cache        map[string]*WorkloadAssessment
	cacheExpiry  time.Duration
	lastRefresh  time.Time
}

// WorkloadAssessment represents an assessment of a workload's offloading potential
type WorkloadAssessment struct {
	ApplicationID       string
	ApplicationName     string
	Category            ApplicationCategory
	WorkloadPotential   WorkloadPotential
	Confidence          float64
	RecommendedAdapters []*AdapterInfo
	ResourceEstimate    *ResourceEstimate
	OffloadBenefits     *OffloadBenefits
	Constraints         []string
	AssessedAt          time.Time
}

// ResourceEstimate estimates resource requirements for a workload
type ResourceEstimate struct {
	EstimatedCPUPercent    float64
	EstimatedMemoryMB      int64
	EstimatedGPUMemoryMB   int64
	EstimatedDiskMB        int64
	EstimatedNetworkMBps   float64
	EstimatedDurationSec   int64
	Parallelizability      float64 // 0.0 to 1.0
	Checkpointable         bool
	PreferredWorkerCount   int
}

// OffloadBenefits estimates the benefits of offloading
type OffloadBenefits struct {
	EstimatedSpeedup       float64
	EstimatedTimeSavedSec  int64
	LocalResourceFreed     string
	CostEstimate           float64
	Confidence             float64
}

// NewWorkloadIntelligence creates a new workload intelligence engine
func NewWorkloadIntelligence(
	coord *coordinator.Server,
	registry *adapter.AdapterRegistry,
	discovery *ProcessDiscovery,
	classifier *AppClassifier,
) *WorkloadIntelligence {
	return &WorkloadIntelligence{
		coord:       coord,
		registry:    registry,
		discovery:   discovery,
		classifier:  NewAppClassifier(),
		cache:       make(map[string]*WorkloadAssessment),
		cacheExpiry: 2 * time.Minute,
	}
}

// SetMatcher sets the adapter matcher
func (wi *WorkloadIntelligence) SetMatcher(matcher *AdapterMatcher) {
	wi.mu.Lock()
	defer wi.mu.Unlock()
	wi.matcher = matcher
}

// AssessApplication assesses the offloading potential of an application
func (wi *WorkloadIntelligence) AssessApplication(ctx context.Context, app *DiscoveredApplication) *WorkloadAssessment {
	wi.mu.Lock()
	defer wi.mu.Unlock()

	// Check cache
	if cached, ok := wi.cache[app.ExecutablePath]; ok && time.Since(wi.lastRefresh) < wi.cacheExpiry {
		return cached
	}

	assessment := wi.assessApplication(ctx, app)
	wi.cache[app.ExecutablePath] = assessment
	wi.lastRefresh = time.Now()
	return assessment
}

// AssessApplications assesses multiple applications
func (wi *WorkloadIntelligence) AssessApplications(ctx context.Context, apps []*DiscoveredApplication) map[string]*WorkloadAssessment {
	result := make(map[string]*WorkloadAssessment)
	for _, app := range apps {
		result[app.ExecutablePath] = wi.AssessApplication(ctx, app)
	}
	return result
}

// GetAssessment returns a cached assessment
func (wi *WorkloadIntelligence) GetAssessment(exePath string) (*WorkloadAssessment, bool) {
	wi.mu.RLock()
	defer wi.mu.RUnlock()
	assessment, ok := wi.cache[exePath]
	return assessment, ok
}

// GetAllAssessments returns all cached assessments
func (wi *WorkloadIntelligence) GetAllAssessments() []*WorkloadAssessment {
	wi.mu.RLock()
	defer wi.mu.RUnlock()

	result := make([]*WorkloadAssessment, 0, len(wi.cache))
	for _, a := range wi.cache {
		result = append(result, a)
	}
	return result
}

// ClearCache clears the assessment cache
func (wi *WorkloadIntelligence) ClearCache() {
	wi.mu.Lock()
	defer wi.mu.Unlock()
	wi.cache = make(map[string]*WorkloadAssessment)
	wi.lastRefresh = time.Time{}
}

// assessApplication performs the actual workload assessment
func (wi *WorkloadIntelligence) assessApplication(ctx context.Context, app *DiscoveredApplication) *WorkloadAssessment {
	assessment := &WorkloadAssessment{
		ApplicationID:   app.ID,
		ApplicationName: app.Name,
		Category:        app.Category,
		AssessedAt:      time.Now(),
	}

	// Check adapter match
	if wi.matcher != nil {
		match := wi.matcher.MatchApplication(nil, app)
		assessment.WorkloadPotential = wi.determinePotential(app, match)
		adapters := wi.matcher.ListCompatibleAdapters(app)
		assessment.RecommendedAdapters = adapters
	} else {
		assessment.WorkloadPotential = wi.determinePotential(app, nil)
	}

	// Estimate resources
	assessment.ResourceEstimate = wi.estimateResources(app)

	// Calculate offload benefits
	assessment.OffloadBenefits = wi.calculateOffloadBenefits(app)

	// Identify constraints
	assessment.Constraints = wi.identifyConstraints(app)

	// Calculate confidence
	assessment.Confidence = wi.calculateConfidence(app)

	return assessment
}

// determinePotential determines the workload potential
func (wi *WorkloadIntelligence) determinePotential(app *DiscoveredApplication, match *AdapterMatch) WorkloadPotential {
	if match != nil && match.Compatible && match.Trusted {
		if match.MatchConfidence > 0.8 {
			return PotentialReady
		}
		return PotentialReady
	}

	if app.AdapterMatch != nil && app.AdapterMatch.Compatible && app.AdapterMatch.Trusted {
		return PotentialReady
	}

	// Check if any adapter supports this category
	adapters := wi.registry.ListAll()
	for _, reg := range adapters {
		if !reg.Enabled {
			continue
		}
		if wi.isAdapterCompatibleWithCategory(app.Category, reg) {
			if reg.Enabled {
				return PotentialReady
			}
			return PotentialPotential
		}
	}

	return PotentialNotSupported
}

// isAdapterCompatibleWithCategory checks if an adapter supports a category
func (wi *WorkloadIntelligence) isAdapterCompatibleWithCategory(category ApplicationCategory, reg adapter.RegisteredAdapter) bool {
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

	workloadType, ok := categoryToWorkload[category]
	if !ok {
		return false
	}

	for _, wt := range reg.Manifest.SupportedWorkloadTypes {
		if strings.EqualFold(wt, workloadType) {
			return true
		}
	}

	return false
}

// estimateResources estimates resource requirements for a workload
func (wi *WorkloadIntelligence) estimateResources(app *DiscoveredApplication) *ResourceEstimate {
	// Base estimates by category
	baseEstimates := map[ApplicationCategory]ResourceEstimate{
		CategoryIDE: {
			EstimatedCPUPercent:    30,
			EstimatedMemoryMB:      2048,
			EstimatedGPUMemoryMB:   0,
			EstimatedDiskMB:        500,
			EstimatedNetworkMBps:   10,
			EstimatedDurationSec:   3600,
			Parallelizability:      0.3,
			Checkpointable:         true,
			PreferredWorkerCount:   2,
		},
		CategoryDevelopment: {
			EstimatedCPUPercent:    40,
			EstimatedMemoryMB:      4096,
			EstimatedGPUMemoryMB:   1024,
			EstimatedDiskMB:        2048,
			EstimatedNetworkMBps:   50,
			EstimatedDurationSec:   7200,
			Parallelizability:      0.5,
			Checkpointable:         true,
			PreferredWorkerCount:   4,
		},
		CategoryVideo: {
			EstimatedCPUPercent:    80,
			EstimatedMemoryMB:      8192,
			EstimatedGPUMemoryMB:   4096,
			EstimatedDiskMB:        10240,
			EstimatedNetworkMBps:   100,
			EstimatedDurationSec:   18000,
			Parallelizability:      0.9,
			Checkpointable:         true,
			PreferredWorkerCount:   8,
		},
		Category3D: {
			EstimatedCPUPercent:    90,
			EstimatedMemoryMB:      16384,
			EstimatedGPUMemoryMB:   8192,
			EstimatedDiskMB:        5120,
			EstimatedNetworkMBps:   50,
			EstimatedDurationSec:   36000,
			Parallelizability:      0.95,
			Checkpointable:         true,
			PreferredWorkerCount:   16,
		},
		CategoryAI: {
			EstimatedCPUPercent:    95,
			EstimatedMemoryMB:      16384,
			EstimatedGPUMemoryMB:   16384,
			EstimatedDiskMB:        10240,
			EstimatedNetworkMBps:   200,
			EstimatedDurationSec:   86400,
			Parallelizability:      0.8,
			Checkpointable:         true,
			PreferredWorkerCount:   8,
		},
		CategoryDataProcessing: {
			EstimatedCPUPercent:    60,
			EstimatedMemoryMB:      4096,
			EstimatedGPUMemoryMB:   2048,
			EstimatedDiskMB:        1024,
			EstimatedNetworkMBps:   20,
			EstimatedDurationSec:   7200,
			Parallelizability:      0.8,
			Checkpointable:         true,
			PreferredWorkerCount:   4,
		},
		CategoryOffice: {
			EstimatedCPUPercent:    20,
			EstimatedMemoryMB:      1024,
			EstimatedGPUMemoryMB:   0,
			EstimatedDiskMB:        100,
			EstimatedNetworkMBps:   5,
			EstimatedDurationSec:   1800,
			Parallelizability:      0.1,
			Checkpointable:         false,
			PreferredWorkerCount:   1,
		},
		CategoryCommunication: {
			EstimatedCPUPercent:    10,
			EstimatedMemoryMB:      512,
			EstimatedGPUMemoryMB:   0,
			EstimatedDiskMB:        50,
			EstimatedNetworkMBps:   20,
			EstimatedDurationSec:   3600,
			Parallelizability:      0.1,
			Checkpointable:         false,
			PreferredWorkerCount:   1,
		},
		CategoryGaming: {
			EstimatedCPUPercent:    70,
			EstimatedMemoryMB:      8192,
			EstimatedGPUMemoryMB:   4096,
			EstimatedDiskMB:        5120,
			EstimatedNetworkMBps:   50,
			EstimatedDurationSec:   10800,
			Parallelizability:      0.5,
			Checkpointable:         false,
			PreferredWorkerCount:   2,
		},
		CategorySystem: {
			EstimatedCPUPercent:    5,
			EstimatedMemoryMB:      256,
			EstimatedGPUMemoryMB:   0,
			EstimatedDiskMB:        10,
			EstimatedNetworkMBps:   1,
			EstimatedDurationSec:   86400,
			Parallelizability:      0.0,
			Checkpointable:         false,
			PreferredWorkerCount:   0,
		},
	}

	estimate, ok := baseEstimates[app.Category]
	if !ok {
		// Default estimates
		return &ResourceEstimate{
			EstimatedCPUPercent:    50,
			EstimatedMemoryMB:      4096,
			EstimatedGPUMemoryMB:   0,
			EstimatedDiskMB:        1024,
			EstimatedNetworkMBps:   10,
			EstimatedDurationSec:   3600,
			Parallelizability:      0.5,
			Checkpointable:         false,
			PreferredWorkerCount:   2,
		}
	}

	// Adjust based on observed process metrics
	if len(app.Processes) > 0 {
		// Use actual observed metrics to adjust estimates
		totalCPU := 0.0
		totalMem := 0.0
		for _, pid := range app.Processes {
			if proc, ok := wi.discovery.GetProcess(pid); ok {
				totalCPU += proc.CPUPercent
				totalMem += proc.MemoryPercent
			}
		}
		if totalCPU > 0 {
			estimate.EstimatedCPUPercent = totalCPU
		}
	}

	return &estimate
}

// calculateOffloadBenefits calculates the benefits of offloading
func (wi *WorkloadIntelligence) calculateOffloadBenefits(app *DiscoveredApplication) *OffloadBenefits {
	estimate := wi.estimateResources(app)

	benefits := &OffloadBenefits{
		EstimatedSpeedup:      1.0,
		EstimatedTimeSavedSec: 0,
		LocalResourceFreed:    "0%",
		CostEstimate:          0,
		Confidence:            0.5,
	}

	// Calculate speedup based on parallelizability and worker count
	if estimate.Parallelizability > 0 && estimate.PreferredWorkerCount > 1 {
		// Amdahl's law approximation
		serialFraction := 1.0 - estimate.Parallelizability
		speedup := 1.0 / (serialFraction + (1.0-serialFraction)/float64(estimate.PreferredWorkerCount))
		benefits.EstimatedSpeedup = speedup

		if estimate.EstimatedDurationSec > 0 {
			benefits.EstimatedTimeSavedSec = int64(float64(estimate.EstimatedDurationSec) * (1.0 - 1.0/speedup))
		}
	}

	// Calculate local resource freed
	freedCPU := 0.0
	freedMem := 0.0
	for _, pid := range app.Processes {
		if proc, ok := wi.discovery.GetProcess(pid); ok {
			freedCPU += proc.CPUPercent
			freedMem += proc.MemoryPercent
		}
	}
	benefits.LocalResourceFreed = fmt.Sprintf("CPU: %.1f%%, RAM: %.1f%%", freedCPU, freedMem)

	// Cost estimate (placeholder)
	benefits.CostEstimate = float64(len(app.Processes)) * 0.01 // $0.01 per process-hour estimate

	// Confidence based on adapter match quality
	confidence := 0.5
	if app.AdapterMatch != nil && app.AdapterMatch.Compatible {
		confidence = app.AdapterMatch.MatchConfidence
	}
	benefits.Confidence = confidence

	return benefits
}

// identifyConstraints identifies constraints for offloading
func (wi *WorkloadIntelligence) identifyConstraints(app *DiscoveredApplication) []string {
	var constraints []string

	if app.Category == CategorySystem {
		constraints = append(constraints, "System processes cannot be offloaded")
	}

	if app.Category == CategoryCommunication || app.Category == CategoryOffice {
		constraints = append(constraints, "Interactive applications may not benefit from distribution")
	}

	if app.Category == CategoryGaming {
		constraints = append(constraints, "Real-time gaming requires low latency")
	}

	if app.AdapterMatch != nil && !app.AdapterMatch.Trusted {
		constraints = append(constraints, "Adapter not trusted - manual approval required")
	}

	if app.AdapterMatch != nil && !app.AdapterMatch.Compatible {
		constraints = append(constraints, "No compatible adapter available")
	}

	// Check resource requirements
	estimate := wi.estimateResources(app)
	if estimate.EstimatedGPUMemoryMB > 0 {
		constraints = append(constraints, fmt.Sprintf("Requires GPU with %d MB VRAM", estimate.EstimatedGPUMemoryMB))
	}

	if len(app.Processes) == 0 {
		constraints = append(constraints, "No running processes found for this application")
	}

	return constraints
}

// calculateConfidence calculates the confidence score for an assessment
func (wi *WorkloadIntelligence) calculateConfidence(app *DiscoveredApplication) float64 {
	confidence := 0.5 // Base confidence

	// Adapter match increases confidence
	if app.AdapterMatch != nil {
		if app.AdapterMatch.Compatible && app.AdapterMatch.Trusted {
			confidence += 0.3
		}
		confidence += app.AdapterMatch.MatchConfidence * 0.2
	}

	// Category confidence
	categoryConfidence := map[ApplicationCategory]float64{
		CategoryIDE:            0.9,
		CategoryDevelopment:    0.8,
		CategoryVideo:          0.9,
		Category3D:             0.9,
		CategoryAI:             0.85,
		CategoryDataProcessing: 0.85,
		CategoryOffice:         0.5,
		CategoryCommunication:  0.4,
		CategoryGaming:         0.6,
		CategorySystem:         0.1,
		CategoryUnknown:        0.2,
	}

	if catConf, ok := categoryConfidence[app.Category]; ok {
		confidence += catConf * 0.2
	}

	// More processes = more confidence
	if len(app.Processes) > 0 {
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

// GetOffloadRecommendations returns offloading recommendations for all applications
func (wi *WorkloadIntelligence) GetOffloadRecommendations(ctx context.Context) []*WorkloadAssessment {
	apps := wi.discovery.GetApplications()
	assessments := wi.AssessApplications(ctx, apps)
	result := make([]*WorkloadAssessment, 0, len(assessments))
	for _, a := range assessments {
		result = append(result, a)
	}
	return result
}

// GetReadyToOffload returns applications ready for offloading
func (wi *WorkloadIntelligence) GetReadyToOffload(ctx context.Context) []*WorkloadAssessment {
	assessments := wi.GetOffloadRecommendations(ctx)
	var ready []*WorkloadAssessment
	for _, a := range assessments {
		if a.WorkloadPotential == PotentialReady || a.WorkloadPotential == PotentialActive {
			ready = append(ready, a)
		}
	}
	return ready
}

// GetPotentialOffload returns applications with offloading potential
func (wi *WorkloadIntelligence) GetPotentialOffload(ctx context.Context) []*WorkloadAssessment {
	assessments := wi.GetOffloadRecommendations(ctx)
	var potential []*WorkloadAssessment
	for _, a := range assessments {
		if a.WorkloadPotential == PotentialPotential {
			potential = append(potential, a)
		}
	}
	return potential
}