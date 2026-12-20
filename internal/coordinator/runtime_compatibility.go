package coordinator

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// RuntimeCompatibilityEngine evaluates worker compatibility against portable workload specifications.
type RuntimeCompatibilityEngine struct {
	server *Server
	mu     sync.RWMutex

	// Cached worker runtime capabilities
	cache       map[string]*WorkerRuntimeCapability
	cacheTTL    time.Duration
	lastRefresh time.Time
}

// WorkerRuntimeCapability represents the runtime capabilities of a worker.
type WorkerRuntimeCapability struct {
	WorkerID            string
	RuntimeCapabilities []*v1.RuntimeCapability
	SupportedTaskTypes  []string
	WorkloadTypes       []string
	Resources           WorkerResourceSnapshot
	LastUpdated         time.Time
}

// WorkerResourceSnapshot is a snapshot of worker resources at evaluation time.
type WorkerResourceSnapshot struct {
	WorkerID               string
	Status                 WorkerStatus
	CPUCores               int32
	AvailableSlots         int32
	CPUUtilization         float64
	MemoryUtilization      float64
	TotalMemoryBytes       int64
	AvailableMemoryBytes   int64
	TotalDiskBytes         int64
	AvailableDiskBytes     int64
	GPUs                   []*v1.GPUInfo
	OS                     string
	Arch                   string
	MaxConcurrentTasks     int32
	LastHeartbeat          time.Time
	SupportedWorkloadTypes []string
	RuntimeCapabilities    []*v1.RuntimeCapability
	LastUpdated            time.Time
}

// CompatibilityResult represents the result of a compatibility evaluation.
type CompatibilityResult struct {
	WorkerID              string
	Compatible            bool
	HardRequirementsMet   bool
	FailedRequirements    []string
	SatisfiedRequirements []string
	MissingCapabilities   []string
	RuntimeMatch          *RuntimeMatchInfo
	ResourceMatch         *ResourceMatchInfo
	NetworkMatch          *NetworkMatchInfo
	HostProtectionMatch   *HostProtectionMatchInfo
	Explanation           string
	EvaluatedAt           time.Time
}

// RuntimeMatchInfo describes the runtime compatibility match.
type RuntimeMatchInfo struct {
	WorkerRuntimeIDs       []string
	PreferredRuntimes      []string
	PreferredRuntimeIDs    []string
	MatchedPreferred       bool
	RequiredRuntimeID      string
	RequiredRuntimeMet     bool
	SupportedTaskTypes     []string
	SupportedWorkloadTypes []string
	MissingRequiredCaps    []string
}

// ResourceMatchInfo describes the resource compatibility match.
type ResourceMatchInfo struct {
	CPURequired      float64
	CPUSatisfied     bool
	MemoryRequired   int64
	MemorySatisfied  bool
	DiskRequired     int64
	DiskSatisfied    bool
	GPURequired      int
	GPUSatisfied     bool
	GPUVRAMRequired  int64
	GPUVRAMSatisfied bool
	OSSatisfied      bool
	ArchSatisfied    bool
	Details          []string
}

// NetworkMatchInfo describes the network compatibility match.
type NetworkMatchInfo struct {
	LatencyMs         float64
	BandwidthMBps     float64
	PacketLossPct     float64
	TransferCostScore float64
	Stale             bool
	Unhealthy         bool
	Explanation       string
}

// HostProtectionMatchInfo describes host protection compatibility.
type HostProtectionMatchInfo struct {
	IsLocalWorker         bool
	ThrottleLevel         float64
	ThrottleApplied       bool
	CanAllocateBackground bool
	Explanation           string
}

// RuntimeCompatibilityEngineConfig holds configuration for the engine.
type RuntimeCompatibilityEngineConfig struct {
	CacheTTL time.Duration
}

// NewRuntimeCompatibilityEngine creates a new runtime compatibility engine.
func NewRuntimeCompatibilityEngine(server *Server) *RuntimeCompatibilityEngine {
	return &RuntimeCompatibilityEngine{
		server:   server,
		cache:    make(map[string]*WorkerRuntimeCapability),
		cacheTTL: 30 * time.Second,
	}
}

