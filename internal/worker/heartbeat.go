package worker

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/rs/zerolog/log"
)

// Heartbeat sends periodic heartbeats to the coordinator.
type Heartbeat struct {
	agent           *Agent
	interval        time.Duration
	mu              sync.Mutex
	running         bool
	stopCh          chan struct{}
	wg              sync.WaitGroup
	runtimeCapsSent bool // Track if runtime capabilities have been sent
}

// NewHeartbeat creates a new heartbeat sender.
func NewHeartbeat(agent *Agent) *Heartbeat {
	return &Heartbeat{
		agent:    agent,
		interval: agent.config.HeartbeatInterval,
		stopCh:   make(chan struct{}),
	}
}

// Run starts the heartbeat loop.
func (h *Heartbeat) Run(ctx context.Context) {
	h.mu.Lock()
	if h.running {
		h.mu.Unlock()
		return
	}
	h.running = true
	h.mu.Unlock()

	h.wg.Add(1)
	go h.runLoop(ctx)
}

// Stop stops the heartbeat loop.
func (h *Heartbeat) Stop() {
	h.mu.Lock()
	if !h.running {
		h.mu.Unlock()
		return
	}
	h.running = false
	close(h.stopCh)
	h.mu.Unlock()

	h.wg.Wait()
}

func (h *Heartbeat) runLoop(ctx context.Context) {
	defer h.wg.Done()

	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	// Send initial heartbeat
	h.sendHeartbeat(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-h.stopCh:
			return
		case <-ticker.C:
			h.sendHeartbeat(ctx)
		}
	}
}

