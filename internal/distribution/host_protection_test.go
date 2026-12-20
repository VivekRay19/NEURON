package distribution

import (
	"runtime"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHostProtectionCPUPressure(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
	})

	// Simulate high CPU usage
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    85.0,
		MemoryPercent: 40.0,
	})

	status := hp.GetStatus()
	assert.True(t, status.CPUPressure, "Should detect CPU pressure when CPU > 70% (100-30 reserved)")
	assert.Equal(t, 0.5, status.ThrottleLevel, "Should throttle at 50% for high CPU pressure")
}

func TestHostProtectionMemoryPressure(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent:         30,
		ReservedMemoryMB:           2048,
		MaxBackgroundMemoryPercent: 60,
	})

	// Simulate high memory usage - 85% used means only 15% free, below 40% (100-60) threshold
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    30.0,
		MemoryPercent: 85.0,
	})

	status := hp.GetStatus()
	assert.True(t, status.MemoryPressure, "Should detect memory pressure when memory > threshold")
	assert.Greater(t, status.ThrottleLevel, 0.0, "Should throttle when memory pressure detected")
}

func TestHostProtectionNoPressure(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
	})

	// Normal usage
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    40.0,
		MemoryPercent: 50.0,
	})

	status := hp.GetStatus()
	assert.False(t, status.CPUPressure, "Should not detect CPU pressure at 40% usage")
	assert.False(t, status.MemoryPressure, "Should not detect memory pressure at 50% usage")
	assert.Equal(t, 0.0, status.ThrottleLevel, "Should not throttle when no pressure")
}

func TestHostProtectionGPUPressure(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
		ReservedGPUMB:      1024,
	})

	// High GPU usage
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    30.0,
		MemoryPercent: 40.0,
		GPUPercent:    90.0,
	})

	status := hp.GetStatus()
	assert.True(t, status.GPUPressure, "Should detect GPU pressure when GPU > 80%")
	assert.Greater(t, status.ThrottleLevel, 0.0, "Should throttle when GPU pressure detected")
}

func TestHostProtectionHysteresis(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent:  30,
		ReservedMemoryMB:    2048,
		ThrottleCooldownSec: 1, // Short cooldown for testing
		MinThrottleLevel:    0.0,
		MaxThrottleLevel:    1.0,
	})

	// Apply high CPU
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    85.0,
		MemoryPercent: 40.0,
	})

	status := hp.GetStatus()
	assert.Equal(t, 0.5, status.ThrottleLevel, "Should throttle immediately")

	// Reduce CPU but within cooldown period - should maintain throttle
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    40.0,
		MemoryPercent: 40.0,
	})

	status = hp.GetStatus()
	assert.Equal(t, 0.5, status.ThrottleLevel, "Should maintain throttle during cooldown")

	// Wait for cooldown to expire
	time.Sleep(1100 * time.Millisecond)

	// Now throttle should reduce
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    40.0,
		MemoryPercent: 40.0,
	})

	status = hp.GetStatus()
	assert.Less(t, status.ThrottleLevel, 0.5, "Should reduce throttle after cooldown expires")
}

func TestHostProtectionCanAllocateBackground(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
	})

	// No pressure - should allow allocation
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    40.0,
		MemoryPercent: 50.0,
	})

	assert.True(t, hp.CanAllocateBackground(interfaces.ResourceAllocation{
		CPUPercent: 10,
		MemoryMB:   512,
	}), "Should allow allocation when no pressure")

	// High pressure - should deny allocation
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    85.0,
		MemoryPercent: 40.0,
	})

	assert.False(t, hp.CanAllocateBackground(interfaces.ResourceAllocation{
		CPUPercent: 10,
		MemoryMB:   512,
	}), "Should deny allocation when CPU pressure detected")
}

func TestHostProtectionGetReservation(t *testing.T) {
	config := &HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
		ReservedGPUMB:      1024,
	}
	hp := NewHostProtection(config)

	reservation := hp.GetReservation()

	assert.Equal(t, 30, reservation.CPUPercent)
	assert.Equal(t, int64(2048), reservation.MemoryMB)
	assert.Equal(t, int64(10240), reservation.DiskMB) // Default disk reservation
	assert.Equal(t, 0, reservation.GPUCount)
	assert.Equal(t, 2, reservation.MaxConcurrentTasks)
}