// Evaluate evaluates a worker against a portable task specification.
func (rce *RuntimeCompatibilityEngine) Evaluate(ctx context.Context, workerID string, taskSpec *adapter.PortableTaskSpec, networkMonitor interfaces.NetworkMonitor, hostProtection interfaces.HostProtection) (*CompatibilityResult, error) {
	if workerID == "" {
		return nil, fmt.Errorf("worker ID is required")
	}
	if taskSpec == nil {
		return nil, fmt.Errorf("task spec is required")
	}

	worker, exists := rce.server.workerRegistry.GetWorker(workerID)
	if !exists {
		return &CompatibilityResult{
			WorkerID:           workerID,
			Compatible:         false,
			Explanation:        "worker not found",
			EvaluatedAt:        time.Now(),
			FailedRequirements: []string{"worker not found"},
		}, nil
	}

	// Take a consistent snapshot of worker state
	worker.mu.RLock()
	snapshot := WorkerResourceSnapshot{
		WorkerID:               worker.ID,
		Status:                 worker.Status,
		CPUCores:               worker.CPUCores,
		AvailableSlots:         worker.AvailableSlots(),
		CPUUtilization:         worker.CPUUtilization,
		MemoryUtilization:      worker.MemoryUtilization,
		TotalMemoryBytes:       worker.TotalMemoryBytes,
		AvailableMemoryBytes:   worker.AvailableMemoryBytes,
		TotalDiskBytes:         worker.TotalDiskBytes,
		AvailableDiskBytes:     worker.AvailableDiskBytes,
		OS:                     worker.OS,
		Arch:                   worker.Arch,
		MaxConcurrentTasks:     worker.MaxConcurrentTasks,
		LastHeartbeat:          worker.LastHeartbeat,
		SupportedWorkloadTypes: worker.SupportedWorkloadTypes,
		RuntimeCapabilities:    worker.RuntimeCapabilities,
		LastUpdated:            time.Now(),
	}

	// Deep-copy slice fields to prevent data races if the original slices
	// or their elements are mutated after the snapshot lock is released.
	// String elements are immutable in Go, so string slices need only a
	// new backing array. Pointer elements (GPUInfo, RuntimeCapability and
	// their nested pointers) must be deep-copied element by element.
	snapshot.GPUs = deepCopyGPUInfos(worker.GPUs)
	snapshot.SupportedWorkloadTypes = append([]string(nil), worker.SupportedWorkloadTypes...)
	snapshot.RuntimeCapabilities = deepCopyRuntimeCapabilities(worker.RuntimeCapabilities)

	worker.mu.RUnlock()

	result := &CompatibilityResult{
		WorkerID:            workerID,
		EvaluatedAt:         time.Now(),
		HardRequirementsMet: true,
		Compatible:          true, // Assume compatible until a check fails
	}

	// 1. Check basic worker status
	if snapshot.Status != WorkerStatusOnline {
		result.Compatible = false
		result.HardRequirementsMet = false
		result.FailedRequirements = append(result.FailedRequirements, "worker not online")
	}

	// 2. Check available slots
	if snapshot.AvailableSlots <= 0 {
		result.Compatible = false
		result.HardRequirementsMet = false
		result.FailedRequirements = append(result.FailedRequirements, "no available slots")
	}

	// 3. Check heartbeat staleness
	if rce.server.config.WorkerHeartbeatStale > 0 {
		if time.Since(snapshot.LastHeartbeat) > rce.server.config.WorkerHeartbeatStale {
			result.Compatible = false
			result.HardRequirementsMet = false
			result.FailedRequirements = append(result.FailedRequirements, "stale heartbeat")
		}
	}

	// 4. Evaluate hard execution requirements
	if taskSpec.ExecutionRequirements != nil {
		execReq := taskSpec.ExecutionRequirements

		// Check supported architectures
		if len(execReq.SupportedArch) > 0 {
			archMatch := false
			for _, arch := range execReq.SupportedArch {
				if strings.EqualFold(arch, snapshot.Arch) {
					archMatch = true
					break
				}
			}
			if !archMatch {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("architecture %s not supported (required: %v)", snapshot.Arch, execReq.SupportedArch))
			}
		}

		// Check supported operating systems
		if len(execReq.SupportedOS) > 0 {
			osMatch := false
			for _, os := range execReq.SupportedOS {
				if strings.EqualFold(os, snapshot.OS) {
					osMatch = true
					break
				}
			}
			if !osMatch {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("OS %s not supported (required: %v)", snapshot.OS, execReq.SupportedOS))
			}
		}

		// Check minimum CPU cores
		if execReq.MinCPUCores > 0 && float64(snapshot.CPUCores) < execReq.MinCPUCores {
			result.Compatible = false
			result.HardRequirementsMet = false
			result.FailedRequirements = append(result.FailedRequirements,
				fmt.Sprintf("insufficient CPU cores: required %.2f, available %d", execReq.MinCPUCores, snapshot.CPUCores))
		}

		// Check minimum memory
		if execReq.MinMemoryBytes > 0 {
			// Use available memory when known; if unknown (0), fail closed
			// rather than treating unknown as unlimited capacity.
			if snapshot.AvailableMemoryBytes == 0 {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("insufficient memory: required %d bytes, available unknown", execReq.MinMemoryBytes))
			} else if snapshot.AvailableMemoryBytes < execReq.MinMemoryBytes {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("insufficient memory: required %d bytes, available %d", execReq.MinMemoryBytes, snapshot.AvailableMemoryBytes))
			}
		}

		// Check explicitly required runtime
		if execReq.RequiredRuntimeID != "" {
			runtimeFound := false
			for _, rc := range snapshot.RuntimeCapabilities {
				if rc.RuntimeId != execReq.RequiredRuntimeID {
					continue
				}
				runtimeFound = true

				// Runtime must be available
				if !rc.Available {
					result.Compatible = false
					result.HardRequirementsMet = false
					result.FailedRequirements = append(result.FailedRequirements,
						fmt.Sprintf("required runtime %s is not available", execReq.RequiredRuntimeID))
					break
				}

				// Circuit breaker must not be open
				if rc.Status != "" && strings.EqualFold(rc.Status, "open") {
					result.Compatible = false
					result.HardRequirementsMet = false
					result.FailedRequirements = append(result.FailedRequirements,
						fmt.Sprintf("required runtime %s has circuit breaker open", execReq.RequiredRuntimeID))
					break
				}
			}
			if !runtimeFound {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("required runtime %s not available", execReq.RequiredRuntimeID))
			}
		}

		// Check required capabilities
		for _, reqCap := range execReq.RequiredCapabilities {
			capFound := false
			for _, rc := range snapshot.RuntimeCapabilities {
				for _, ec := range rc.ExecutionCapabilities {
					if ec.CapabilityId == reqCap {
						capFound = true
						break
					}
				}
				if capFound {
					break
				}
			}
			if !capFound {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("required capability %s not available", reqCap))
			}
		}

		// Check circuit breaker state for runtimes supporting the task's workload type.
		// If any runtime supports the workload but all have open circuit breakers,
		// the worker cannot execute the task.
		if taskSpec.WorkloadType != "" && len(snapshot.RuntimeCapabilities) > 0 {
			hasHealthyRuntime := false
			for _, rc := range snapshot.RuntimeCapabilities {
				supportsWorkload := false
				for _, st := range rc.SupportedTaskTypes {
					if st == taskSpec.WorkloadType {
						supportsWorkload = true
						break
					}
				}
				if supportsWorkload && rc.Available &&
					(rc.Status == "" || !strings.EqualFold(rc.Status, "open")) {
					hasHealthyRuntime = true
					break
				}
			}
			if !hasHealthyRuntime {
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("no available runtime with closed circuit breaker for workload type %s", taskSpec.WorkloadType))
			}
		}

		// Check required library dependencies
		for _, dep := range execReq.LibraryDependencies {
			// This is a simplified check; in practice, this would need more sophisticated dependency resolution
			// For now, we log it as a requirement but don't fail on it
			result.SatisfiedRequirements = append(result.SatisfiedRequirements,
				fmt.Sprintf("library dependency noted: %s %s-%s", dep.Name, dep.MinVersion, dep.MaxVersion))
		}
	}

	// 5. Resource requirements evaluation
	resourceMatch := &ResourceMatchInfo{
		Details: []string{},
	}
	if taskSpec.ResourceRequirements != nil {
		rr := taskSpec.ResourceRequirements

		// CPU
		resourceMatch.CPURequired = rr.MinCPUCores
		if float64(snapshot.CPUCores) >= rr.MinCPUCores {
			resourceMatch.CPUSatisfied = true
			resourceMatch.Details = append(resourceMatch.Details,
				fmt.Sprintf("CPU cores: required %.2f, available %d âœ“", rr.MinCPUCores, snapshot.CPUCores))
		} else {
			resourceMatch.CPUSatisfied = false
			resourceMatch.Details = append(resourceMatch.Details,
				fmt.Sprintf("CPU cores: required %.2f, available %d âœ—", rr.MinCPUCores, snapshot.CPUCores))
		}

		// Memory
		resourceMatch.MemoryRequired = rr.MinMemoryBytes
		availMem := snapshot.TotalMemoryBytes
		if snapshot.AvailableMemoryBytes > 0 {
			availMem = snapshot.AvailableMemoryBytes
		}
		if availMem >= rr.MinMemoryBytes {
			resourceMatch.MemorySatisfied = true
			resourceMatch.Details = append(resourceMatch.Details,
				fmt.Sprintf("Memory: required %d bytes, available %d âœ“", rr.MinMemoryBytes, availMem))
		} else {
			resourceMatch.MemorySatisfied = false
			resourceMatch.Details = append(resourceMatch.Details,
				fmt.Sprintf("Memory: required %d bytes, available %d âœ—", rr.MinMemoryBytes, availMem))
		}

		// Disk
		resourceMatch.DiskRequired = rr.MinDiskBytes
		if rr.MinDiskBytes > 0 {
			if snapshot.AvailableDiskBytes == 0 {
				resourceMatch.DiskSatisfied = false
				resourceMatch.Details = append(resourceMatch.Details,
					fmt.Sprintf("Disk: required %d bytes, available unknown âœ—", rr.MinDiskBytes))
			} else if snapshot.AvailableDiskBytes >= rr.MinDiskBytes {
				resourceMatch.DiskSatisfied = true
				resourceMatch.Details = append(resourceMatch.Details,
					fmt.Sprintf("Disk: required %d bytes, available %d âœ“", rr.MinDiskBytes, snapshot.AvailableDiskBytes))
			} else {
				resourceMatch.DiskSatisfied = false
				resourceMatch.Details = append(resourceMatch.Details,
					fmt.Sprintf("Disk: required %d bytes, available %d âœ—", rr.MinDiskBytes, snapshot.AvailableDiskBytes))
			}
		}

		// GPU
		resourceMatch.GPURequired = rr.MinGPUCount
		if rr.MinGPUCount > 0 {
			hasGPU := len(snapshot.GPUs) > 0
			if hasGPU {
				resourceMatch.GPUSatisfied = true
				// Check VRAM if specified
				if rr.GPU != nil && rr.GPU.MinVRAMMB > 0 {
					hasEnoughVRAM := false
					for _, gpu := range snapshot.GPUs {
						vramMB := gpu.VramBytes / (1024 * 1024)
						if vramMB >= rr.GPU.MinVRAMMB {
							hasEnoughVRAM = true
							break
						}
					}
					resourceMatch.GPUVRAMRequired = rr.GPU.MinVRAMMB
					resourceMatch.GPUVRAMSatisfied = hasEnoughVRAM
				} else {
					resourceMatch.GPUSatisfied = true
				}
			} else {
				resourceMatch.GPUSatisfied = false
			}
		} else {
			resourceMatch.GPUSatisfied = true
		}

		// OS
		resourceMatch.OSSatisfied = true
		if rr.OS != "" && !strings.EqualFold(rr.OS, snapshot.OS) {
			resourceMatch.OSSatisfied = false
		}

		// Arch
		resourceMatch.ArchSatisfied = true
		if rr.Arch != "" && !strings.EqualFold(rr.Arch, snapshot.Arch) {
			resourceMatch.ArchSatisfied = false
		}

		// Overall resource match
		resourceOk := resourceMatch.CPUSatisfied && resourceMatch.MemorySatisfied &&
			resourceMatch.DiskSatisfied && resourceMatch.GPUSatisfied &&
			resourceMatch.OSSatisfied && resourceMatch.ArchSatisfied

		if !resourceOk {
			result.Compatible = false
			result.HardRequirementsMet = false
		}
	}
	result.ResourceMatch = resourceMatch

	// 6. Runtime preferences matching (soft)
	runtimeMatch := &RuntimeMatchInfo{
		SupportedTaskTypes:     snapshot.SupportedWorkloadTypes,
		SupportedWorkloadTypes: snapshot.SupportedWorkloadTypes,
	}
	if taskSpec.RuntimePreferences != nil {
		prefs := taskSpec.RuntimePreferences
		runtimeMatch.PreferredRuntimes = prefs.PreferredLanguages
		runtimeMatch.PreferredRuntimeIDs = prefs.PreferredRuntimeIDs

		// Check if worker has any preferred runtime
		if len(prefs.PreferredRuntimeIDs) > 0 {
			for _, rc := range snapshot.RuntimeCapabilities {
				for _, prefID := range prefs.PreferredRuntimeIDs {
					if rc.RuntimeId == prefID {
						runtimeMatch.MatchedPreferred = true
						break
					}
				}
				if runtimeMatch.MatchedPreferred {
					break
				}
			}
		} else if len(prefs.PreferredLanguages) > 0 {
			for _, rc := range snapshot.RuntimeCapabilities {
				for _, prefLang := range prefs.PreferredLanguages {
					if strings.EqualFold(rc.Language, prefLang) {
						runtimeMatch.MatchedPreferred = true
						break
					}
				}
				if runtimeMatch.MatchedPreferred {
					break
				}
			}
		}
	}
	result.RuntimeMatch = runtimeMatch

	// 7. Network match
	if networkMonitor != nil && taskSpec.ResourceRequirements != nil && taskSpec.ResourceRequirements.DataTransferBytes > 0 {
		health := networkMonitor.GetHealth(snapshot.WorkerID)
		networkMatch := &NetworkMatchInfo{}

		if health != nil && !health.IsStale {
			networkMatch.LatencyMs = health.LatencyMs
			networkMatch.BandwidthMBps = health.BandwidthMBps
			networkMatch.PacketLossPct = health.PacketLossPct
			networkMatch.Stale = health.IsStale

			// Check if network is unhealthy
			if health.LatencyMs > 500 || health.PacketLossPct > 20 {
				networkMatch.Unhealthy = true
				networkMatch.Explanation = fmt.Sprintf("Network unhealthy: latency %.1fms, loss %.1f%%", health.LatencyMs, health.PacketLossPct)
				result.Compatible = false
				result.HardRequirementsMet = false
				result.FailedRequirements = append(result.FailedRequirements, networkMatch.Explanation)
			} else {
				// Estimate transfer cost
				cost := networkMonitor.EstimateTransferCost(snapshot.WorkerID, taskSpec.ResourceRequirements.DataTransferBytes)
				networkMatch.TransferCostScore = cost.CostScore
				if cost.CostScore > 100 {
					networkMatch.Unhealthy = true
					result.Compatible = false
					result.HardRequirementsMet = false
					result.FailedRequirements = append(result.FailedRequirements,
						fmt.Sprintf("Network cost score %.2f exceeds threshold 100", cost.CostScore))
				}
			}
		} else {
			// No measurement or stale - use defaults with penalty
			networkMatch.Stale = true
			networkMatch.Explanation = "Using conservative default network estimates"
			if health == nil {
				networkMatch.Explanation = "No network measurements available"
			}
		}
		result.NetworkMatch = networkMatch
	}

	// 8. Host protection match
	if hostProtection != nil {
		hpMatch := &HostProtectionMatchInfo{}
		hpMatch.IsLocalWorker = (snapshot.WorkerID == LocalWorkerID)

		if hpMatch.IsLocalWorker {
			status := hostProtection.GetStatus()
			hpMatch.ThrottleLevel = status.ThrottleLevel
			if status.ThrottleLevel > 0 {
				hpMatch.ThrottleApplied = true
			}

			// Check if background allocation is allowed
			if taskSpec.ResourceRequirements != nil {
				resources := interfaces.ResourceAllocation{
					CPUPercent: int(taskSpec.ResourceRequirements.MinCPUCores),
					MemoryMB:   taskSpec.ResourceRequirements.MinMemoryBytes / (1024 * 1024),
					DiskMB:     taskSpec.ResourceRequirements.MinDiskBytes / (1024 * 1024),
					GPUCount:   taskSpec.ResourceRequirements.MinGPUCount,
				}
				hpMatch.CanAllocateBackground = hostProtection.CanAllocateBackground(resources)
				if !hpMatch.CanAllocateBackground {
					hpMatch.Explanation = "Host protection denies background allocation"
					result.Compatible = false
					result.HardRequirementsMet = false
					result.FailedRequirements = append(result.FailedRequirements, hpMatch.Explanation)
				}
			}
		} else {
			hpMatch.Explanation = "Remote worker - host protection not applied"
			hpMatch.CanAllocateBackground = true
		}
		result.HostProtectionMatch = hpMatch
	}

	// 9. Checkpoint/retry compatibility
	if taskSpec.CheckpointRetry != nil {
		if taskSpec.CheckpointRetry.Checkpointable {
			// Worker should support checkpointing if task requires it
			hasCheckpointCap := false
			for _, rc := range snapshot.RuntimeCapabilities {
				if rc.CheckpointFeatures != nil && rc.CheckpointFeatures.SupportsCheckpoint {
					hasCheckpointCap = true
					break
				}
			}
			if !hasCheckpointCap && len(snapshot.RuntimeCapabilities) > 0 {
				// Worker advertises capabilities but not checkpointing
				result.FailedRequirements = append(result.FailedRequirements,
					"task requires checkpointing but worker runtime does not support it")
				result.Compatible = false
				result.HardRequirementsMet = false
			}
		}

		// Check retryable
		if taskSpec.CheckpointRetry.Retryable && taskSpec.CheckpointRetry.MaxRetries > 0 {
			result.SatisfiedRequirements = append(result.SatisfiedRequirements,
				fmt.Sprintf("task is retryable (max retries: %d)", taskSpec.CheckpointRetry.MaxRetries))
		}
	}

	// 9. Security requirements
	if taskSpec.Security != nil {
		if taskSpec.Security.RequiredTrust != "" {
			// Check if worker runtime is trusted
			trusted := len(snapshot.RuntimeCapabilities) > 0
			if !trusted && taskSpec.Security.RequiredTrust != "untrusted" {
				result.FailedRequirements = append(result.FailedRequirements,
					fmt.Sprintf("required trust level %s not met", taskSpec.Security.RequiredTrust))
				result.Compatible = false
				result.HardRequirementsMet = false
			}
		}
	}

	// Build explanation
	result.Explanation = rce.buildExplanation(result)

	return result, nil
}

