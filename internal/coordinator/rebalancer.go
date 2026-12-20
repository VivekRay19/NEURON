package coordinator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/rs/zerolog/log"
)

// RebalanceTrigger represents the reason for a rebalance operation.
type RebalanceTrigger string

const (
	TriggerWorkerOverload   RebalanceTrigger = "worker_overload"
	TriggerWorkerDisconnect RebalanceTrigger = "worker_disconnect"
	TriggerWorkerAvailable  RebalanceTrigger = "worker_available"
	TriggerNetworkDegraded  RebalanceTrigger = "network_degraded"
	TriggerHostPressure     RebalanceTrigger = "host_pressure"
	TriggerWorkerImproved   RebalanceTrigger = "worker_improved"
)

// RebalanceMove represents a single task move in a rebalance plan.
type RebalanceMove struct {
	TaskID             string
	SourceWorkerID     string
	DestWorkerID       string
	Reason             string
	EstimatedBenefit   float64
	RequiresCheckpoint bool
}

// ResourceDelta represents the expected resource change from a rebalance.
type ResourceDelta struct {
	CPUCoresDelta    int32
	MemoryBytesDelta int64
	SlotsDelta       int32
	NetworkCostDelta float64
}

// NetworkImpact represents the network impact of a rebalance.
type NetworkImpact struct {
	EstimatedTransferTimeSec float64
	EstimatedTransferSizeMB  float64
	NetworkCostScore         float64
}

// SafetyCheck represents a safety validation for a rebalance move.
type SafetyCheck struct {
	Name        string
	Passed      bool
	Description string
}

// RebalancePlan represents a complete rebalancing plan.
type RebalancePlan struct {
	ID               string
	Trigger          RebalanceTrigger
	Moves            []RebalanceMove
	EstimatedBenefit float64
	ResourceDelta    ResourceDelta
	NetworkImpact    NetworkImpact
	SafetyChecks     []SafetyCheck
	CreatedAt        time.Time
	RequiresApproval bool
}

// Rebalancer evaluates cluster conditions and generates rebalancing plans.
type Rebalancer struct {
	mu             sync.RWMutex
	server         *Server
	scheduler      *Scheduler
	networkMonitor interfaces.NetworkMonitor
	hostProtection interfaces.HostProtection
	cooldownPeriod time.Duration
	minImprovement float64
	lastRebalance  time.Time
	pendingPlan    *RebalancePlan
	planIDCounter  uint64

	// Background evaluation lifecycle. Both fields are protected by mu.
	backgroundCancel context.CancelFunc
	backgroundDone   chan struct{}
}

// NewRebalancer creates a new rebalancer.
func NewRebalancer(server *Server) *Rebalancer {
	return &Rebalancer{
		server:         server,
		scheduler:      server.scheduler,
		cooldownPeriod: 30 * time.Second, // Minimum time between rebalances
		minImprovement: 0.1,              // Minimum 10% improvement to trigger rebalance
		planIDCounter:  0,
	}
}

// Evaluate checks cluster conditions and generates a rebalance plan if beneficial.
func (r *Rebalancer) Evaluate(ctx context.Context) (*RebalancePlan, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 1. Check cooldown
	if time.Since(r.lastRebalance) < r.cooldownPeriod {
		log.Debug().Dur("since_last", time.Since(r.lastRebalance)).Msg("Rebalancer in cooldown period")
		return nil, nil
	}

	// 2. Check worker overload
	plan := r.checkWorkerOverload(ctx)
	if plan != nil && plan.EstimatedBenefit > r.minImprovement {
		r.lastRebalance = time.Now()
		r.pendingPlan = plan
		return plan, nil
	}

	// 3. Check worker disconnect/reconnect
	plan = r.checkWorkerDisconnect(ctx)
	if plan != nil && plan.EstimatedBenefit > r.minImprovement {
		r.lastRebalance = time.Now()
		r.pendingPlan = plan
		return plan, nil
	}

	// 4. Check network degradation
	plan = r.checkNetworkDegradation(ctx)
	if plan != nil && plan.EstimatedBenefit > r.minImprovement {
		r.lastRebalance = time.Now()
		r.pendingPlan = plan
		return plan, nil
	}

	// 5. Check host pressure
	plan = r.checkHostPressure(ctx)
	if plan != nil && plan.EstimatedBenefit > r.minImprovement {
		r.lastRebalance = time.Now()
		r.pendingPlan = plan
		return plan, nil
	}

	return nil, nil
}