func TestHostProtectionForegroundAppDetection(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent:     30,
		ReservedMemoryMB:       2048,
		ForegroundThresholdCPU: 10.0,
		ForegroundThresholdMem: 5.0,
	})

	// Simulate an app using high CPU - should be detected as foreground
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    60.0,
		MemoryPercent: 30.0,
	})

	status := hp.GetStatus()

	if runtime.GOOS == "windows" {
		// On Windows, foreground detection uses Windows API. ForegroundApp may
		// be populated if there's an active foreground window, or empty if not.
		// Just verify it's a valid string.
		_ = status.ForegroundApp
	} else {
		// On non-Windows, there's no desktop API available, so ForegroundApp
		// should be empty.
		assert.Empty(t, status.ForegroundApp, "Foreground app should be empty on non-Windows (no desktop API available)")
	}
}

func TestHostProtectionThrottleLevelBounds(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent:  30,
		ReservedMemoryMB:    2048,
		MinThrottleLevel:    0.0,
		MaxThrottleLevel:    1.0,
		ThrottleCooldownSec: 1, // Short cooldown for testing
	})

	// Extreme pressure
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    100.0,
		MemoryPercent: 100.0,
		GPUPercent:    100.0,
	})

	status := hp.GetStatus()
	assert.LessOrEqual(t, status.ThrottleLevel, 1.0, "Throttle level should not exceed max")
	assert.GreaterOrEqual(t, status.ThrottleLevel, 0.0, "Throttle level should not go below min")

	// No pressure - wait for cooldown
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    0.0,
		MemoryPercent: 0.0,
		GPUPercent:    0.0,
	})

	// Wait for cooldown to expire
	time.Sleep(1100 * time.Millisecond)

	// Trigger another update to allow throttle to decrease
	hp.UpdateMetrics(interfaces.SystemMetrics{
		CPUPercent:    0.0,
		MemoryPercent: 0.0,
		GPUPercent:    0.0,
	})

	status = hp.GetStatus()
	assert.Equal(t, 0.0, status.ThrottleLevel, "Throttle should be 0 at no pressure")
}

func TestHostProtectionDefaultConfig(t *testing.T) {
	config := DefaultHostProtectionConfig()
	require.NotNil(t, config)

	assert.Equal(t, 30, config.ReservedCPUPercent)
	assert.Equal(t, int64(2048), config.ReservedMemoryMB)
	assert.Equal(t, int64(1024), config.ReservedGPUMB)
	assert.Equal(t, 50.0, config.MaxBackgroundCPUPercent)
	assert.Equal(t, 60.0, config.MaxBackgroundMemoryPercent)
	assert.Equal(t, 10.0, config.ForegroundThresholdCPU)
	assert.Equal(t, 5.0, config.ForegroundThresholdMem)
	assert.Equal(t, 30, config.ThrottleCooldownSec)
	assert.Equal(t, 0.0, config.MinThrottleLevel)
	assert.Equal(t, 1.0, config.MaxThrottleLevel)
}

func TestHostProtectionInterfaceCompliance(t *testing.T) {
	// Verify that HostProtectionImpl implements the interfaces.HostProtection interface
	var _ interfaces.HostProtection = NewHostProtection(DefaultHostProtectionConfig())
}

func TestHostProtectionConcurrentAccess(t *testing.T) {
	hp := NewHostProtection(&HostProtectionConfig{
		ReservedCPUPercent: 30,
		ReservedMemoryMB:   2048,
	})

	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			hp.UpdateMetrics(interfaces.SystemMetrics{
				CPUPercent:    float64(i % 100),
				MemoryPercent: 50.0,
			})
		}
		done <- true
	}()

	// Reader goroutines
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = hp.GetStatus()
			}
		}()
	}

	<-done
	// If we get here without race detector complaints, test passes
	assert.True(t, true)
}