// buildExplanation creates a human-readable explanation for the compatibility decision.
func (rce *RuntimeCompatibilityEngine) buildExplanation(result *CompatibilityResult) string {
	var parts []string

	if result.Compatible {
		parts = append(parts, "Worker is compatible")
		if result.RuntimeMatch != nil && result.RuntimeMatch.MatchedPreferred {
			parts = append(parts, "preferred runtime matched")
		}
		if result.ResourceMatch != nil {
			parts = append(parts, "resources satisfied")
		}
	} else {
		parts = append(parts, "Worker is NOT compatible")
		for _, req := range result.FailedRequirements {
			parts = append(parts, fmt.Sprintf("FAILED: %s", req))
		}
	}

	if result.RuntimeMatch != nil && result.RuntimeMatch.MatchedPreferred {
		parts = append(parts, "preferred runtime matched")
	}

	if result.NetworkMatch != nil && result.NetworkMatch.Unhealthy {
		parts = append(parts, fmt.Sprintf("network issue: %s", result.NetworkMatch.Explanation))
	}

	if result.HostProtectionMatch != nil && result.HostProtectionMatch.ThrottleApplied {
		parts = append(parts, fmt.Sprintf("host throttle: %.0f%%", result.HostProtectionMatch.ThrottleLevel*100))
	}

	return strings.Join(parts, "; ")
}