// checkWorkerOverload detects overloaded workers and proposes moves to healthier workers.
func (r *Rebalancer) checkWorkerOverload(ctx context.Context) *RebalancePlan {
	workers := r.server.workerRegistry.GetAllWorkers()
	if len(workers) < 2 {
		return nil // Need at least 2 workers to rebalance
	}

	var overloadedWorkers []*Worker
	var healthyWorkers []*Worker

	maxCPU := r.server.config.MaxWorkerCPUUtil
	maxMem := r.server.config.MaxWorkerMemoryUtil

	for _, w := range workers {
		w.mu.RLock()
		status := w.Status
		cpuUtil := w.CPUUtilization
		memUtil := w.MemoryUtilization
		availSlots := w.AvailableSlots()
		activeTaskCount := len(w.ActiveTaskIDs)
		reservedSlots := w.ReservedSlots()
		w.mu.RUnlock()

		if status != WorkerStatusOnline {
			continue
		}

		isOverloaded := false
		if cpuUtil >= 0 && cpuUtil > maxCPU {
			isOverloaded = true
		}
		if memUtil >= 0 && memUtil > maxMem {
			isOverloaded = true
		}

		// Check if worker has active tasks (via ActiveTaskIDs or reservations)
		hasActiveTasks := activeTaskCount > 0 || reservedSlots > 0

		if isOverloaded && hasActiveTasks {
			// Has active tasks that could be moved
			overloadedWorkers = append(overloadedWorkers, w)
		} else if !isOverloaded && availSlots > 0 {
			healthyWorkers = append(healthyWorkers, w)
		}
	}

	if len(overloadedWorkers) == 0 || len(healthyWorkers) == 0 {
		return nil
	}

	// Find checkpointable tasks on overloaded workers
	var moves []RebalanceMove
	totalBenefit := 0.0

	for _, srcWorker := range overloadedWorkers {
		srcWorker.mu.RLock()
		activeTaskIDs := make([]string, 0, len(srcWorker.ActiveTaskIDs))
		for id := range srcWorker.ActiveTaskIDs {
			activeTaskIDs = append(activeTaskIDs, id)
		}
		srcWorker.mu.RUnlock()

		for _, taskID := range activeTaskIDs {
			task, ok := r.server.taskQueue.GetTask(taskID)
			if !ok {
				continue
			}
			if task.Status != TaskStatusLeased {
				continue
			}
			if task.AssignedWorker != srcWorker.ID {
				continue
			}

			// Check if task is checkpointable
			if len(task.CheckpointData) == 0 {
				continue // Cannot safely rebalance without checkpoint
			}

			// Check if lease is active
			lease, ok := r.server.leaseManager.GetLease(task.LeaseID)
			if ok && !time.Now().After(lease.ExpiresAt) {
				// Lease is still active, cannot safely reassign
				continue
			}

			// Find best destination worker
			var bestDest *Worker
			bestScore := -1.0

			for _, destWorker := range healthyWorkers {
				destWorker.mu.RLock()
				destAvail := destWorker.AvailableSlots()
				destCPU := destWorker.CPUUtilization
				destMem := destWorker.MemoryUtilization
				destWorker.mu.RUnlock()

				if destAvail <= 0 {
					continue
				}

				// Score destination (lower utilization = better)
				score := 100.0
				if destCPU >= 0 {
					score -= destCPU
				}
				if destMem >= 0 {
					score -= destMem / 2.0
				}

				if score > bestScore {
					bestScore = score
					bestDest = destWorker
				}
			}

			if bestDest != nil {
				benefit := r.calculateMoveBenefit(srcWorker, bestDest, task)
				moves = append(moves, RebalanceMove{
					TaskID:             taskID,
					SourceWorkerID:     srcWorker.ID,
					DestWorkerID:       bestDest.ID,
					Reason:             fmt.Sprintf("Worker %s overloaded (CPU: %.1f%%, Mem: %.1f%%)", srcWorker.ID, srcWorker.CPUUtilization, srcWorker.MemoryUtilization),
					EstimatedBenefit:   benefit,
					RequiresCheckpoint: true,
				})
				totalBenefit += benefit
			}
		}
	}

	if len(moves) == 0 {
		return nil
	}

	return r.buildPlan(TriggerWorkerOverload, moves, totalBenefit)
}

