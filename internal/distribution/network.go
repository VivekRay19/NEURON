package distribution

import (
	"math"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
)

// NetworkMeasurement represents a single network measurement for a worker.
// Uses interfaces.NetworkMeasurement
type NetworkMeasurement = interfaces.NetworkMeasurement

// NetworkHealth represents the aggregated network health for a worker.
// Uses interfaces.NetworkHealth
type NetworkHealth = interfaces.NetworkHealth

// TransferCostEstimate represents the estimated cost of transferring data to a worker.
// Uses interfaces.TransferCostEstimate
type TransferCostEstimate = interfaces.TransferCostEstimate

// NetworkMonitorImpl monitors network conditions to workers and estimates transfer costs.
type NetworkMonitorImpl struct {
	mu                   sync.RWMutex
	measurements         map[string][]NetworkMeasurement
	maxHistory           int
	stalenessTTL         time.Duration
	defaultLatencyMs     float64
	defaultBandwidthMBps float64
	workerProvider       interfaces.WorkerProvider
	stopCh               chan struct{}
	started              bool
	lifecycleMu          sync.Mutex
	measureWG            sync.WaitGroup
}

// NewNetworkMonitor creates a new network monitor with default settings.
func NewNetworkMonitor() *NetworkMonitorImpl {
	return &NetworkMonitorImpl{
		measurements:         make(map[string][]NetworkMeasurement),
		maxHistory:           100,
		stalenessTTL:         5 * time.Minute,
		defaultLatencyMs:     50.0,  // 50ms default latency
		defaultBandwidthMBps: 100.0, // 100 MB/s default bandwidth
	}
}

// RecordMeasurement records a network measurement for a worker. Invalid
// measurements (NaN/Inf, negative latency, non-positive bandwidth) are ignored
// so they can never poison scheduling decisions.
func (nm *NetworkMonitorImpl) RecordMeasurement(m NetworkMeasurement) {
	if m.WorkerID == "" {
		return
	}
	if math.IsNaN(m.LatencyMs) || math.IsInf(m.LatencyMs, 0) || m.LatencyMs < 0 {
		return
	}
	if math.IsNaN(m.BandwidthMBps) || math.IsInf(m.BandwidthMBps, 0) || m.BandwidthMBps <= 0 {
		return
	}
	if math.IsNaN(m.PacketLossPct) || math.IsInf(m.PacketLossPct, 0) || m.PacketLossPct < 0 {
		m.PacketLossPct = 0
	}
	if m.PacketLossPct > 100 {
		m.PacketLossPct = 100
	}
	if m.Timestamp.IsZero() {
		m.Timestamp = time.Now()
	}

	nm.mu.Lock()
	defer nm.mu.Unlock()

	// Initialize slice if needed
	if nm.measurements[m.WorkerID] == nil {
		nm.measurements[m.WorkerID] = make([]NetworkMeasurement, 0, nm.maxHistory)
	}

	// Add measurement
	nm.measurements[m.WorkerID] = append(nm.measurements[m.WorkerID], m)

	// Trim to maxHistory
	if len(nm.measurements[m.WorkerID]) > nm.maxHistory {
		nm.measurements[m.WorkerID] = nm.measurements[m.WorkerID][len(nm.measurements[m.WorkerID])-nm.maxHistory:]
	}
}

// GetHealth returns the aggregated network health for a worker.
func (nm *NetworkMonitorImpl) GetHealth(workerID string) *NetworkHealth {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	measurements, ok := nm.measurements[workerID]
	if !ok || len(measurements) == 0 {
		return nil
	}

	now := time.Now()
	lastMeas := measurements[len(measurements)-1]
	isStale := now.Sub(lastMeas.Timestamp) > nm.stalenessTTL

	// Calculate averages (weighted towards recent measurements)
	var totalLatency, totalBandwidth, totalPacketLoss float64
	weightSum := 0.0

	for i, m := range measurements {
		// Weight: more recent measurements have higher weight
		// Linear weight from 1.0 (oldest) to 2.0 (newest)
		weight := 1.0 + float64(i)/float64(len(measurements))
		totalLatency += m.LatencyMs * weight
		totalBandwidth += m.BandwidthMBps * weight
		totalPacketLoss += m.PacketLossPct * weight
		weightSum += weight
	}

	return &NetworkHealth{
		WorkerID:         workerID,
		LatencyMs:        totalLatency / weightSum,
		BandwidthMBps:    totalBandwidth / weightSum,
		PacketLossPct:    totalPacketLoss / weightSum,
		LastMeasurement:  lastMeas.Timestamp,
		MeasurementCount: len(measurements),
		IsStale:          isStale,
	}
}

