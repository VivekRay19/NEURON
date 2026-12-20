package distribution

import (
	"math"
	"runtime"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/rs/zerolog/log"
	"github.com/shirou/gopsutil/v4/mem"
)

// HostProtectionConfig holds host protection configuration
type HostProtectionConfig struct {
	ReservedCPUPercent         int     `json:"reserved_cpu_percent"`
	ReservedMemoryMB           int64   `json:"reserved_memory_mb"`
	ReservedGPUMB              int64   `json:"reserved_gpu_mb"`
	MaxBackgroundCPUPercent    float64 `json:"max_background_cpu_percent"`
	MaxBackgroundMemoryPercent float64 `json:"max_background_memory_percent"`
	ForegroundThresholdCPU     float64 `json:"foreground_threshold_cpu"`
	ForegroundThresholdMem     float64 `json:"foreground_threshold_mem"`
	ThrottleCooldownSec        int     `json:"throttle_cooldown_sec"`
	MinThrottleLevel           float64 `json:"min_throttle_level"`
	MaxThrottleLevel           float64 `json:"max_throttle_level"`
}

// DefaultHostProtectionConfig returns default host protection config
func DefaultHostProtectionConfig() *HostProtectionConfig {
	return &HostProtectionConfig{
		ReservedCPUPercent:         30,
		ReservedMemoryMB:           2048,
		ReservedGPUMB:              1024,
		MaxBackgroundCPUPercent:    50,
		MaxBackgroundMemoryPercent: 60,
		ForegroundThresholdCPU:     10.0,
		ForegroundThresholdMem:     5.0,
		ThrottleCooldownSec:        30,
		MinThrottleLevel:           0.0,
		MaxThrottleLevel:           1.0,
	}
}

// HostProtectionImpl implements the HostProtection interface
type HostProtectionImpl struct {
	mu                 sync.RWMutex
	config             *HostProtectionConfig
	currentMetrics     interfaces.SystemMetrics
	throttleLevel      float64
	lastThrottleChange time.Time
	foregroundApp      string
	systemInfo         *SystemInfo
}

// SystemInfo holds static system information
type SystemInfo struct {
	TotalMemoryMB int64
	TotalGPUMB    int64
	NumCPU        int
}

// NewHostProtection creates a new host protection instance
func NewHostProtection(config *HostProtectionConfig) *HostProtectionImpl {
	if config == nil {
		config = DefaultHostProtectionConfig()
	}
	sanitized := sanitizeHostProtectionConfig(*config)
	config = &sanitized

	hp := &HostProtectionImpl{
		config:             config,
		throttleLevel:      config.MinThrottleLevel,
		lastThrottleChange: time.Now(),
		systemInfo:         getSystemInfo(),
	}

	log.Info().
		Int("reserved_cpu_percent", config.ReservedCPUPercent).
		Int64("reserved_memory_mb", config.ReservedMemoryMB).
		Int64("reserved_gpu_mb", config.ReservedGPUMB).
		Msg("Host protection initialized")

	return hp
}