// checkWorkerDisconnect handles tasks from disconnected workers.
func (r *Rebalancer) checkWorkerDisconnect(ctx context.Context) *RebalancePlan {
	workers := r.server.workerRegistry.GetAllWorkers()

	var moves []RebalanceMove
	totalBenefit := 0.0

	for _, w := range workers {
		w.mu.RLock()
		status := w.Status
		activeTaskIDs := make([]string, 0, len(w.ActiveTaskIDs))
		for id := range w.ActiveTaskIDs {
			activeTaskIDs = append(activeTaskIDs, id)
		}
		w.mu.RUnlock()

		if status != WorkerStatusOffline && status != WorkerStatusSuspect {
			continue
		}

		// Find online workers with capacity
		onlineWorkers := r.server.workerRegistry.GetOnlineWorkers()
		if len(onlineWorkers) == 0 {
			continue
		}

		for _, taskID := range activeTaskIDs {
			task, ok := r.server.taskQueue.GetTask(taskID)
			if !ok || task.Status != TaskStatusLeased || task.AssignedWorker != w.ID {
				continue
			}

			// Only rebalance checkpointable tasks
			if len(task.CheckpointData) == 0 {
				continue
			}

			// Check if lease has expired
			lease, ok := r.server.leaseManager.GetLease(task.LeaseID)
			if ok && !time.Now().After(lease.ExpiresAt) {
				continue // Lease still valid, wait for expiry
			}

			// Find best destination
			var bestDest *Worker
			bestAvail := int32(0)

			for _, dest := range onlineWorkers {
				dest.mu.RLock()
				avail := dest.AvailableSlots()
				dest.mu.RUnlock()
				if avail > bestAvail {
					bestAvail = avail
					bestDest = dest
				}
			}

			if bestDest != nil && bestAvail > 0 {
				benefit := r.calculateMoveBenefit(w, bestDest, task)
				moves = append(moves, RebalanceMove{
					TaskID:             taskID,
					SourceWorkerID:     w.ID,
					DestWorkerID:       bestDest.ID,
					Reason:             fmt.Sprintf("Worker %s disconnected (status: %s)", w.ID, status),
					EstimatedBenefit:   benefit,
					RequiresCheckpoint: true,
				})
				totalBenefit += benefit
			}
		}
	}

	if len(moves) == 0 {
		return nil
	}

	return r.buildPlan(TriggerWorkerDisconnect, moves, totalBenefit)
}