func (h *Heartbeat) sendHeartbeat(ctx context.Context) {
	// Collect active task and lease IDs
	activeTasks := h.agent.GetActiveTasks()
	activeLeases := h.agent.GetActiveLeases()

	taskIDs := make([]string, 0, len(activeTasks))
	for _, t := range activeTasks {
		taskIDs = append(taskIDs, t.TaskID)
	}

	leaseIDs := make([]string, 0, len(activeLeases))
	for _, l := range activeLeases {
		leaseIDs = append(leaseIDs, l.LeaseID)
	}

	// Get available slots
	availableSlots := int32(0)
	if h.agent.config.MaxConcurrentTasks > 0 {
		// This is a simplified calculation
		availableSlots = int32(h.agent.config.MaxConcurrentTasks) - int32(len(activeTasks))
		if availableSlots < 0 {
			availableSlots = 0
		}
	}

	// Build runtime capabilities (M19+) - send on first heartbeat and when changed
	var runtimeCaps []*v1.RuntimeCapability
	if !h.runtimeCapsSent {
		h.runtimeCapsSent = true
		for _, rc := range h.agent.config.RuntimeCapabilities {
			runtimeCaps = append(runtimeCaps, &v1.RuntimeCapability{
				RuntimeId:          rc.RuntimeID,
				Language:           rc.Language,
				RuntimeVersion:     rc.RuntimeVersion,
				ProtocolVersion:    rc.ProtocolVersion,
				SupportedTaskTypes: rc.SupportedTaskTypes,
				ExecutionCapabilities: func() []*v1.ExecutionCapability {
					var caps []*v1.ExecutionCapability
					for _, ec := range rc.ExecutionCapabilities {
						caps = append(caps, &v1.ExecutionCapability{
							CapabilityId: ec.CapabilityID,
							Description:  ec.Description,
						})
					}
					return caps
				}(),
				SupportedOs:   rc.SupportedOS,
				SupportedArch: rc.SupportedArch,
				Resources: &v1.ResourceInfo{
					CpuCores:           int32(runtime.NumCPU()),
					MemoryBytes:        getTotalMemoryBytes(),
					DiskBytes:          getTotalDiskBytes(),
					MaxConcurrentTasks: int32(h.agent.config.MaxConcurrentTasks),
				},
				CheckpointFeatures: &v1.CheckpointFeatures{
					SupportsCheckpoint: rc.CheckpointFeatures.SupportsCheckpoint,
					MaxCheckpointBytes: rc.CheckpointFeatures.MaxCheckpointBytes,
					CheckpointFormats:  rc.CheckpointFeatures.CheckpointFormats,
				},
				Available: rc.Available,
				Metadata: func() []*v1.RuntimeMetadata {
					var md []*v1.RuntimeMetadata
					for k, v := range rc.Metadata {
						md = append(md, &v1.RuntimeMetadata{Key: k, Value: v})
					}
					return md
				}(),
			})
		}
	}

	// Discover GPUs for heartbeat
	gpus := discoverGPUs()

	// Send heartbeat
	client, err := h.agent.getClient()
	if err != nil {
		log.Warn().Err(err).Msg("Heartbeat skipped: no coordinator connection")
		h.handleConnectionError(ctx, err)
		return
	}
	resp, err := client.Heartbeat(h.agent.authContext(ctx), &v1.HeartbeatRequest{
		WorkerId:             h.agent.config.WorkerID,
		ActiveTaskIds:        taskIDs,
		ActiveLeaseIds:       leaseIDs,
		AvailableSlots:       availableSlots,
		CpuUtilization:       getCPUUtilization(),
		MemoryUtilization:    getMemoryUtilization(),
		Timestamp:            time.Now().UnixMilli(),
		AvailableMemoryBytes: getAvailableMemoryBytes(),
		AvailableDiskBytes:   getAvailableDiskBytes(),
		Gpus:                 gpus,
		RuntimeCapabilities:  runtimeCaps,
	})

	if err != nil {
		log.Warn().Err(err).Msg("Heartbeat failed")
		h.handleConnectionError(ctx, err)
		return
	}

	// The coordinator forgot this worker (for example after a restart). Register
	// again without tearing down the connection.
	if !resp.Success {
		if err := h.agent.register(ctx); err != nil {
			log.Warn().Err(err).Msg("Re-registration after heartbeat rejection failed")
			h.handleConnectionError(ctx, err)
		}
		return
	}

	// Handle renewed leases
	for _, renewal := range resp.RenewedLeases {
		if renewal != nil {
			h.agent.RenewLease(renewal.LeaseId, time.UnixMilli(renewal.NewExpiresAt))
		}
	}

	// Report runtime telemetry to coordinator
	if err := h.agent.ReportRuntimeTelemetry(ctx); err != nil {
		log.Debug().Err(err).Msg("Failed to report runtime telemetry")
	}

	// Handle rejected leases
	if len(resp.RejectedLeaseIds) > 0 {
		log.Warn().
			Int("count", len(resp.RejectedLeaseIds)).
			Msg("Leases rejected by coordinator")

		// Cancel tasks with rejected leases
		h.agent.mu.Lock()
		for _, leaseID := range resp.RejectedLeaseIds {
			if lease, ok := h.agent.activeLeases[leaseID]; ok {
				if task, ok := h.agent.activeTasks[lease.TaskID]; ok {
					task.Cancel()
				}
			}
		}
		h.agent.mu.Unlock()
	}

	// Update server time if needed (for clock sync)
	_ = resp.ServerTime
}

func (h *Heartbeat) handleConnectionError(ctx context.Context, err error) {
	// Only one goroutine should replace the shared connection at a time;
	// otherwise a late reconnect could close a connection other task
	// submissions are using.
	if !h.agent.reconnectMu.TryLock() {
		return
	}
	defer h.agent.reconnectMu.Unlock()

	log.Error().Err(err).Msg("Connection to coordinator lost, attempting to reconnect")

	// Try to reconnect with exponential backoff
	delay := h.agent.config.ReconnectInitialDelay
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
			log.Info().Dur("delay", delay).Msg("Attempting to reconnect...")

			if err := h.agent.connect(ctx); err != nil {
				log.Warn().Err(err).Msg("Reconnection failed")
				delay = time.Duration(float64(delay) * h.agent.config.ReconnectMultiplier)
				if delay > h.agent.config.ReconnectMaxDelay {
					delay = h.agent.config.ReconnectMaxDelay
				}
				continue
			}

			// Re-register
			if err := h.agent.register(ctx); err != nil {
				log.Error().Err(err).Msg("Re-registration failed")
				delay = time.Duration(float64(delay) * h.agent.config.ReconnectMultiplier)
				if delay > h.agent.config.ReconnectMaxDelay {
					delay = h.agent.config.ReconnectMaxDelay
				}
				continue
			}

			log.Info().Msg("Successfully reconnected to coordinator")
			return
		}
	}
}