// sanitizeHostProtectionConfig clamps a configuration into supported ranges.
// It also protects the throttle calculation from NaN/Inf values coming from
// persisted settings or the UI.
func sanitizeHostProtectionConfig(config HostProtectionConfig) HostProtectionConfig {
	defaults := DefaultHostProtectionConfig()

	if config.ReservedCPUPercent < 0 {
		config.ReservedCPUPercent = 0
	}
	if config.ReservedCPUPercent > 100 {
		config.ReservedCPUPercent = 100
	}
	if config.ReservedMemoryMB < 0 {
		config.ReservedMemoryMB = 0
	}
	if config.ReservedGPUMB < 0 {
		config.ReservedGPUMB = 0
	}

	config.MaxBackgroundCPUPercent = clampPercent(config.MaxBackgroundCPUPercent)
	if config.MaxBackgroundCPUPercent == 0 {
		config.MaxBackgroundCPUPercent = defaults.MaxBackgroundCPUPercent
	}
	config.MaxBackgroundMemoryPercent = clampPercent(config.MaxBackgroundMemoryPercent)
	if config.MaxBackgroundMemoryPercent == 0 {
		config.MaxBackgroundMemoryPercent = defaults.MaxBackgroundMemoryPercent
	}

	if math.IsNaN(config.ForegroundThresholdCPU) || math.IsInf(config.ForegroundThresholdCPU, 0) || config.ForegroundThresholdCPU <= 0 {
		config.ForegroundThresholdCPU = defaults.ForegroundThresholdCPU
	}
	if math.IsNaN(config.ForegroundThresholdMem) || math.IsInf(config.ForegroundThresholdMem, 0) || config.ForegroundThresholdMem <= 0 {
		config.ForegroundThresholdMem = defaults.ForegroundThresholdMem
	}

	if config.ThrottleCooldownSec <= 0 {
		config.ThrottleCooldownSec = defaults.ThrottleCooldownSec
	}

	config.MinThrottleLevel = clampUnit(config.MinThrottleLevel)
	config.MaxThrottleLevel = clampUnit(config.MaxThrottleLevel)
	if math.IsNaN(config.MinThrottleLevel) || math.IsInf(config.MinThrottleLevel, 0) {
		config.MinThrottleLevel = defaults.MinThrottleLevel
	}
	if math.IsNaN(config.MaxThrottleLevel) || math.IsInf(config.MaxThrottleLevel, 0) || config.MaxThrottleLevel == 0 {
		config.MaxThrottleLevel = defaults.MaxThrottleLevel
	}
	if config.MinThrottleLevel > config.MaxThrottleLevel {
		config.MinThrottleLevel = config.MaxThrottleLevel
	}

	return config
}

func clampPercent(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func clampUnit(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// getSystemInfo retrieves static system information
func getSystemInfo() *SystemInfo {
	info := &SystemInfo{
		NumCPU: runtime.NumCPU(),
	}

	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		info.TotalMemoryMB = int64(vm.Total / (1024 * 1024))
	}
	if info.TotalMemoryMB <= 0 {
		// Keep a conservative fallback for platforms where memory information
		// is unavailable.
		info.TotalMemoryMB = 16384
	}

	return info
}

// GetConfig returns a copy of the current host protection configuration.
func (hp *HostProtectionImpl) GetConfig() HostProtectionConfig {
	hp.mu.RLock()
	defer hp.mu.RUnlock()
	return *hp.config
}

// UpdateConfig replaces the host protection configuration after validating
// and clamping it. The current throttle level is recalculated immediately.
func (hp *HostProtectionImpl) UpdateConfig(config HostProtectionConfig) {
	sanitized := sanitizeHostProtectionConfig(config)
	hp.mu.Lock()
	defer hp.mu.Unlock()
	hp.config = &sanitized
	if hp.throttleLevel < sanitized.MinThrottleLevel {
		hp.throttleLevel = sanitized.MinThrottleLevel
	}
	if hp.throttleLevel > sanitized.MaxThrottleLevel {
		hp.throttleLevel = sanitized.MaxThrottleLevel
	}
	hp.updateThrottleLevel()
}

// GetMetrics returns the most recently observed system metrics.
func (hp *HostProtectionImpl) GetMetrics() interfaces.SystemMetrics {
	hp.mu.RLock()
	defer hp.mu.RUnlock()
	return hp.currentMetrics
}

// GetSystemInfo returns static host information.
func (hp *HostProtectionImpl) GetSystemInfo() SystemInfo {
	hp.mu.RLock()
	defer hp.mu.RUnlock()
	return *hp.systemInfo
}

// UpdateMetrics updates the current system metrics and recalculates throttle level
func (hp *HostProtectionImpl) UpdateMetrics(m interfaces.SystemMetrics) {
	hp.mu.Lock()
	defer hp.mu.Unlock()

	hp.currentMetrics = interfaces.SystemMetrics{
		CPUPercent:    normalizeMetric(m.CPUPercent),
		MemoryPercent: normalizeMetric(m.MemoryPercent),
		GPUPercent:    normalizeMetric(m.GPUPercent),
	}
	hp.updateThrottleLevel()
	hp.detectForegroundApp()
}

// normalizeMetric preserves -1 ("unavailable") and clamps all other values to
// 0..100. NaN/Inf values are treated as unavailable so they can never poison
// throttle calculations.
func normalizeMetric(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return -1
	}
	if v == -1 {
		return -1
	}
	return clampPercent(v)
}

