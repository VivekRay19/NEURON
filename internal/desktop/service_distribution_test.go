package desktop

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDistributionTestService(t *testing.T, dbPath string, cfg *Config) (*Service, func()) {
	t.Helper()

	db, err := storage.Open(dbPath)
	require.NoError(t, err)

	coord := coordinator.NewServer(coordinator.DefaultConfig(), db)
	service := NewService(coord, nil, nil, nil, nil, nil, cfg)

	cleanup := func() {
		service.Shutdown()
		require.NoError(t, db.Close())
	}
	return service, cleanup
}

// TestDistributionServiceLifecycleAndPersistence verifies that distribution
// runtime settings survive a restart, that the periodic runtime lifecycle is
// idempotent, and that startup populates host protection state immediately.
func TestDistributionServiceLifecycleAndPersistence(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nexus.db")
	cfg := &Config{
		Distribution: DistributionConfig{
			GlobalMode:                    ModeHybridDTO,
			ReservedCPUPercent:            30,
			ReservedMemoryMB:              2048,
			ReservedGPUMB:                 1024,
			MaxBackgroundCPUPercent:       50,
			MaxBackgroundMemoryPercent:    60,
			RebalanceCooldownSec:          30,
			MinRebalanceImprovement:       0.1,
			NetworkMeasurementIntervalSec: 30,
			RebalanceIntervalSec:          30,
		},
	}

	service, cleanup := newDistributionTestService(t, dbPath, cfg)
	assert.Equal(t, ModeHybridDTO, service.GetDistributionMode())
	require.Error(t, service.SetDistributionMode("invalid"))
	assert.Equal(t, ModeHybridDTO, service.GetDistributionMode())

	require.NoError(t, service.SetDistributionMode(ModeAutomaticDTO))
	assert.Equal(t, ModeAutomaticDTO, service.GetDistributionMode())

	require.NoError(t, service.UpdateHostResourceProtection(HostResourceProtectionDTO{
		ReservedCPUPercent:         25,
		ReservedMemoryMB:           1024,
		ReservedGPUMB:              512,
		MaxBackgroundCPUPercent:    40,
		MaxBackgroundMemoryPercent: 55,
	}))

	// Start/stop must be idempotent and must not leak goroutines or panic.
	service.StartRuntime()
	service.StartRuntime()
	service.StopRuntime()
	service.StopRuntime()

	host := service.GetHostResourceProtection()
	require.NotNil(t, host)
	assert.Equal(t, 25, host.ReservedCPUPercent)
	assert.Equal(t, int64(1024), host.ReservedMemoryMB)
	assert.Greater(t, host.NumCPU, 0)
	assert.Greater(t, host.TotalMemoryMB, int64(0))
	assert.False(t, math.IsNaN(host.CurrentCPUPercent), "CPU metric must not be NaN")
	assert.False(t, math.IsNaN(host.CurrentMemoryPercent), "memory metric must not be NaN")

	cleanup()

	// Re-open the same database and verify persistence across restarts.
	restarted, cleanupRestarted := newDistributionTestService(t, dbPath, cfg)
	defer cleanupRestarted()

	assert.Equal(t, ModeAutomaticDTO, restarted.GetDistributionMode())
	hostAfterRestart := restarted.GetHostResourceProtection()
	require.NotNil(t, hostAfterRestart)
	assert.Equal(t, 25, hostAfterRestart.ReservedCPUPercent)
	assert.Equal(t, int64(1024), hostAfterRestart.ReservedMemoryMB)
	assert.Equal(t, 40.0, hostAfterRestart.MaxBackgroundCPUPercent)
	assert.Equal(t, 55.0, hostAfterRestart.MaxBackgroundMemoryPercent)

	policies := restarted.GetDistributionPolicies()
	require.NotNil(t, policies)
	assert.Empty(t, policies)
}