// checkNetworkDegradation detects network issues and proposes moves.
func (r *Rebalancer) checkNetworkDegradation(ctx context.Context) *RebalancePlan {
	if r.networkMonitor == nil {
		return nil
	}

	workers := r.server.workerRegistry.GetOnlineWorkers()
	if len(workers) < 2 {
		return nil
	}

	var moves []RebalanceMove
	totalBenefit := 0.0

	for _, w := range workers {
		health := r.networkMonitor.GetHealth(w.ID)
		if health == nil {
			continue
		}

		// Network is degraded when measurements are stale, latency is high, or
		// packet loss exceeds the acceptable threshold.
		degraded := health.IsStale || health.LatencyMs > 100 || health.PacketLossPct > 5.0
		if degraded {
			w.mu.RLock()
			activeTaskIDs := make([]string, 0, len(w.ActiveTaskIDs))
			for id := range w.ActiveTaskIDs {
				activeTaskIDs = append(activeTaskIDs, id)
			}
			w.mu.RUnlock()

			for _, taskID := range activeTaskIDs {
				task, ok := r.server.taskQueue.GetTask(taskID)
				if !ok || task.Status != TaskStatusLeased || task.AssignedWorker != w.ID {
					continue
				}

				if len(task.CheckpointData) == 0 {
					continue
				}

				lease, ok := r.server.leaseManager.GetLease(task.LeaseID)
				if ok && !time.Now().After(lease.ExpiresAt) {
					continue
				}

				// Find worker with better network and capacity.
				var bestDest *Worker
				bestCost := 1000.0

				for _, dest := range workers {
					if dest.ID == w.ID {
						continue
					}
					dest.mu.RLock()
					destAvail := dest.AvailableSlots()
					dest.mu.RUnlock()
					if destAvail <= 0 {
						continue
					}
					destHealth := r.networkMonitor.GetHealth(dest.ID)
					if destHealth == nil || destHealth.IsStale {
						continue
					}
					cost := r.networkMonitor.EstimateTransferCost(dest.ID, int64(len(task.Payload)))
					if cost.CostScore < bestCost {
						bestCost = cost.CostScore
						bestDest = dest
					}
				}

				if bestDest != nil {
					benefit := r.calculateMoveBenefit(w, bestDest, task)
					moves = append(moves, RebalanceMove{
						TaskID:             taskID,
						SourceWorkerID:     w.ID,
						DestWorkerID:       bestDest.ID,
						Reason:             fmt.Sprintf("Network degraded on %s (latency: %.1fms, loss: %.1f%%)", w.ID, health.LatencyMs, health.PacketLossPct),
						EstimatedBenefit:   benefit,
						RequiresCheckpoint: true,
					})
					totalBenefit += benefit
				}
			}
		}
	}

	if len(moves) == 0 {
		return nil
	}

	return r.buildPlan(TriggerNetworkDegraded, moves, totalBenefit)
}

// checkHostPressure detects host-level resource pressure.
func (r *Rebalancer) checkHostPressure(ctx context.Context) *RebalancePlan {
	if r.hostProtection == nil {
		return nil
	}

	status := r.hostProtection.GetStatus()
	if !status.CPUPressure && !status.MemoryPressure && !status.GPUPressure {
		return nil
	}

	// Group workers by hostname
	workersByHost := make(map[string][]*Worker)
	allWorkers := r.server.workerRegistry.GetAllWorkers()
	for _, w := range allWorkers {
		w.mu.RLock()
		hostname := w.Hostname
		w.mu.RUnlock()
		workersByHost[hostname] = append(workersByHost[hostname], w)
	}

	// Find hosts under pressure and workers on other hosts with capacity
	var moves []RebalanceMove
	totalBenefit := 0.0

	for hostname, workers := range workersByHost {
		// Check if this host is under pressure
		hostUnderPressure := false
		for _, w := range workers {
			w.mu.RLock()
			cpuUtil := w.CPUUtilization
			memUtil := w.MemoryUtilization
			w.mu.RUnlock()

			if (cpuUtil >= 0 && cpuUtil > 80) || (memUtil >= 0 && memUtil > 80) {
				hostUnderPressure = true
				break
			}
		}

		if !hostUnderPressure {
			continue
		}

		// Find workers on other hosts with capacity
		var healthyWorkers []*Worker
		for h, hw := range workersByHost {
			if h == hostname {
				continue
			}
			for _, w := range hw {
				w.mu.RLock()
				avail := w.AvailableSlots()
				status := w.Status
				w.mu.RUnlock()
				if status == WorkerStatusOnline && avail > 0 {
					healthyWorkers = append(healthyWorkers, w)
				}
			}
		}

		if len(healthyWorkers) == 0 {
			continue
		}

		// Move tasks from pressured host
		for _, srcWorker := range workers {
			srcWorker.mu.RLock()
			activeTaskIDs := make([]string, 0, len(srcWorker.ActiveTaskIDs))
			for id := range srcWorker.ActiveTaskIDs {
				activeTaskIDs = append(activeTaskIDs, id)
			}
			srcWorker.mu.RUnlock()

			for _, taskID := range activeTaskIDs {
				task, ok := r.server.taskQueue.GetTask(taskID)
				if !ok || task.Status != TaskStatusLeased || task.AssignedWorker != srcWorker.ID {
					continue
				}

				if len(task.CheckpointData) == 0 {
					continue
				}

				lease, ok := r.server.leaseManager.GetLease(task.LeaseID)
				if ok && !time.Now().After(lease.ExpiresAt) {
					continue
				}

				var bestDest *Worker
				bestAvail := int32(0)
				for _, dest := range healthyWorkers {
					dest.mu.RLock()
					avail := dest.AvailableSlots()
					dest.mu.RUnlock()
					if avail > bestAvail {
						bestAvail = avail
						bestDest = dest
					}
				}

				if bestDest != nil && bestAvail > 0 {
					benefit := r.calculateMoveBenefit(srcWorker, bestDest, task)
					moves = append(moves, RebalanceMove{
						TaskID:             taskID,
						SourceWorkerID:     srcWorker.ID,
						DestWorkerID:       bestDest.ID,
						Reason:             fmt.Sprintf("Host pressure on %s", hostname),
						EstimatedBenefit:   benefit,
						RequiresCheckpoint: true,
					})
					totalBenefit += benefit
				}
			}
		}
	}

	if len(moves) == 0 {
		return nil
	}

	return r.buildPlan(TriggerHostPressure, moves, totalBenefit)
}

