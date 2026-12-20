package coordinator

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// WorkerCapabilities represents the capabilities of a worker
type WorkerCapabilities struct {
	WorkerID               string
	Hostname               string
	CPUCores               int32
	AvailableCPU           float64
	TotalMemoryMB          int64
	AvailableMemoryMB      int64
	TotalDiskMB            int64
	AvailableDiskMB        int64
	GPUInfo                []GPUInfo
	OS                     string
	Arch                   string
	MaxConcurrentTasks     int32
	AvailableSlots         int32
	CurrentLoad            float64 // 0.0 to 1.0
	SupportedWorkloadTypes []string
	AdapterCapabilities    []AdapterCapabilities
	LastUpdated            time.Time
}

// GPUInfo represents GPU information
type GPUInfo struct {
	DeviceID          int
	Name              string
	VRAMMB            int64
	ComputeCapability string
	DriverVersion     string
	CUDAVersion       string
	UtilizationPct    float64
}

// AdapterCapabilities represents adapter capabilities on a worker
type AdapterCapabilities struct {
	AdapterID              string
	AdapterName            string
	SupportedWorkloadTypes []string
	Enabled                bool
	Trusted                bool
}

// ClusterCapacity represents the total capacity of the cluster
type ClusterCapacity struct {
	TotalWorkers         int
	OnlineWorkers        int
	TotalCPUCores        int
	AvailableCPUCores    float64
	TotalMemoryMB        int64
	AvailableMemoryMB    int64
	TotalDiskMB          int64
	AvailableDiskMB      int64
	TotalGPUs            int
	TotalGPUVRAMMB       int64
	AvailableGPUVRAMMB   int64
	TotalSlots           int
	AvailableSlots       int
	WorkloadTypeCapacity map[string]int
	ByOS                 map[string]int
	ByArch               map[string]int
	LastUpdated          time.Time
}

// WorkerCapabilityMatcher matches workloads to worker capabilities
type WorkerCapabilityMatcher struct {
	mu          sync.RWMutex
	server      *Server
	cache       map[string]*WorkerCapabilities
	cacheTTL    time.Duration
	lastRefresh time.Time
}

// NewWorkerCapabilityMatcher creates a new worker capability matcher
func NewWorkerCapabilityMatcher(server *Server) *WorkerCapabilityMatcher {
	return &WorkerCapabilityMatcher{
		server:   server,
		cache:    make(map[string]*WorkerCapabilities),
		cacheTTL: 30 * time.Second,
	}
}

// GetWorkerCapabilities returns capabilities for a specific worker
func (wcm *WorkerCapabilityMatcher) GetWorkerCapabilities(ctx context.Context, workerID string) (*WorkerCapabilities, bool) {
	wcm.mu.RLock()
	if cached, ok := wcm.cache[workerID]; ok && time.Since(wcm.lastRefresh) < wcm.cacheTTL {
		wcm.mu.RUnlock()
		return cached, true
	}
	wcm.mu.RUnlock()

	wcm.mu.Lock()
	defer wcm.mu.Unlock()

	// Double-check after acquiring lock
	if cached, ok := wcm.cache[workerID]; ok && time.Since(wcm.lastRefresh) < wcm.cacheTTL {
		return cached, true
	}

	worker, exists := wcm.server.workerRegistry.GetWorker(workerID)
	if !exists {
		return nil, false
	}

	caps := wcm.buildWorkerCapabilities(worker)
	wcm.cache[workerID] = caps
	wcm.lastRefresh = time.Now()

	return caps, true
}

