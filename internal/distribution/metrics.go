package distribution

import (
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// CollectSystemMetrics returns the current host CPU and memory utilization.
// Unavailable values are reported as -1 so callers never treat a failed probe
// as zero load.
func CollectSystemMetrics() interfaces.SystemMetrics {
	metrics := interfaces.SystemMetrics{
		CPUPercent:    -1,
		MemoryPercent: -1,
		GPUPercent:    -1,
	}

	if percents, err := cpu.Percent(0, false); err == nil && len(percents) > 0 {
		metrics.CPUPercent = percents[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		metrics.MemoryPercent = vm.UsedPercent
	}
	return metrics
}