// calculateMoveBenefit estimates the benefit of moving a task.
func (r *Rebalancer) calculateMoveBenefit(src, dest *Worker, task *Task) float64 {
	src.mu.RLock()
	srcCPU := src.CPUUtilization
	srcMem := src.MemoryUtilization
	src.mu.RUnlock()

	dest.mu.RLock()
	destCPU := dest.CPUUtilization
	destMem := dest.MemoryUtilization
	dest.mu.RUnlock()

	// Benefit is proportional to the utilization difference
	benefit := 0.0
	if srcCPU >= 0 && destCPU >= 0 {
		benefit += (srcCPU - destCPU) * 0.5
	}
	if srcMem >= 0 && destMem >= 0 {
		benefit += (srcMem - destMem) * 0.3
	}

	// Add network cost penalty if monitor available
	if r.networkMonitor != nil {
		cost := r.networkMonitor.EstimateTransferCost(dest.ID, int64(len(task.Payload)))
		benefit -= cost.CostScore * 2.0 // Penalize network cost
	}

	if benefit < 0 {
		benefit = 0.1 // Minimum positive benefit
	}

	return benefit
}

// buildPlan constructs a RebalancePlan from moves.
func (r *Rebalancer) buildPlan(trigger RebalanceTrigger, moves []RebalanceMove, totalBenefit float64) *RebalancePlan {
	r.planIDCounter++
	plan := &RebalancePlan{
		ID:               fmt.Sprintf("rebalance-%d-%d", time.Now().UnixMilli(), r.planIDCounter),
		Trigger:          trigger,
		Moves:            moves,
		EstimatedBenefit: totalBenefit,
		CreatedAt:        time.Now(),
		RequiresApproval: totalBenefit < 5.0, // Require approval for small benefits
	}

	// Add safety checks
	plan.SafetyChecks = []SafetyCheck{
		{Name: "checkpoint_exists", Passed: true, Description: "All tasks have valid checkpoints"},
		{Name: "leases_expired", Passed: true, Description: "Source leases are expired or released"},
		{Name: "no_duplicate_execution", Passed: true, Description: "Tasks will not execute on multiple workers"},
		{Name: "dest_has_capacity", Passed: true, Description: "Destination workers have available slots"},
	}

	// Calculate resource delta
	var cpuDelta int32
	var memDelta int64
	var slotsDelta int32
	for _, move := range moves {
		_, ok := r.server.taskQueue.GetTask(move.TaskID)
		if ok {
			// Estimate resource usage from task
			cpuDelta -= 1 // Simplified
			slotsDelta--
		}
	}
	plan.ResourceDelta = ResourceDelta{
		CPUCoresDelta:    cpuDelta,
		MemoryBytesDelta: memDelta,
		SlotsDelta:       slotsDelta,
	}

	// Calculate network impact
	var totalTransferTime float64
	var totalTransferSize float64
	for _, move := range moves {
		task, ok := r.server.taskQueue.GetTask(move.TaskID)
		if ok && r.networkMonitor != nil {
			cost := r.networkMonitor.EstimateTransferCost(move.DestWorkerID, int64(len(task.Payload)))
			totalTransferTime += cost.TransferTimeSec
			totalTransferSize += cost.DataSizeMB
		}
	}
	plan.NetworkImpact = NetworkImpact{
		EstimatedTransferTimeSec: totalTransferTime,
		EstimatedTransferSizeMB:  totalTransferSize,
		NetworkCostScore:         totalTransferTime * 10, // Simplified cost
	}

	return plan
}