// GetCachedCapabilities returns cached worker runtime capabilities.
func (rce *RuntimeCompatibilityEngine) GetCachedCapabilities(workerID string) (*WorkerRuntimeCapability, bool) {
	rce.mu.RLock()
	defer rce.mu.RUnlock()

	cap, ok := rce.cache[workerID]
	if !ok || time.Since(rce.lastRefresh) > rce.cacheTTL {
		return nil, false
	}
	return cap, true
}

// InvalidateCache clears the capability cache.
func (rce *RuntimeCompatibilityEngine) InvalidateCache() {
	rce.mu.Lock()
	defer rce.mu.Unlock()
	rce.cache = make(map[string]*WorkerRuntimeCapability)
	rce.lastRefresh = time.Time{}
}

// RefreshCache refreshes the capability cache for all workers.
func (rce *RuntimeCompatibilityEngine) RefreshCache() {
	rce.mu.Lock()
	defer rce.mu.Unlock()

	rce.cache = make(map[string]*WorkerRuntimeCapability)
	rce.lastRefresh = time.Now()

	workers := rce.server.workerRegistry.GetAllWorkers()
	for _, worker := range workers {
		worker.mu.RLock()
		cap := &WorkerRuntimeCapability{
			WorkerID:            worker.ID,
			RuntimeCapabilities: deepCopyRuntimeCapabilities(worker.RuntimeCapabilities),
			SupportedTaskTypes:  append([]string(nil), worker.SupportedWorkloadTypes...),
			WorkloadTypes:       append([]string(nil), worker.SupportedWorkloadTypes...),
			Resources: WorkerResourceSnapshot{
				WorkerID:               worker.ID,
				Status:                 worker.Status,
				CPUCores:               worker.CPUCores,
				AvailableSlots:         worker.AvailableSlots(),
				CPUUtilization:         worker.CPUUtilization,
				MemoryUtilization:      worker.MemoryUtilization,
				TotalMemoryBytes:       worker.TotalMemoryBytes,
				AvailableMemoryBytes:   worker.AvailableMemoryBytes,
				TotalDiskBytes:         worker.TotalDiskBytes,
				AvailableDiskBytes:     worker.AvailableDiskBytes,
				GPUs:                   deepCopyGPUInfos(worker.GPUs),
				OS:                     worker.OS,
				Arch:                   worker.Arch,
				MaxConcurrentTasks:     worker.MaxConcurrentTasks,
				LastHeartbeat:          worker.LastHeartbeat,
				SupportedWorkloadTypes: append([]string(nil), worker.SupportedWorkloadTypes...),
				RuntimeCapabilities:    deepCopyRuntimeCapabilities(worker.RuntimeCapabilities),
				LastUpdated:            time.Now(),
			},
			LastUpdated: time.Now(),
		}
		worker.mu.RUnlock()

		rce.cache[worker.ID] = cap
	}
}