// buildWorkerCapabilities builds capabilities from worker registry data
func (wcm *WorkerCapabilityMatcher) buildWorkerCapabilities(worker *Worker) *WorkerCapabilities {
	worker.mu.RLock()
	defer worker.mu.RUnlock()

	// Convert bytes to MB for backward compatibility
	totalMemoryMB := worker.TotalMemoryBytes / (1024 * 1024)
	if totalMemoryMB == 0 {
		// Fallback: estimate from CPU cores (rough heuristic: 1GB per core)
		totalMemoryMB = int64(worker.CPUCores) * 1024
	}
	availableMemoryMB := int64(float64(totalMemoryMB) * (1.0 - worker.MemoryUtilization))
	if worker.AvailableMemoryBytes > 0 {
		availableMemoryMB = worker.AvailableMemoryBytes / (1024 * 1024)
	}

	totalDiskMB := worker.TotalDiskBytes / (1024 * 1024)
	if totalDiskMB == 0 {
		// Fallback
		totalDiskMB = 102400
	}
	availableDiskMB := int64(float64(totalDiskMB) * 0.8)
	if worker.AvailableDiskBytes > 0 {
		availableDiskMB = worker.AvailableDiskBytes / (1024 * 1024)
	}

	os := worker.OS
	if os == "" {
		os = "unknown"
	}
	arch := worker.Arch
	if arch == "" {
		arch = "unknown"
	}

	// Build GPU info
	var gpuInfo []GPUInfo
	totalGPUVRAMMB := int64(0)
	for _, gpu := range worker.GPUs {
		vramMB := gpu.VramBytes / (1024 * 1024)
		totalGPUVRAMMB += vramMB
		gpuInfo = append(gpuInfo, GPUInfo{
			DeviceID:          int(gpu.DeviceId),
			Name:              gpu.Name,
			VRAMMB:            vramMB,
			ComputeCapability: gpu.ComputeCapability,
			DriverVersion:     gpu.DriverVersion,
			CUDAVersion:       gpu.CudaVersion,
			UtilizationPct:    0, // Would come from worker if reported
		})
	}

	// Build adapter capabilities
	var adapterCaps []AdapterCapabilities
	for _, ac := range worker.AdapterCapabilities {
		adapterCaps = append(adapterCaps, AdapterCapabilities{
			AdapterID:              ac.AdapterId,
			AdapterName:            ac.AdapterName,
			SupportedWorkloadTypes: ac.SupportedWorkloadTypes,
			Enabled:                ac.Enabled,
			Trusted:                ac.Trusted,
		})
	}

	caps := &WorkerCapabilities{
		WorkerID:               worker.ID,
		Hostname:               worker.Hostname,
		CPUCores:               worker.CPUCores,
		AvailableCPU:           float64(worker.CPUCores) * (1.0 - worker.CPUUtilization),
		TotalMemoryMB:          totalMemoryMB,
		AvailableMemoryMB:      availableMemoryMB,
		TotalDiskMB:            totalDiskMB,
		AvailableDiskMB:        availableDiskMB,
		GPUInfo:                gpuInfo,
		OS:                     os,
		Arch:                   arch,
		MaxConcurrentTasks:     worker.MaxConcurrentTasks,
		AvailableSlots:         worker.AvailableSlots(),
		CurrentLoad:            (worker.CPUUtilization + worker.MemoryUtilization) / 2.0,
		SupportedWorkloadTypes: worker.SupportedWorkloadTypes,
		AdapterCapabilities:    adapterCaps,
		LastUpdated:            time.Now(),
	}

	return caps
}