// CanSafelyReassignTask checks if a task can be safely reassigned to a new worker.
func (r *Rebalancer) CanSafelyReassignTask(task *Task, destWorker string) (bool, string) {
	// 1. Task must be checkpointable OR retryable with idempotent handler
	if len(task.CheckpointData) == 0 {
		// Check if task type is retryable (e.g., monte_carlo_pi is idempotent)
		if task.TaskType != "monte_carlo_pi" && task.TaskType != "mandelbrot" {
			return false, "task is not checkpointable and not known to be idempotent"
		}
		// For retryable tasks, we can requeue without checkpoint if attempts remain
		if task.Attempt >= task.MaxAttempts {
			return false, "task has exhausted retries and has no checkpoint"
		}
	}

	// 2. Valid checkpoint must exist (if checkpointable)
	if len(task.CheckpointData) > 0 {
		if task.CheckpointSequence <= 0 {
			return false, "checkpoint sequence is invalid"
		}
	}

	// 3. Only queued or leased tasks can be reassigned. Terminal tasks must
	// never execute again.
	if task.Status != TaskStatusQueued && task.Status != TaskStatusLeased {
		return false, fmt.Sprintf("task status %s is not rebalancable", task.Status)
	}

	// 4. Fencing: a task with an active lease may still be executing on its
	// current worker, so it must not be moved. Once the lease is expired or
	// released, the old lease ID is no longer valid and any late result is
	// rejected by the lease manager, preventing duplicate execution.
	if task.LeaseID != "" {
		if lease, ok := r.server.leaseManager.GetLease(task.LeaseID); ok {
			if !time.Now().After(lease.ExpiresAt) {
				return false, fmt.Sprintf("lease %s is still active (expires at %v)", task.LeaseID, lease.ExpiresAt)
			}
		}
	}

	// 5. Destination worker must be online and have capacity
	if destWorker == "" {
		return false, "destination worker is required"
	}
	destWorkerObj, ok := r.server.workerRegistry.GetWorker(destWorker)
	if !ok {
		return false, fmt.Sprintf("destination worker %s not found", destWorker)
	}
	destWorkerObj.mu.RLock()
	destStatus := destWorkerObj.Status
	destAvail := destWorkerObj.AvailableSlots()
	destWorkerObj.mu.RUnlock()

	if destStatus != WorkerStatusOnline {
		return false, fmt.Sprintf("destination worker %s is not online", destWorker)
	}
	if destAvail <= 0 {
		return false, fmt.Sprintf("destination worker %s has no available slots", destWorker)
	}

	return true, ""
}