// deepCopyGPUInfos creates a deep copy of a slice of GPUInfo pointers,
// including new backing arrays for the slice and new struct instances for
// each element, so that the returned slice is fully independent of the input.
func deepCopyGPUInfos(gpus []*v1.GPUInfo) []*v1.GPUInfo {
	if gpus == nil {
		return nil
	}
	result := make([]*v1.GPUInfo, len(gpus))
	for i, g := range gpus {
		if g == nil {
			continue
		}
		result[i] = &v1.GPUInfo{
			DeviceId:          g.DeviceId,
			Name:              g.Name,
			VramBytes:         g.VramBytes,
			ComputeCapability: g.ComputeCapability,
			DriverVersion:     g.DriverVersion,
			CudaVersion:       g.CudaVersion,
		}
	}
	return result
}

// deepCopyExecutionCapabilities creates a deep copy of a slice of
// ExecutionCapability pointers.
func deepCopyExecutionCapabilities(caps []*v1.ExecutionCapability) []*v1.ExecutionCapability {
	if caps == nil {
		return nil
	}
	result := make([]*v1.ExecutionCapability, len(caps))
	for i, c := range caps {
		if c == nil {
			continue
		}
		result[i] = &v1.ExecutionCapability{
			CapabilityId: c.CapabilityId,
			Description:  c.Description,
		}
	}
	return result
}