// GetAllHealth returns network health for all monitored workers.
func (nm *NetworkMonitorImpl) GetAllHealth() map[string]*NetworkHealth {
	nm.mu.RLock()
	workerIDs := make([]string, 0, len(nm.measurements))
	for id := range nm.measurements {
		workerIDs = append(workerIDs, id)
	}
	nm.mu.RUnlock()

	result := make(map[string]*NetworkHealth, len(workerIDs))
	for _, id := range workerIDs {
		result[id] = nm.GetHealth(id)
	}
	return result
}

// EstimateTransferCost estimates the cost of transferring data to a worker.
// Uses recorded measurements if available, otherwise falls back to defaults.
func (nm *NetworkMonitorImpl) EstimateTransferCost(workerID string, dataSizeBytes int64) TransferCostEstimate {
	dataSizeMB := float64(dataSizeBytes) / (1024 * 1024)

	health := nm.GetHealth(workerID)
	var latencyMs, bandwidthMBps, packetLossPct float64
	usingDefaults := false

	if health == nil || health.IsStale {
		usingDefaults = true
		latencyMs = nm.defaultLatencyMs
		bandwidthMBps = nm.defaultBandwidthMBps
		packetLossPct = 0.0
	} else {
		latencyMs = health.LatencyMs
		bandwidthMBps = health.BandwidthMBps
		packetLossPct = health.PacketLossPct
	}

	// Calculate transfer time
	// Transfer time = data_size / bandwidth + latency * round_trips
	// Assume ~2 round trips for connection setup + 1 per MB for large transfers
	// Simplified: transfer_time = data_mb / bandwidth_mbps + latency_ms * (1 + data_mb/100) / 1000
	roundTrips := 1.0 + dataSizeMB/100.0
	latencySec := latencyMs * roundTrips / 1000.0

	// Calculate overhead from packet loss (retransmissions)
	// Overhead percentage increases with packet loss
	overheadPct := packetLossPct * 2.0 // Simplified: 2x retransmission overhead per 1% loss
	if overheadPct > 50.0 {
		overheadPct = 50.0 // Cap at 50%
	}
	effectiveBandwidth := bandwidthMBps * (1.0 - overheadPct/100.0)
	if effectiveBandwidth <= 0 {
		effectiveBandwidth = 0.1 // Minimum
	}
	adjustedTransferTime := dataSizeMB/effectiveBandwidth + latencySec

	// Cost score: lower is better
	// Incorporates: transfer time, latency, reliability (packet loss)
	// Normalized: 1.0 = baseline (100MB at 100MB/s with 50ms latency)
	baseTime := 100.0/100.0 + 50.0*2.0/1000.0 // ~1.1 sec baseline
	costScore := (adjustedTransferTime / baseTime) * (1.0 + packetLossPct/10.0)

	// Add penalty for using stale/default metrics
	if usingDefaults {
		costScore *= 1.5 // 50% penalty for unknown network conditions
	}

	return TransferCostEstimate{
		TransferTimeSec: adjustedTransferTime,
		CostScore:       costScore,
		DataSizeMB:      dataSizeMB,
		BandwidthMBps:   bandwidthMBps,
		LatencyMs:       latencyMs,
		OverheadPct:     overheadPct,
	}
}

// StartPeriodicMeasurement starts periodic network measurements to all online workers.
// The measurement loop stops when StopPeriodicMeasurement is called (or when
// the process exits). Calling this method more than once updates the provider
// without spawning a second loop.
func (nm *NetworkMonitorImpl) StartPeriodicMeasurement(provider interfaces.WorkerProvider, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}

	nm.lifecycleMu.Lock()
	defer nm.lifecycleMu.Unlock()

	nm.mu.Lock()
	nm.workerProvider = provider
	if nm.started {
		nm.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	nm.stopCh = stopCh
	nm.started = true
	nm.measureWG.Add(1)
	nm.mu.Unlock()

	go func() {
		defer nm.measureWG.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Measure once immediately so the first UI render has data instead of
		// waiting a full interval.
		nm.measureOnlineWorkers()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				nm.measureOnlineWorkers()
			}
		}
	}()
}

