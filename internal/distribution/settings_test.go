package distribution

import (
	"math"
	"testing"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func systemMetrics(cpu, memory float64) interfaces.SystemMetrics {
	return interfaces.SystemMetrics{CPUPercent: cpu, MemoryPercent: memory}
}

func TestRuntimeSettingsDefaults(t *testing.T) {
	settings := DefaultRuntimeSettings()
	settings.Sanitize()

	assert.Equal(t, ModeManual, settings.GlobalMode)
	assert.Equal(t, 30, settings.RebalanceCooldownSec)
	assert.Equal(t, 30, settings.NetworkMeasurementIntervalSec)
	assert.Equal(t, 30, settings.RebalanceIntervalSec)
	assert.Greater(t, settings.HostProtection.ReservedCPUPercent, 0)
}

func TestRuntimeSettingsSanitizeInvalidValues(t *testing.T) {
	settings := &RuntimeSettings{
		GlobalMode:                    "nonsense",
		RebalanceCooldownSec:          -5,
		MinRebalanceImprovement:       -1,
		NetworkMeasurementIntervalSec: 0,
		RebalanceIntervalSec:          -10,
		HostProtection: HostProtectionConfig{
			ReservedCPUPercent:         150,
			ReservedMemoryMB:           -1,
			ReservedGPUMB:              -100,
			MaxBackgroundCPUPercent:    math.NaN(),
			MaxBackgroundMemoryPercent: math.Inf(1),
			MinThrottleLevel:           0.9,
			MaxThrottleLevel:           0.2,
		},
	}
	settings.Sanitize()

	assert.Equal(t, ModeManual, settings.GlobalMode)
	assert.Greater(t, settings.RebalanceCooldownSec, 0)
	assert.GreaterOrEqual(t, settings.MinRebalanceImprovement, 0.0)
	assert.Greater(t, settings.NetworkMeasurementIntervalSec, 0)
	assert.Greater(t, settings.RebalanceIntervalSec, 0)

	assert.Equal(t, 100, settings.HostProtection.ReservedCPUPercent)
	assert.Equal(t, int64(0), settings.HostProtection.ReservedMemoryMB)
	assert.Equal(t, int64(0), settings.HostProtection.ReservedGPUMB)
	assert.False(t, math.IsNaN(settings.HostProtection.MaxBackgroundCPUPercent))
	assert.False(t, math.IsInf(settings.HostProtection.MaxBackgroundMemoryPercent, 0))
	assert.LessOrEqual(t, settings.HostProtection.MinThrottleLevel, settings.HostProtection.MaxThrottleLevel)
}

func TestSettingsStoreRoundTrip(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	store := NewSettingsStore(db)
	settings, err := store.Load()
	require.NoError(t, err)
	assert.Equal(t, ModeManual, settings.GlobalMode, "missing rows should load defaults")

	settings.GlobalMode = ModeAutomatic
	settings.HostProtection.ReservedCPUPercent = 40
	settings.HostProtection.ReservedMemoryMB = 4096
	settings.RebalanceCooldownSec = 45
	settings.MinRebalanceImprovement = 0.25
	settings.NetworkMeasurementIntervalSec = 20
	settings.RebalanceIntervalSec = 60
	require.NoError(t, store.Save(settings))

	loaded, err := store.Load()
	require.NoError(t, err)
	assert.Equal(t, ModeAutomatic, loaded.GlobalMode)
	assert.Equal(t, 40, loaded.HostProtection.ReservedCPUPercent)
	assert.Equal(t, int64(4096), loaded.HostProtection.ReservedMemoryMB)
	assert.Equal(t, 45, loaded.RebalanceCooldownSec)
	assert.Equal(t, 0.25, loaded.MinRebalanceImprovement)
	assert.Equal(t, 20, loaded.NetworkMeasurementIntervalSec)
	assert.Equal(t, 60, loaded.RebalanceIntervalSec)
}

func TestSettingsStoreLoadOrDefault(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	store := NewSettingsStore(db)
	defaults := &RuntimeSettings{
		GlobalMode:                    ModeHybrid,
		HostProtection:                *DefaultHostProtectionConfig(),
		RebalanceCooldownSec:          12,
		MinRebalanceImprovement:       0.05,
		NetworkMeasurementIntervalSec: 7,
		RebalanceIntervalSec:          11,
	}

	loaded, err := store.LoadOrDefault(defaults)
	require.NoError(t, err)
	assert.Equal(t, ModeHybrid, loaded.GlobalMode)
	assert.Equal(t, 12, loaded.RebalanceCooldownSec)
	assert.Equal(t, 7, loaded.NetworkMeasurementIntervalSec)

	// Persisted settings must win over the supplied defaults.
	defaults.GlobalMode = ModeHybrid
	defaults.RebalanceCooldownSec = 12
	require.NoError(t, store.Save(defaults))
	loaded, err = store.LoadOrDefault(&RuntimeSettings{})
	require.NoError(t, err)
	assert.Equal(t, ModeHybrid, loaded.GlobalMode)
	assert.Equal(t, 12, loaded.RebalanceCooldownSec)
}

func TestHostProtectionUpdateConfigSanitizes(t *testing.T) {
	hp := NewHostProtection(DefaultHostProtectionConfig())

	hp.UpdateConfig(HostProtectionConfig{
		ReservedCPUPercent:         150,
		ReservedMemoryMB:           -10,
		MaxBackgroundCPUPercent:    math.NaN(),
		MaxBackgroundMemoryPercent: math.Inf(-1),
		ForegroundThresholdCPU:     math.NaN(),
		ForegroundThresholdMem:     math.Inf(1),
		ThrottleCooldownSec:        -1,
		MinThrottleLevel:           2.0,
		MaxThrottleLevel:           -1.0,
	})

	config := hp.GetConfig()
	assert.Equal(t, 100, config.ReservedCPUPercent)
	assert.Equal(t, int64(0), config.ReservedMemoryMB)
	assert.False(t, math.IsNaN(config.MaxBackgroundCPUPercent))
	assert.False(t, math.IsInf(config.MaxBackgroundMemoryPercent, 0))
	assert.False(t, math.IsNaN(config.ForegroundThresholdCPU))
	assert.False(t, math.IsInf(config.ForegroundThresholdMem, 0))
	assert.Greater(t, config.ThrottleCooldownSec, 0)
	assert.GreaterOrEqual(t, config.MinThrottleLevel, 0.0)
	assert.LessOrEqual(t, config.MinThrottleLevel, config.MaxThrottleLevel)
	assert.LessOrEqual(t, config.MaxThrottleLevel, 1.0)
}

func TestHostProtectionUpdateConfigRecalculatesThrottle(t *testing.T) {
	hp := NewHostProtection(DefaultHostProtectionConfig())
	hp.UpdateMetrics(systemMetrics(95, 95))

	status := hp.GetStatus()
	require.Greater(t, status.ThrottleLevel, 0.0)

	hp.UpdateConfig(HostProtectionConfig{
		ReservedCPUPercent:         10,
		ReservedMemoryMB:           1024,
		MaxBackgroundCPUPercent:    100,
		MaxBackgroundMemoryPercent: 100,
		ThrottleCooldownSec:        1,
		MinThrottleLevel:           0.5,
		MaxThrottleLevel:           0.5,
	})
	status = hp.GetStatus()
	assert.Equal(t, 0.5, status.ThrottleLevel)
}

func TestHostProtectionMetricsRejectInvalidValues(t *testing.T) {
	hp := NewHostProtection(DefaultHostProtectionConfig())
	hp.UpdateMetrics(systemMetrics(math.NaN(), math.Inf(1)))

	metrics := hp.GetMetrics()
	assert.Equal(t, -1.0, metrics.CPUPercent, "NaN must be reported as unavailable")
	assert.Equal(t, -1.0, metrics.MemoryPercent, "Inf must be reported as unavailable")
	assert.False(t, math.IsNaN(hp.GetStatus().ThrottleLevel))
}