// deepCopyRuntimeMetadata creates a deep copy of a slice of
// RuntimeMetadata pointers.
func deepCopyRuntimeMetadata(mds []*v1.RuntimeMetadata) []*v1.RuntimeMetadata {
	if mds == nil {
		return nil
	}
	result := make([]*v1.RuntimeMetadata, len(mds))
	for i, m := range mds {
		if m == nil {
			continue
		}
		result[i] = &v1.RuntimeMetadata{
			Key:   m.Key,
			Value: m.Value,
		}
	}
	return result
}

// deepCopyResourceInfo creates a deep copy of a ResourceInfo pointer,
// including its nested GPU slice.
func deepCopyResourceInfo(r *v1.ResourceInfo) *v1.ResourceInfo {
	if r == nil {
		return nil
	}
	return &v1.ResourceInfo{
		CpuCores:             r.CpuCores,
		MemoryBytes:          r.MemoryBytes,
		DiskBytes:            r.DiskBytes,
		Gpus:                 deepCopyGPUInfos(r.Gpus),
		MaxConcurrentTasks:   r.MaxConcurrentTasks,
		AvailableMemoryBytes: r.AvailableMemoryBytes,
	}
}

// deepCopyCheckpointFeatures creates a deep copy of a CheckpointFeatures pointer.
func deepCopyCheckpointFeatures(cf *v1.CheckpointFeatures) *v1.CheckpointFeatures {
	if cf == nil {
		return nil
	}
	return &v1.CheckpointFeatures{
		SupportsCheckpoint: cf.SupportsCheckpoint,
		MaxCheckpointBytes: cf.MaxCheckpointBytes,
		CheckpointFormats:  append([]string(nil), cf.CheckpointFormats...),
	}
}