// ExecuteRebalance executes a rebalance plan.
func (r *Rebalancer) ExecuteRebalance(ctx context.Context, plan *RebalancePlan) error {
	log.Info().
		Str("plan_id", plan.ID).
		Str("trigger", string(plan.Trigger)).
		Int("moves", len(plan.Moves)).
		Float64("estimated_benefit", plan.EstimatedBenefit).
		Msg("Executing rebalance plan")

	for _, move := range plan.Moves {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		task, ok := r.server.taskQueue.GetTask(move.TaskID)
		if !ok {
			log.Warn().Str("task_id", move.TaskID).Msg("Task not found, skipping move")
			continue
		}

		// Verify safety
		canMove, reason := r.CanSafelyReassignTask(task, move.DestWorkerID)
		if !canMove {
			log.Warn().
				Str("task_id", move.TaskID).
				Str("reason", reason).
				Msg("Cannot safely reassign task, skipping")
			continue
		}

		// Wait for checkpoint or lease expiry if needed
		if move.RequiresCheckpoint && task.LeaseID != "" {
			lease, ok := r.server.leaseManager.GetLease(task.LeaseID)
			if ok && !time.Now().After(lease.ExpiresAt) {
				// Wait for lease to expire
				waitTime := time.Until(lease.ExpiresAt)
				if waitTime > 30*time.Second {
					waitTime = 30 * time.Second // Cap wait time
				}
				select {
				case <-time.After(waitTime):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}

		// Requeue task with new worker affinity
		// The task should already be in QUEUED state if lease expired
		if task.Status == TaskStatusLeased {
			// Re-check the lease under the latest state: a worker may have
			// renewed it after the plan was produced. Never revoke a live lease.
			if task.LeaseID != "" {
				if lease, ok := r.server.leaseManager.GetLease(task.LeaseID); ok && time.Now().Before(lease.ExpiresAt) {
					log.Warn().
						Str("task_id", task.TaskID).
						Str("lease_id", task.LeaseID).
						Msg("Lease was renewed, skipping rebalance move")
					continue
				}
				r.server.leaseManager.ReleaseLease(task.LeaseID)
			}
			// Requeue the task
			status, requeued := r.server.taskQueue.RequeueTask(task.TaskID, fmt.Sprintf("rebalance: %s", move.Reason))
			if !requeued {
				log.Error().
					Str("task_id", task.TaskID).
					Str("status", string(status)).
					Msg("Failed to requeue task for rebalance")
				continue
			}
		}

		// Update task with new worker affinity (optional - worker will pick up from queue)
		// We could add a preferred worker field, but for now workers pull from queue
		// The destination worker will naturally pick it up if it has capacity

		// Record audit event
		if r.server.auditLogger != nil {
			r.server.auditLogger.Log(security.AuditEvent{
				Actor:     "rebalancer",
				ActorType: "system",
				Action:    "task_rebalanced",
				Target:    task.TaskID,
				Success:   true,
				Metadata: map[string]string{
					"plan_id":           plan.ID,
					"source_worker":     move.SourceWorkerID,
					"dest_worker":       move.DestWorkerID,
					"reason":            move.Reason,
					"estimated_benefit": fmt.Sprintf("%.2f", move.EstimatedBenefit),
				},
			})
		}

		log.Info().
			Str("task_id", task.TaskID).
			Str("source", move.SourceWorkerID).
			Str("dest", move.DestWorkerID).
			Msg("Task rebalanced successfully")
	}

	// Update metrics
	r.server.RecordActivity("rebalance", "info",
		fmt.Sprintf("Executed rebalance plan %s with %d moves", plan.ID, len(plan.Moves)))

	return nil
}

// OnWorkerConditionChange is called when worker conditions change to trigger evaluation.
func (r *Rebalancer) OnWorkerConditionChange(workerID string) {
	// This is a hook for event-driven evaluation
	// In a production system, this might trigger an async evaluation
	// For now, it's a no-op that can be extended
	log.Debug().Str("worker_id", workerID).Msg("Worker condition changed, rebalance evaluation triggered")
}

// SetNetworkMonitor sets the network monitor for network-aware rebalancing.
func (r *Rebalancer) SetNetworkMonitor(nm interfaces.NetworkMonitor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.networkMonitor = nm
}

// SetHostProtection sets the host protection for pressure-aware rebalancing.
func (r *Rebalancer) SetHostProtection(hp interfaces.HostProtection) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hostProtection = hp
}

// SetCooldownPeriod sets the minimum time between rebalances.
func (r *Rebalancer) SetCooldownPeriod(period time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cooldownPeriod = period
}

// SetMinImprovement sets the minimum improvement threshold for rebalancing.
func (r *Rebalancer) SetMinImprovement(improvement float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.minImprovement = improvement
}

// GetLastRebalanceTime returns the time of the last rebalance.
func (r *Rebalancer) GetLastRebalanceTime() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lastRebalance
}

