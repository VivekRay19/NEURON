package coordinator

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// schedulerFakeNetworkMonitor is a deterministic network monitor for scheduler tests.
type schedulerFakeNetworkMonitor struct {
	measurements map[string][]interfaces.NetworkMeasurement
}

func newschedulerFakeNetworkMonitor() *schedulerFakeNetworkMonitor {
	return &schedulerFakeNetworkMonitor{measurements: make(map[string][]interfaces.NetworkMeasurement)}
}

func (f *schedulerFakeNetworkMonitor) GetHealth(workerID string) *interfaces.NetworkHealth {
	history := f.measurements[workerID]
	if len(history) == 0 {
		return nil
	}
	last := history[len(history)-1]
	var latency, bandwidth, loss float64
	for _, m := range history {
		latency += m.LatencyMs
		bandwidth += m.BandwidthMBps
		loss += m.PacketLossPct
	}
	n := float64(len(history))
	return &interfaces.NetworkHealth{
		WorkerID:         workerID,
		LatencyMs:        latency / n,
		BandwidthMBps:    bandwidth / n,
		PacketLossPct:    loss / n,
		LastMeasurement:  last.Timestamp,
		MeasurementCount: len(history),
		IsStale:          time.Since(last.Timestamp) > 5*time.Minute,
	}
}

func (f *schedulerFakeNetworkMonitor) RecordMeasurement(m interfaces.NetworkMeasurement) {
	if m.Timestamp.IsZero() {
		m.Timestamp = time.Now()
	}
	if m.WorkerID == "" {
		return
	}
	f.measurements[m.WorkerID] = append(f.measurements[m.WorkerID], m)
}

func (f *schedulerFakeNetworkMonitor) EstimateTransferCost(workerID string, dataSizeBytes int64) interfaces.TransferCostEstimate {
	dataSizeMB := float64(dataSizeBytes) / (1024 * 1024)
	latency := 50.0
	bandwidth := 100.0
	loss := 0.0
	if health := f.GetHealth(workerID); health != nil && !health.IsStale {
		latency = health.LatencyMs
		bandwidth = health.BandwidthMBps
		loss = health.PacketLossPct
	}
	if bandwidth <= 0 {
		bandwidth = 0.1
	}
	transferTime := dataSizeMB/bandwidth + latency/1000.0
	baseTime := 100.0/100.0 + 50.0/1000.0
	return interfaces.TransferCostEstimate{
		TransferTimeSec: transferTime,
		CostScore:       transferTime / baseTime * (1.0 + loss/10.0),
		DataSizeMB:      dataSizeMB,
		BandwidthMBps:   bandwidth,
		LatencyMs:       latency,
		OverheadPct:     loss * 2.0,
	}
}

func (f *schedulerFakeNetworkMonitor) GetAllHealth() map[string]*interfaces.NetworkHealth {
	result := make(map[string]*interfaces.NetworkHealth, len(f.measurements))
	for id := range f.measurements {
		result[id] = f.GetHealth(id)
	}
	return result
}

func (f *schedulerFakeNetworkMonitor) StartPeriodicMeasurement(interfaces.WorkerProvider, time.Duration) {
}

// schedulerFakeHostProtection returns a fixed status for scoring tests.
type schedulerFakeHostProtection struct {
	status      interfaces.HostProtectionStatus
	canAllocate bool
	reservation interfaces.ResourceAllocation
}

func (f *schedulerFakeHostProtection) GetStatus() interfaces.HostProtectionStatus { return f.status }
func (f *schedulerFakeHostProtection) UpdateMetrics(interfaces.SystemMetrics)     {}
func (f *schedulerFakeHostProtection) CanAllocateBackground(interfaces.ResourceAllocation) bool {
	return f.canAllocate
}
func (f *schedulerFakeHostProtection) GetReservation() interfaces.ResourceAllocation {
	return f.reservation
}

func TestSchedulerNetworkAwareScoring(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "host-a", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "host-b", 4, 4, 10.0, 10.0)

	nm := newschedulerFakeNetworkMonitor()
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-1", LatencyMs: 50, BandwidthMBps: 100, Timestamp: time.Now()})
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-2", LatencyMs: 2, BandwidthMBps: 500, Timestamp: time.Now()})
	h.coord.Scheduler().SetNetworkMonitor(nm)

	score1 := h.coord.Scheduler().scoreWorkerSuitabilityForTask("worker-1", "video_rendering", 100*1024*1024)
	score2 := h.coord.Scheduler().scoreWorkerSuitabilityForTask("worker-2", "video_rendering", 100*1024*1024)

	require.True(t, score1.Eligible)
	require.True(t, score2.Eligible)
	assert.Greater(t, score2.Score, score1.Score,
		"low-latency worker should win for a large transfer: worker-2=%f worker-1=%f", score2.Score, score1.Score)
	assert.Contains(t, score1.Reason, "network cost")
	assert.Contains(t, score2.Reason, "network cost")
}

