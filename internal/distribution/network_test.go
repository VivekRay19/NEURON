package distribution

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNetworkMonitorEstimateTransfer(t *testing.T) {
	nm := NewNetworkMonitor()
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      5.0,
		BandwidthMBps:  800.0,
		PacketLossPct:  0.0,
		Timestamp:      time.Now(),
	})

	cost := nm.EstimateTransferCost("worker-1", 100*1024*1024) // 100MB
	assert.True(t, cost.TransferTimeSec > 0, "TransferTimeSec should be > 0")
	assert.True(t, cost.CostScore > 0, "CostScore should be > 0")
	assert.Equal(t, 100.0, cost.DataSizeMB, "DataSizeMB should be 100")
	assert.Equal(t, 800.0, cost.BandwidthMBps, "BandwidthMBps should match")
	assert.Equal(t, 5.0, cost.LatencyMs, "LatencyMs should match")
}

func TestNetworkMonitorGetHealth(t *testing.T) {
	nm := NewNetworkMonitor()
	now := time.Now()

	// Record multiple measurements
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      10.0,
		BandwidthMBps:  500.0,
		PacketLossPct:  0.1,
		Timestamp:      now.Add(-2 * time.Minute),
	})
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      12.0,
		BandwidthMBps:  480.0,
		PacketLossPct:  0.2,
		Timestamp:      now.Add(-1 * time.Minute),
	})
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      8.0,
		BandwidthMBps:  520.0,
		PacketLossPct:  0.0,
		Timestamp:      now,
	})

	health := nm.GetHealth("worker-1")
	require.NotNil(t, health)
	assert.Equal(t, "worker-1", health.WorkerID)
	assert.Equal(t, 3, health.MeasurementCount)
	assert.False(t, health.IsStale)
	// Should average the measurements
	assert.InDelta(t, 10.0, health.LatencyMs, 2.0)
	assert.InDelta(t, 500.0, health.BandwidthMBps, 50.0)
}

func TestNetworkMonitorStaleHealth(t *testing.T) {
	nm := NewNetworkMonitor()
	// Use a short staleness TTL for testing
	nm.stalenessTTL = 100 * time.Millisecond

	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      10.0,
		BandwidthMBps:  500.0,
		Timestamp:      time.Now().Add(-200 * time.Millisecond),
	})

	health := nm.GetHealth("worker-1")
	require.NotNil(t, health)
	assert.True(t, health.IsStale, "Health should be marked as stale")
}

func TestNetworkMonitorUnknownWorker(t *testing.T) {
	nm := NewNetworkMonitor()

	health := nm.GetHealth("unknown-worker")
	assert.Nil(t, health, "Unknown worker should return nil health")

	// EstimateTransferCost should use defaults for unknown workers
	cost := nm.EstimateTransferCost("unknown-worker", 50*1024*1024)
	assert.True(t, cost.TransferTimeSec > 0)
	assert.True(t, cost.CostScore > 0)
	assert.Equal(t, 50.0, cost.DataSizeMB)
}

func TestNetworkMonitorGetAllHealth(t *testing.T) {
	nm := NewNetworkMonitor()
	now := time.Now()

	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-1",
		LatencyMs:      10.0,
		BandwidthMBps:  500.0,
		Timestamp:      now,
	})
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-2",
		LatencyMs:      20.0,
		BandwidthMBps:  300.0,
		Timestamp:      now,
	})

	allHealth := nm.GetAllHealth()
	assert.Len(t, allHealth, 2)
	assert.NotNil(t, allHealth["worker-1"])
	assert.NotNil(t, allHealth["worker-2"])
}

func TestNetworkMonitorHistoryLimit(t *testing.T) {
	nm := NewNetworkMonitor()
	nm.maxHistory = 3
	now := time.Now()

	// Add 5 measurements
	for i := 0; i < 5; i++ {
		nm.RecordMeasurement(NetworkMeasurement{
			WorkerID:       "worker-1",
			LatencyMs:      float64(10 + i),
			BandwidthMBps:  500.0,
			Timestamp:      now.Add(time.Duration(i) * time.Minute),
		})
	}

	health := nm.GetHealth("worker-1")
	require.NotNil(t, health)
	assert.Equal(t, 3, health.MeasurementCount, "Should only keep maxHistory measurements")
}

func TestNetworkMonitorRecordMeasurementThreadSafe(t *testing.T) {
	nm := NewNetworkMonitor()
	done := make(chan bool, 10)

	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(id int) {
			nm.RecordMeasurement(NetworkMeasurement{
				WorkerID:       "worker-1",
				LatencyMs:      float64(id),
				BandwidthMBps:  100.0,
				Timestamp:      time.Now(),
			})
			done <- true
		}(i)
	}

	// Wait for all
	for i := 0; i < 10; i++ {
		<-done
	}

	health := nm.GetHealth("worker-1")
	require.NotNil(t, health)
	assert.Equal(t, 10, health.MeasurementCount)
}

func TestNetworkMonitorCostScoreCalculation(t *testing.T) {
	nm := NewNetworkMonitor()

	// Low latency, high bandwidth = low cost (good)
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "fast-worker",
		LatencyMs:      1.0,
		BandwidthMBps:  1000.0,
		PacketLossPct:  0.0,
		Timestamp:      time.Now(),
	})

	// High latency, low bandwidth = high cost (bad)
	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "slow-worker",
		LatencyMs:      100.0,
		BandwidthMBps:  10.0,
		PacketLossPct:  5.0,
		Timestamp:      time.Now(),
	})

	fastCost := nm.EstimateTransferCost("fast-worker", 100*1024*1024)
	slowCost := nm.EstimateTransferCost("slow-worker", 100*1024*1024)

	assert.True(t, fastCost.CostScore < slowCost.CostScore, "Fast worker should have lower cost score")
	assert.True(t, fastCost.TransferTimeSec < slowCost.TransferTimeSec, "Fast worker should have lower transfer time")
}

func TestNetworkMonitorPacketLossImpact(t *testing.T) {
	nm := NewNetworkMonitor()

	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-no-loss",
		LatencyMs:      10.0,
		BandwidthMBps:  500.0,
		PacketLossPct:  0.0,
		Timestamp:      time.Now(),
	})

	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:       "worker-loss",
		LatencyMs:      10.0,
		BandwidthMBps:  500.0,
		PacketLossPct:  10.0,
		Timestamp:      time.Now(),
	})

	noLossCost := nm.EstimateTransferCost("worker-no-loss", 100*1024*1024)
	lossCost := nm.EstimateTransferCost("worker-loss", 100*1024*1024)

	assert.True(t, lossCost.CostScore > noLossCost.CostScore, "Packet loss should increase cost score")
	assert.True(t, lossCost.OverheadPct > noLossCost.OverheadPct, "Packet loss should increase overhead")
}