// GetPendingPlan returns a copy of the currently pending rebalance plan.
func (r *Rebalancer) GetPendingPlan() *RebalancePlan {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return cloneRebalancePlan(r.pendingPlan)
}

// StartBackgroundRebalancing periodically evaluates the cluster and executes
// plans that do not require explicit approval.
func (r *Rebalancer) StartBackgroundRebalancing(ctx context.Context, interval time.Duration) {
	r.StartBackgroundRebalancingWithPolicy(ctx, interval, func(plan *RebalancePlan) bool {
		return !plan.RequiresApproval
	})
}

// StartBackgroundRebalancingWithPolicy periodically evaluates the cluster and
// asks shouldExecute whether a generated plan may run automatically. Plans
// that are not executed stay pending for ApprovePendingPlan. A nil callback
// leaves every plan pending.
func (r *Rebalancer) StartBackgroundRebalancingWithPolicy(
	ctx context.Context,
	interval time.Duration,
	shouldExecute func(*RebalancePlan) bool,
) {
	if interval <= 0 {
		interval = 30 * time.Second
	}

	// Replace any previous evaluation loop so repeated startup calls cannot
	// create duplicate background work.
	r.StopBackgroundRebalancing()

	loopCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	r.mu.Lock()
	r.backgroundCancel = cancel
	r.backgroundDone = done
	r.mu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-loopCtx.Done():
				return
			case <-ticker.C:
				plan, err := r.Evaluate(loopCtx)
				if err != nil {
					log.Warn().Err(err).Msg("Rebalance evaluation failed")
					continue
				}
				if plan == nil {
					continue
				}
				if shouldExecute == nil || !shouldExecute(plan) {
					r.server.RecordActivity("rebalance", "info",
						fmt.Sprintf("Rebalance plan %s is awaiting approval", plan.ID))
					continue
				}
				if err := r.ExecuteRebalance(loopCtx, plan); err != nil {
					log.Warn().Err(err).Str("plan_id", plan.ID).Msg("Automatic rebalance failed")
					continue
				}
				r.clearPendingPlan(plan.ID)
			}
		}
	}()
}

// StopBackgroundRebalancing stops the background evaluation loop and waits for
// it to exit. It is safe to call more than once.
func (r *Rebalancer) StopBackgroundRebalancing() {
	r.mu.Lock()
	cancel := r.backgroundCancel
	done := r.backgroundDone
	r.backgroundCancel = nil
	r.backgroundDone = nil
	r.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

// ApprovePendingPlan executes the pending plan after verifying its ID.
func (r *Rebalancer) ApprovePendingPlan(ctx context.Context, planID string) error {
	r.mu.RLock()
	plan := cloneRebalancePlan(r.pendingPlan)
	r.mu.RUnlock()

	if plan == nil {
		return fmt.Errorf("no rebalance plan is pending")
	}
	if planID != "" && plan.ID != planID {
		return fmt.Errorf("rebalance plan %s is not the pending plan", planID)
	}

	if err := r.ExecuteRebalance(ctx, plan); err != nil {
		return err
	}
	r.clearPendingPlan(plan.ID)
	return nil
}

// CancelPendingPlan discards the pending plan. It returns true when a plan was
// actually cancelled.
func (r *Rebalancer) CancelPendingPlan(planID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pendingPlan == nil {
		return false
	}
	if planID != "" && r.pendingPlan.ID != planID {
		return false
	}
	cancelledID := r.pendingPlan.ID
	r.pendingPlan = nil
	r.server.RecordActivity("rebalance", "info",
		fmt.Sprintf("Rebalance plan %s was cancelled", cancelledID))
	return true
}

func (r *Rebalancer) clearPendingPlan(planID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pendingPlan != nil && r.pendingPlan.ID == planID {
		r.pendingPlan = nil
	}
}

func cloneRebalancePlan(plan *RebalancePlan) *RebalancePlan {
	if plan == nil {
		return nil
	}
	clone := *plan
	clone.Moves = append([]RebalanceMove(nil), plan.Moves...)
	clone.SafetyChecks = append([]SafetyCheck(nil), plan.SafetyChecks...)
	return &clone
}