// measureOnlineWorkers records one measurement for every online worker.
// Returns false when no provider is configured.
func (nm *NetworkMonitorImpl) measureOnlineWorkers() bool {
	nm.mu.RLock()
	provider := nm.workerProvider
	nm.mu.RUnlock()
	if provider == nil {
		return false
	}

	for _, worker := range provider.GetOnlineWorkers() {
		// In a real implementation, this would perform a gRPC ping/benchmark.
		// The concrete values are derived from worker load until RTT probes are
		// wired to worker clients.
		nm.measureWorker(worker)
	}
	return true
}

// StopPeriodicMeasurement stops the background measurement loop. It is safe to
// call multiple times.
func (nm *NetworkMonitorImpl) StopPeriodicMeasurement() {
	nm.lifecycleMu.Lock()
	defer nm.lifecycleMu.Unlock()

	nm.mu.Lock()
	if !nm.started {
		nm.mu.Unlock()
		return
	}
	close(nm.stopCh)
	nm.stopCh = nil
	nm.started = false
	nm.workerProvider = nil
	nm.mu.Unlock()

	nm.measureWG.Wait()
}

// measureWorker performs a network measurement for a single worker.
// This is a simplified implementation - in production, this would use gRPC ping/benchmark.
func (nm *NetworkMonitorImpl) measureWorker(worker *interfaces.WorkerInfo) {
	workerID := worker.ID
	cpuUtil := worker.CPUUtilization

	// Simulate measurement with some variance based on worker load
	// In production, replace with actual gRPC ping/benchmark
	baseLatency := 5.0 + cpuUtil/2.0                // 5-55ms based on load
	baseBandwidth := 1000.0 * (1.0 - cpuUtil/150.0) // 1000-333 MB/s based on load
	packetLoss := cpuUtil / 20.0                    // 0-5% based on load

	// Add some randomness
	now := time.Now()

	nm.RecordMeasurement(NetworkMeasurement{
		WorkerID:      workerID,
		LatencyMs:     baseLatency + (float64(now.UnixNano()%1000) / 1000.0 * 2.0),
		BandwidthMBps: baseBandwidth * (0.9 + float64(now.UnixNano()%1000)/1000.0*0.2),
		PacketLossPct: math.Max(0, packetLoss+(float64(now.UnixNano()%1000)/1000.0-0.5)),
		Timestamp:     now,
	})
}

// SetDefaults allows configuring default network parameters for unknown workers.
func (nm *NetworkMonitorImpl) SetDefaults(latencyMs, bandwidthMBps float64) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.defaultLatencyMs = latencyMs
	nm.defaultBandwidthMBps = bandwidthMBps
}

// SetStalenessTTL configures how long measurements are considered fresh.
func (nm *NetworkMonitorImpl) SetStalenessTTL(ttl time.Duration) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.stalenessTTL = ttl
}

// SetMaxHistory configures the maximum number of measurements to keep per worker.
func (nm *NetworkMonitorImpl) SetMaxHistory(max int) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.maxHistory = max
	if max < 1 {
		nm.maxHistory = 1
	}
}

// ClearMeasurements removes all measurements for a worker.
func (nm *NetworkMonitorImpl) ClearMeasurements(workerID string) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	delete(nm.measurements, workerID)
}

// GetMeasurementCount returns the number of measurements stored for a worker.
func (nm *NetworkMonitorImpl) GetMeasurementCount(workerID string) int {
	nm.mu.RLock()
	defer nm.mu.RUnlock()
	return len(nm.measurements[workerID])
}

// CompareWorkers returns the better worker for a given data size based on transfer cost.
// Returns the worker ID with the lower cost score, or empty string if neither has measurements.
func (nm *NetworkMonitorImpl) CompareWorkers(workerA, workerB string, dataSizeBytes int64) string {
	costA := nm.EstimateTransferCost(workerA, dataSizeBytes)
	costB := nm.EstimateTransferCost(workerB, dataSizeBytes)

	if costA.CostScore <= costB.CostScore {
		return workerA
	}
	return workerB
}