// FilterCompatibleWorkers returns workers that meet the resource requirements
func (wcm *WorkerCapabilityMatcher) FilterCompatibleWorkers(
	ctx context.Context,
	requirements adapter.ResourceRequirements,
) []string {
	workers := wcm.server.workerRegistry.GetAllWorkers()
	var compatible []string

	for _, w := range workers {
		w.mu.RLock()
		if w.Status != WorkerStatusOnline {
			w.mu.RUnlock()
			continue
		}

		if w.AvailableSlots() <= 0 {
			w.mu.RUnlock()
			continue
		}

		// Check CPU
		if float64(w.CPUCores) < requirements.CPUCores {
			w.mu.RUnlock()
			continue
		}

		// Check memory - use actual worker memory
		workerTotalMemoryBytes := w.TotalMemoryBytes
		if workerTotalMemoryBytes == 0 {
			// Fallback estimate
			workerTotalMemoryBytes = int64(w.CPUCores) * 1024 * 1024 * 1024 // 1GB per core
		}
		if workerTotalMemoryBytes < requirements.MemoryBytes {
			w.mu.RUnlock()
			continue
		}

		// Check disk - use actual worker disk
		workerTotalDiskBytes := w.TotalDiskBytes
		if workerTotalDiskBytes == 0 {
			workerTotalDiskBytes = 100 * 1024 * 1024 * 1024 // 100GB default
		}
		if workerTotalDiskBytes < requirements.DiskBytes {
			w.mu.RUnlock()
			continue
		}

		// Check GPU
		if requirements.GPUCount > 0 {
			hasGPU := len(w.GPUs) > 0
			if !hasGPU {
				w.mu.RUnlock()
				continue
			}
			// Check if GPU has enough VRAM
			if requirements.GPURequirements != nil && requirements.GPURequirements.MinVRAMMB > 0 {
				hasEnoughVRAM := false
				for _, gpu := range w.GPUs {
					vramMB := gpu.VramBytes / (1024 * 1024)
					if vramMB >= requirements.GPURequirements.MinVRAMMB {
						hasEnoughVRAM = true
						break
					}
				}
				if !hasEnoughVRAM {
					w.mu.RUnlock()
					continue
				}
			}
		}

		// Check OS
		if len(requirements.OS) > 0 && w.OS != requirements.OS {
			w.mu.RUnlock()
			continue
		}

		// Check Arch
		if len(requirements.Arch) > 0 && w.Arch != requirements.Arch {
			w.mu.RUnlock()
			continue
		}

		w.mu.RUnlock()
		compatible = append(compatible, w.ID)
	}

	return compatible
}

// Network-aware filtering thresholds. These deliberately reject only clearly
// unusable links; workers without measurements are kept and ranked using the
// monitor's default estimates.
const (
	maxNetworkLatencyMs  = 500.0
	maxNetworkPacketLoss = 20.0
	maxNetworkCostScore  = 100.0
)

// FilterCompatibleWorkersWithNetwork returns workers that meet the resource
// requirements, ordered from lowest to highest estimated transfer cost for the
// given payload size. Workers with stale measurements are ranked using the
// monitor defaults; only links with extreme latency, packet loss, or cost are
// excluded.
func (wcm *WorkerCapabilityMatcher) FilterCompatibleWorkersWithNetwork(
	ctx context.Context,
	requirements adapter.ResourceRequirements,
	dataSizeBytes int64,
	networkMonitor interfaces.NetworkMonitor,
) []string {
	compatible := wcm.FilterCompatibleWorkers(ctx, requirements)
	if networkMonitor == nil || dataSizeBytes <= 0 || len(compatible) < 2 {
		return compatible
	}

	type scoredWorker struct {
		id   string
		cost float64
	}

	scored := make([]scoredWorker, 0, len(compatible))
	for _, workerID := range compatible {
		health := networkMonitor.GetHealth(workerID)
		if health != nil && !health.IsStale {
			if health.LatencyMs > maxNetworkLatencyMs || health.PacketLossPct > maxNetworkPacketLoss {
				continue
			}
		}

		cost := networkMonitor.EstimateTransferCost(workerID, dataSizeBytes)
		if math.IsNaN(cost.CostScore) || math.IsInf(cost.CostScore, 0) || cost.CostScore > maxNetworkCostScore {
			continue
		}
		scored = append(scored, scoredWorker{id: workerID, cost: cost.CostScore})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].cost == scored[j].cost {
			return scored[i].id < scored[j].id
		}
		return scored[i].cost < scored[j].cost
	})

	result := make([]string, len(scored))
	for i, worker := range scored {
		result[i] = worker.id
	}
	return result
}