// deepCopyRuntimeCapabilities creates a deep copy of a slice of
// RuntimeCapability pointers, including all nested pointers and slices.
func deepCopyRuntimeCapabilities(caps []*v1.RuntimeCapability) []*v1.RuntimeCapability {
	if caps == nil {
		return nil
	}
	result := make([]*v1.RuntimeCapability, len(caps))
	for i, c := range caps {
		if c == nil {
			continue
		}
		result[i] = &v1.RuntimeCapability{
			RuntimeId:          c.RuntimeId,
			Language:           c.Language,
			RuntimeVersion:     c.RuntimeVersion,
			ProtocolVersion:    c.ProtocolVersion,
			SupportedTaskTypes: append([]string(nil), c.SupportedTaskTypes...),
			ExecutionCapabilities: deepCopyExecutionCapabilities(c.ExecutionCapabilities),
			SupportedOs:        append([]string(nil), c.SupportedOs...),
			SupportedArch:      append([]string(nil), c.SupportedArch...),
			Resources:          deepCopyResourceInfo(c.Resources),
			CheckpointFeatures: deepCopyCheckpointFeatures(c.CheckpointFeatures),
			Available:          c.Available,
			Status:             c.Status,
			Metadata:           deepCopyRuntimeMetadata(c.Metadata),
		}
	}
	return result
}


