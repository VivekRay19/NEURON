package worker

import (
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// getCPUUtilization returns the current host CPU utilization as a percentage
// in the range 0..100, or -1 when unavailable. The first call after startup
// returns the average since boot; subsequent calls report utilization since
// the previous heartbeat.
func getCPUUtilization() float64 {
	percents, err := cpu.Percent(0, false)
	if err != nil || len(percents) == 0 {
		return -1
	}
	return percents[0]
}

// getMemoryUtilization returns the current host memory utilization as a
// percentage in the range 0..100, or -1 when unavailable.
func getMemoryUtilization() float64 {
	vm, err := mem.VirtualMemory()
	if err != nil || vm == nil {
		return -1
	}
	return vm.UsedPercent
}