// GetClusterCapacity returns the total cluster capacity
func (wcm *WorkerCapabilityMatcher) GetClusterCapacity(ctx context.Context) *ClusterCapacity {
	workers := wcm.server.workerRegistry.GetAllWorkers()

	capacity := &ClusterCapacity{
		WorkloadTypeCapacity: make(map[string]int),
		ByOS:                 make(map[string]int),
		ByArch:               make(map[string]int),
		LastUpdated:          time.Now(),
	}

	for _, w := range workers {
		w.mu.RLock()
		if w.Status == WorkerStatusOnline {
			capacity.OnlineWorkers++
			capacity.TotalCPUCores += int(w.CPUCores)
			capacity.AvailableCPUCores += float64(w.CPUCores) * (1.0 - w.CPUUtilization)

			// Use actual memory from worker
			totalMemMB := w.TotalMemoryBytes / (1024 * 1024)
			if totalMemMB == 0 {
				totalMemMB = int64(w.CPUCores) * 1024 // 1GB per core estimate
			}
			capacity.TotalMemoryMB += totalMemMB
			availMemMB := int64(float64(totalMemMB) * (1.0 - w.MemoryUtilization))
			if w.AvailableMemoryBytes > 0 {
				availMemMB = w.AvailableMemoryBytes / (1024 * 1024)
			}
			capacity.AvailableMemoryMB += availMemMB

			// Use actual disk from worker
			totalDiskMB := w.TotalDiskBytes / (1024 * 1024)
			if totalDiskMB == 0 {
				totalDiskMB = 102400 // 100GB default
			}
			capacity.TotalDiskMB += totalDiskMB
			availDiskMB := int64(float64(totalDiskMB) * 0.8)
			if w.AvailableDiskBytes > 0 {
				availDiskMB = w.AvailableDiskBytes / (1024 * 1024)
			}
			capacity.AvailableDiskMB += availDiskMB

			capacity.TotalSlots += int(w.MaxConcurrentTasks)
			capacity.AvailableSlots += int(w.AvailableSlots())

			// Count GPUs
			for _, gpu := range w.GPUs {
				capacity.TotalGPUs++
				vramMB := gpu.VramBytes / (1024 * 1024)
				capacity.TotalGPUVRAMMB += vramMB
				capacity.AvailableGPUVRAMMB += vramMB // Simplified: assume all VRAM available
			}

			os := w.OS
			if os == "" {
				os = "unknown"
			}
			arch := w.Arch
			if arch == "" {
				arch = "unknown"
			}
			capacity.ByOS[os]++
			capacity.ByArch[arch]++
		}
		capacity.TotalWorkers++
		w.mu.RUnlock()
	}

	return capacity
}

// CanScheduleWorkload checks if a workload can be scheduled on the cluster
func (wcm *WorkerCapabilityMatcher) CanScheduleWorkload(
	ctx context.Context,
	workloadType string,
	requirements adapter.ResourceRequirements,
) (bool, []string) {
	compatible := wcm.FilterCompatibleWorkers(ctx, requirements)
	return len(compatible) > 0, compatible
}

// GetCompatibleWorkers returns workers compatible with a workload
func (wcm *WorkerCapabilityMatcher) GetCompatibleWorkers(
	ctx context.Context,
	workloadType string,
	requirements adapter.ResourceRequirements,
) []*WorkerCapabilities {
	compatibleIDs := wcm.FilterCompatibleWorkers(ctx, requirements)
	var results []*WorkerCapabilities

	for _, id := range compatibleIDs {
		if caps, ok := wcm.GetWorkerCapabilities(ctx, id); ok {
			results = append(results, caps)
		}
	}

	return results
}

// InvalidateCache clears the capability cache
func (wcm *WorkerCapabilityMatcher) InvalidateCache() {
	wcm.mu.Lock()
	defer wcm.mu.Unlock()
	wcm.cache = make(map[string]*WorkerCapabilities)
	wcm.lastRefresh = time.Time{}
}