// GetStatus returns the current host protection status
func (hp *HostProtectionImpl) GetStatus() interfaces.HostProtectionStatus {
	hp.mu.RLock()
	defer hp.mu.RUnlock()

	// Calculate pressure thresholds
	cpuThreshold := float64(100 - hp.config.ReservedCPUPercent)

	// Memory threshold: reserved memory + background allowance of the
	// remaining capacity.
	memThreshold := hp.memoryThresholdPercent()

	cpuPressure := hp.currentMetrics.CPUPercent > cpuThreshold
	memPressure := hp.currentMetrics.MemoryPercent > memThreshold
	gpuPressure := hp.currentMetrics.GPUPercent > 80.0 // Default GPU threshold

	return interfaces.HostProtectionStatus{
		CPUPressure:    cpuPressure,
		MemoryPressure: memPressure,
		GPUPressure:    gpuPressure,
		ForegroundApp:  hp.foregroundApp,
		ThrottleLevel:  hp.throttleLevel,
	}
}

// updateThrottleLevel calculates and updates the throttle level based on resource pressure
// Implements hysteresis: only changes throttle if sustained for cooldown period
func (hp *HostProtectionImpl) updateThrottleLevel() {
	now := time.Now()
	cooldown := time.Duration(hp.config.ThrottleCooldownSec) * time.Second

	// Calculate pressure levels (0.0 to 1.0)
	cpuThreshold := float64(100 - hp.config.ReservedCPUPercent)

	// Memory threshold: same calculation as GetStatus
	memThreshold := hp.memoryThresholdPercent()

	cpuPressure := 0.0
	if cpuThreshold > 0 {
		cpuPressure = (hp.currentMetrics.CPUPercent - cpuThreshold) / (100.0 - cpuThreshold)
		if cpuPressure < 0 {
			cpuPressure = 0
		}
		if cpuPressure > 1.0 {
			cpuPressure = 1.0
		}
	}

	memPressure := 0.0
	if memThreshold > 0 && memThreshold < 100.0 {
		memPressure = (hp.currentMetrics.MemoryPercent - memThreshold) / (100.0 - memThreshold)
		if memPressure < 0 {
			memPressure = 0
		}
		if memPressure > 1.0 {
			memPressure = 1.0
		}
	}

	gpuPressure := 0.0
	if hp.currentMetrics.GPUPercent > 80.0 {
		gpuPressure = (hp.currentMetrics.GPUPercent - 80.0) / 20.0
		if gpuPressure > 1.0 {
			gpuPressure = 1.0
		}
	}

	// Overall pressure is the maximum of individual pressures
	overallPressure := cpuPressure
	if memPressure > overallPressure {
		overallPressure = memPressure
	}
	if gpuPressure > overallPressure {
		overallPressure = gpuPressure
	}

	// Calculate target throttle level
	targetThrottle := hp.config.MinThrottleLevel + overallPressure*(hp.config.MaxThrottleLevel-hp.config.MinThrottleLevel)

	// Hysteresis: only change throttle if cooldown has passed or pressure increased significantly
	shouldChange := false
	if targetThrottle > hp.throttleLevel {
		// Increasing throttle - always allow immediate increase for safety
		shouldChange = true
	} else if targetThrottle < hp.throttleLevel {
		// Decreasing throttle - require cooldown period
		if now.Sub(hp.lastThrottleChange) >= cooldown {
			shouldChange = true
		}
	}

	if shouldChange {
		hp.throttleLevel = targetThrottle
		hp.lastThrottleChange = now
		log.Debug().
			Float64("cpu_pressure", cpuPressure).
			Float64("mem_pressure", memPressure).
			Float64("gpu_pressure", gpuPressure).
			Float64("overall_pressure", overallPressure).
			Float64("throttle_level", hp.throttleLevel).
			Msg("Throttle level updated")
	}
}