func TestSchedulerHostProtectionOnlyAffectsLocalWorker(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, LocalWorkerID, "local", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-remote", "remote", 8, 4, 10.0, 10.0)

	nm := newschedulerFakeNetworkMonitor()
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: LocalWorkerID, LatencyMs: 5, BandwidthMBps: 500, Timestamp: time.Now()})
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-remote", LatencyMs: 5, BandwidthMBps: 500, Timestamp: time.Now()})
	h.coord.Scheduler().SetNetworkMonitor(nm)
	h.coord.Scheduler().SetHostProtection(&schedulerFakeHostProtection{
		status: interfaces.HostProtectionStatus{ThrottleLevel: 0.5},
	})

	local := h.coord.Scheduler().scoreWorkerSuitabilityForTask(LocalWorkerID, "video_rendering", 1024)
	remote := h.coord.Scheduler().scoreWorkerSuitabilityForTask("worker-remote", "video_rendering", 1024)

	require.True(t, local.Eligible)
	require.True(t, remote.Eligible)
	assert.Less(t, local.Score, remote.Score, "local host should be throttled")
	assert.Contains(t, local.Reason, "host throttle")
	assert.NotContains(t, remote.Reason, "host throttle")
}

func TestSchedulerHostProtectionInvalidThrottleIsIgnored(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, LocalWorkerID, "local", 8, 4, 10.0, 10.0)

	h.coord.Scheduler().SetHostProtection(&schedulerFakeHostProtection{
		status: interfaces.HostProtectionStatus{ThrottleLevel: math.NaN()},
	})

	score := h.coord.Scheduler().scoreWorkerSuitabilityForTask(LocalWorkerID, "video_rendering", 0)
	require.True(t, score.Eligible)
	assert.NotContains(t, score.Reason, "host throttle")
	assert.False(t, math.IsNaN(score.Score))
}

func TestCanScheduleWithNetworkOrdersByTransferCost(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "host-a", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "host-b", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-3", "host-c", 8, 4, 10.0, 10.0)

	nm := newschedulerFakeNetworkMonitor()
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-1", LatencyMs: 50, BandwidthMBps: 100, Timestamp: time.Now()})
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-2", LatencyMs: 2, BandwidthMBps: 500, Timestamp: time.Now()})
	nm.RecordMeasurement(interfaces.NetworkMeasurement{WorkerID: "worker-3", LatencyMs: 800, BandwidthMBps: 100, Timestamp: time.Now()})
	h.coord.Scheduler().SetNetworkMonitor(nm)

	ok, workers, err := h.coord.Scheduler().CanScheduleWithNetwork(
		context.Background(),
		"video_rendering",
		adapter.ResourceRequirements{CPUCores: 1, MemoryBytes: 256 * 1024 * 1024},
		100*1024*1024,
	)
	require.NoError(t, err)
	assert.True(t, ok)
	require.Len(t, workers, 2)
	assert.Equal(t, "worker-2", workers[0])
	assert.Equal(t, "worker-1", workers[1])
}

func TestCanScheduleWithNetworkExcludesThrottledLocalWorker(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, LocalWorkerID, "local", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-remote", "remote", 8, 4, 10.0, 10.0)
	h.coord.Scheduler().SetHostProtection(&schedulerFakeHostProtection{canAllocate: false})

	ok, workers, err := h.coord.Scheduler().CanScheduleWithNetwork(
		context.Background(),
		"video_rendering",
		adapter.ResourceRequirements{CPUCores: 1, MemoryBytes: 256 * 1024 * 1024},
		0,
	)
	require.NoError(t, err)
	assert.True(t, ok)
	require.Len(t, workers, 1)
	assert.Equal(t, "worker-remote", workers[0])
}

func TestCanScheduleWithNetworkNoEligibleWorkers(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, LocalWorkerID, "local", 8, 4, 10.0, 10.0)
	h.coord.Scheduler().SetHostProtection(&schedulerFakeHostProtection{canAllocate: false})

	ok, workers, err := h.coord.Scheduler().CanScheduleWithNetwork(
		context.Background(),
		"video_rendering",
		adapter.ResourceRequirements{CPUCores: 1, MemoryBytes: 256 * 1024 * 1024},
		0,
	)
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Empty(t, workers)
}