// memoryThresholdPercent returns the memory utilization percentage above
// which the host is considered under pressure.
func (hp *HostProtectionImpl) memoryThresholdPercent() float64 {
	if hp.systemInfo == nil || hp.systemInfo.TotalMemoryMB <= 0 {
		return 100.0 - hp.config.MaxBackgroundMemoryPercent
	}
	availableForBackground := float64(hp.systemInfo.TotalMemoryMB-hp.config.ReservedMemoryMB) * hp.config.MaxBackgroundMemoryPercent / 100.0
	if availableForBackground < 0 {
		availableForBackground = 0
	}
	totalUsable := float64(hp.config.ReservedMemoryMB) + availableForBackground
	threshold := totalUsable / float64(hp.systemInfo.TotalMemoryMB) * 100.0
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 100 {
		threshold = 100
	}
	return threshold
}

// detectForegroundApp detects the foreground application using platform-specific APIs
func (hp *HostProtectionImpl) detectForegroundApp() {
	if runtime.GOOS == "windows" {
		hp.foregroundApp = detectForegroundAppWindows()
	} else {
		// On non-Windows, we can't easily detect foreground app without X11/Wayland APIs
		// For now, leave empty
		hp.foregroundApp = ""
	}
}

// CanAllocateBackground checks if background workload allocation is allowed
func (hp *HostProtectionImpl) CanAllocateBackground(resources interfaces.ResourceAllocation) bool {
	status := hp.GetStatus()

	// If any pressure detected, deny allocation
	if status.CPUPressure || status.MemoryPressure || status.GPUPressure {
		log.Debug().
			Bool("cpu_pressure", status.CPUPressure).
			Bool("mem_pressure", status.MemoryPressure).
			Bool("gpu_pressure", status.GPUPressure).
			Msg("Background allocation denied due to resource pressure")
		return false
	}

	// Check if requested resources exceed available background capacity
	availableCPU := float64(100 - hp.config.ReservedCPUPercent)
	availableMemMB := float64(hp.systemInfo.TotalMemoryMB - hp.config.ReservedMemoryMB)

	if float64(resources.CPUPercent) > availableCPU*hp.config.MaxBackgroundCPUPercent/100 {
		log.Debug().
			Int("requested_cpu", resources.CPUPercent).
			Float64("available_cpu", availableCPU).
			Msg("Background allocation denied: CPU exceeds background limit")
		return false
	}

	if float64(resources.MemoryMB) > availableMemMB*hp.config.MaxBackgroundMemoryPercent/100 {
		log.Debug().
			Int64("requested_mem_mb", resources.MemoryMB).
			Float64("available_mem_mb", availableMemMB).
			Msg("Background allocation denied: Memory exceeds background limit")
		return false
	}

	return true
}

// GetReservation returns the reserved capacity for the scheduler
func (hp *HostProtectionImpl) GetReservation() interfaces.ResourceAllocation {
	return interfaces.ResourceAllocation{
		CPUPercent:         hp.config.ReservedCPUPercent,
		MemoryMB:           hp.config.ReservedMemoryMB,
		DiskMB:             10240, // 10GB default disk reservation
		GPUCount:           0,
		MaxConcurrentTasks: 2,
	}
}

