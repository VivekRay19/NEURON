package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/execution"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

const (
	defaultTaskBatchSize = 1_000_000
	maxTasksPerJob       = 50_000
	maxSamplesPerJob     = 1_000_000_000_000

	// LocalWorkerID is the worker ID used by the bundled host worker. Host
	// protection only applies to this worker; remote workers are unaffected by
	// the local user's foreground activity.
	LocalWorkerID = "host-worker"
)

// Scheduler handles task scheduling and distribution.
type Scheduler struct {
	server *Server

	depsMu         sync.RWMutex
	networkMonitor interfaces.NetworkMonitor
	hostProtection interfaces.HostProtection
	runtimeCompat  *RuntimeCompatibilityEngine

	mu           sync.Mutex
	running      bool
	reaperTicker *time.Ticker
	reaperDone   chan struct{}
	wg           sync.WaitGroup

	// failedOverTasks tracks tasks that have been failed over to a replacement
	// worker, so that recovery events can accurately reflect replacement
	// execution outcomes.
	failedOverTasks map[string]bool
	failedOverMu    sync.Mutex
}

// NewScheduler creates a new scheduler.
func NewScheduler(server *Server) *Scheduler {
	s := &Scheduler{server: server}
	s.runtimeCompat = NewRuntimeCompatibilityEngine(server)
	s.failedOverTasks = make(map[string]bool)
	return s
}

// SetNetworkMonitor configures the network monitor used for network-aware
// worker scoring.
func (s *Scheduler) SetNetworkMonitor(nm interfaces.NetworkMonitor) {
	s.depsMu.Lock()
	defer s.depsMu.Unlock()
	s.networkMonitor = nm
}

// SetHostProtection configures host protection used to throttle local
// scheduling scores.
func (s *Scheduler) SetHostProtection(hp interfaces.HostProtection) {
	s.depsMu.Lock()
	defer s.depsMu.Unlock()
	s.hostProtection = hp
}

// NetworkMonitor returns the configured network monitor, if any.
func (s *Scheduler) NetworkMonitor() interfaces.NetworkMonitor {
	s.depsMu.RLock()
	defer s.depsMu.RUnlock()
	return s.networkMonitor
}

// HostProtection returns the configured host protection, if any.
func (s *Scheduler) HostProtection() interfaces.HostProtection {
	s.depsMu.RLock()
	defer s.depsMu.RUnlock()
	return s.hostProtection
}

// RuntimeCompatibility returns the runtime compatibility engine.
func (s *Scheduler) RuntimeCompatibility() *RuntimeCompatibilityEngine {
	return s.runtimeCompat
}

// SetRuntimeCompatibility sets the runtime compatibility engine.
func (s *Scheduler) SetRuntimeCompatibility(rce *RuntimeCompatibilityEngine) {
	s.runtimeCompat = rce
}

// Start starts the scheduler background processes. It is idempotent.
func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return
	}
	s.running = true
	s.reaperDone = make(chan struct{})
	s.reaperTicker = time.NewTicker(5 * time.Second)
	s.wg.Add(1)
	go s.leaseReaper()
	log.Info().Msg("Scheduler started")
}

// Stop stops the scheduler. It is safe to call more than once.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	if s.reaperTicker != nil {
		s.reaperTicker.Stop()
	}
	close(s.reaperDone)
	s.mu.Unlock()

	s.wg.Wait()
	log.Info().Msg("Scheduler stopped")
}

// RecoverNow performs one synchronous recovery pass. It is called at startup
// so orphaned leases are repaired before workers reconnect.
func (s *Scheduler) RecoverNow() {
	s.recoverExpiredLeases()
	s.checkWorkerHealth()
	s.server.aggregator.ReconcileJobs()
}

// OnWorkerAvailable is called when a worker becomes available.
func (s *Scheduler) OnWorkerAvailable(worker *Worker) {
	// Workers pull tasks through LeaseTask. This hook exists for diagnostics and
	// future push-based scheduling.
	log.Debug().Str("worker_id", worker.ID).Msg("Worker available for tasks")
}

// OnWorkerUnregistered is called when a worker unregisters.
func (s *Scheduler) OnWorkerUnregistered(workerID string, activeTaskIDs, activeLeaseIDs []string) {
	log.Info().
		Str("worker_id", workerID).
		Int("active_tasks", len(activeTaskIDs)).
		Int("active_leases", len(activeLeaseIDs)).
		Msg("Worker unregistered, recovering tasks")

	for _, taskID := range activeTaskIDs {
		task, ok := s.server.taskQueue.GetTask(taskID)
		if !ok || task.AssignedWorker != workerID {
			continue
		}
		if task.Status != TaskStatusLeased {
			continue
		}
		s.server.leaseManager.ReleaseLease(task.LeaseID)
		if status, requeued := s.server.taskQueue.RequeueTask(taskID, "worker unregistered"); requeued {
			log.Info().Str("task_id", taskID).Str("status", string(status)).Msg("Task requeued after worker unregistration")
		}
	}

	// Clear any remaining reserved slots for this worker
	s.server.workerRegistry.ClearReservedSlots(workerID)
}

// LeaseTask handles a worker's request for a new task.
func (s *Scheduler) LeaseTask(ctx context.Context, req *v1.LeaseTaskRequest) (*v1.LeaseTaskResponse, error) {
	if req.WorkerId == "" {
		return &v1.LeaseTaskResponse{HasTask: false, RetryDelayMs: 1000}, nil
	}

	// Check worker eligibility before dequeuing
	if !s.isWorkerEligible(req.WorkerId, req.SupportedTaskTypes) {
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 5000,
		}, nil
	}

	// Check runtime compatibility - MANDATORY, always runs regardless of EnableResourceScoring
	// Get compatible tasks for this worker based on runtime capabilities
	compatibleTaskTypes := s.getCompatibleTaskTypesForWorker(req.WorkerId, req.SupportedTaskTypes)
	if len(compatibleTaskTypes) == 0 {
		log.Debug().Str("worker_id", req.WorkerId).Msg("No compatible tasks for worker")
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 5000,
		}, nil
	}

	// Update supported types to only include compatible ones
	req.SupportedTaskTypes = compatibleTaskTypes

	// Reserve a slot anonymously to prevent over-assignment
	// before we actually dequeue a task and create the lease.
	anonReservationID, reserved := s.server.workerRegistry.ReserveAnonymous(req.WorkerId)
	if !reserved {
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 5000,
		}, nil
	}

	// Get worker's runtime capabilities for task-level compatibility check
	worker, _ := s.server.workerRegistry.GetWorker(req.WorkerId)
	var runtimeCapabilities []*v1.RuntimeCapability
	if worker != nil {
		worker.mu.RLock()
		runtimeCapabilities = worker.RuntimeCapabilities
		worker.mu.RUnlock()
	}

	task, lease, err := s.server.taskQueue.DequeueTask(
		req.WorkerId,
		req.SupportedTaskTypes,
		s.server.config.LeaseDuration,
		s.server.config.MaxRetries,
		runtimeCapabilities,
	)
	if err != nil {
		// Release anonymous reservation on error
		s.server.workerRegistry.ReleaseAnonymous(req.WorkerId, anonReservationID)
		log.Error().Err(err).Str("worker_id", req.WorkerId).Msg("Failed to dequeue task")
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 1000,
		}, nil
	}

	if task == nil {
		// No task available, release anonymous reservation
		s.server.workerRegistry.ReleaseAnonymous(req.WorkerId, anonReservationID)
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 5000,
		}, nil
	}

	// Convert anonymous reservation to lease-specific reservation
	if !s.server.workerRegistry.ConvertReservation(req.WorkerId, anonReservationID, lease.LeaseID) {
		// This should not happen, but if it does, release the anonymous
		// reservation and put the task back in the queue. Releasing only the
		// lease would leave the task stranded in LEASED with no active worker.
		s.server.workerRegistry.ReleaseAnonymous(req.WorkerId, anonReservationID)
		s.server.leaseManager.ReleaseLease(lease.LeaseID)
		if status, requeued := s.server.taskQueue.RequeueTask(task.TaskID, "slot reservation conversion failed"); !requeued {
			log.Error().
				Str("worker_id", req.WorkerId).
				Str("task_id", task.TaskID).
				Str("lease_id", lease.LeaseID).
				Str("status", string(status)).
				Msg("Failed to convert reservation and could not requeue task")
		}
		log.Error().Str("worker_id", req.WorkerId).Str("lease_id", lease.LeaseID).Msg("Failed to convert reservation to lease")
		return &v1.LeaseTaskResponse{
			HasTask:      false,
			RetryDelayMs: 1000,
		}, nil
	}

	// Build PortableTaskSpec for the task if available
	var portableTaskSpec *v1.PortableTaskSpec
	if specJSON, ok := task.Metadata["portable_task_spec"]; ok && specJSON != "" {
		var spec adapter.PortableTaskSpec
		if err := json.Unmarshal([]byte(specJSON), &spec); err == nil {
			// Populate input artifacts from job's input dependencies
			job, jobOk := s.server.aggregator.GetJob(task.JobID)
			if jobOk {
				if inputDepsRaw, ok := job.Configuration["input_dependencies"]; ok {
					if inputDepsJSON, err := json.Marshal(inputDepsRaw); err == nil {
						var inputDeps []adapter.InputDependency
						if json.Unmarshal(inputDepsJSON, &inputDeps) == nil {
							// Convert InputDependency to InputArtifact
							if spec.Input == nil {
								spec.Input = &adapter.InputContract{}
							}
							spec.Input.Artifacts = make([]adapter.InputArtifact, len(inputDeps))
							for i, dep := range inputDeps {
								spec.Input.Artifacts[i] = adapter.InputArtifact{
									AssetID:     dep.AssetID,
									Name:        dep.Name,
									SHA256:      dep.SHA256,
									SizeBytes:   dep.SizeBytes,
									ContentType: dep.ContentType,
									Required:    dep.Required,
								}
							}
						}
					}
				}
			}
			portableTaskSpec = spec.ToProto()
		}
	}

	return &v1.LeaseTaskResponse{
		HasTask:            true,
		TaskId:             task.TaskID,
		JobId:              task.JobID,
		TaskType:           task.TaskType,
		Payload:            task.Payload,
		LeaseId:            lease.LeaseID,
		Attempt:            int32(task.Attempt),
		LeaseExpiresAt:     lease.ExpiresAt.UnixMilli(),
		RetryDelayMs:       0,
		CheckpointData:     task.CheckpointData,
		CheckpointSequence: task.CheckpointSequence,
		PortableTaskSpec:   portableTaskSpec,
	}, nil
}

func (s *Scheduler) isWorkerEligible(workerID string, supportedTypes []string) bool {
	worker, ok := s.server.workerRegistry.GetWorker(workerID)
	if !ok {
		return false
	}

	// Take a consistent snapshot of the worker state under the read lock
	worker.mu.RLock()
	status := worker.Status
	lastHeartbeat := worker.LastHeartbeat
	cpuUtil := worker.CPUUtilization
	memUtil := worker.MemoryUtilization
	worker.mu.RUnlock()

	if status != WorkerStatusOnline {
		return false
	}

	capacity := s.server.workerRegistry.GetAvailableCapacity(workerID)
	if capacity <= 0 {
		return false
	}

	if s.server.config.WorkerHeartbeatStale > 0 {
		if time.Since(lastHeartbeat) > s.server.config.WorkerHeartbeatStale {
			return false
		}
	}

	// Check task type compatibility
	if len(supportedTypes) > 0 {
		supported := make(map[string]bool, len(supportedTypes))
		for _, t := range supportedTypes {
			supported[t] = true
		}
		// At least one supported type must match what the coordinator knows
		// (The task queue will filter by supported types)
		_ = supported
	}

	// Resource-aware eligibility (if enabled)
	if s.server.config.EnableResourceScoring {
		maxCPU := s.server.config.MaxWorkerCPUUtil
		maxMem := s.server.config.MaxWorkerMemoryUtil

		// CPU utilization: -1 means unavailable, don't block on unavailable
		if cpuUtil >= 0 && cpuUtil > maxCPU {
			return false
		}
		// Memory utilization: -1 means unavailable, don't block on unavailable
		if memUtil >= 0 && memUtil > maxMem {
			return false
		}
	}

	return true
}

// RuntimeCompatibilityResult holds the result of a runtime compatibility check.
type RuntimeCompatibilityResult struct {
	Compatible         bool
	Explanation        string
	Score              float64 // 0-100, higher is better
	FailedRequirements []string
}

// EvaluateRuntimeCompatibility evaluates if a worker is compatible with a portable task spec.
func (s *Scheduler) EvaluateRuntimeCompatibility(ctx context.Context, workerID string, taskSpec *adapter.PortableTaskSpec) (*RuntimeCompatibilityResult, error) {
	if s.runtimeCompat == nil {
		// No runtime compatibility engine configured - fall back to basic checks
		return &RuntimeCompatibilityResult{
			Compatible:  true,
			Explanation: "runtime compatibility engine not configured",
			Score:       50,
		}, nil
	}

	result, err := s.runtimeCompat.Evaluate(ctx, workerID, taskSpec, s.NetworkMonitor(), s.HostProtection())
	if err != nil {
		return nil, err
	}

	score := 50.0
	if result.Compatible {
		// Base score from resource suitability
		worker, _ := s.server.workerRegistry.GetWorker(result.WorkerID)
		if worker != nil {
			worker.mu.RLock()
			availSlots := worker.AvailableSlots()
			cpuUtil := worker.CPUUtilization
			memUtil := worker.MemoryUtilization
			worker.mu.RUnlock()

			score = 50.0
			// Available slots factor (more slots = higher score, up to 20 points)
			slotBonus := float64(availSlots) * 5.0
			if slotBonus > 20 {
				slotBonus = 20
			}
			score += slotBonus

			// CPU utilization factor (lower utilization = higher score, up to 15 points)
			if cpuUtil >= 0 {
				cpuBonus := (100.0 - cpuUtil) / 100.0 * 15.0
				score += cpuBonus
			} else {
				score -= 5
			}

			// Memory utilization factor (lower utilization = higher score, up to 10 points)
			if memUtil >= 0 {
				memBonus := (100.0 - memUtil) / 100.0 * 10.0
				score += memBonus
			} else {
				score -= 3
			}
		}

		// Preference bonus
		if result.RuntimeMatch != nil && result.RuntimeMatch.MatchedPreferred {
			score += 10
		}

		// Network cost penalty
		if result.NetworkMatch != nil {
			penalty := result.NetworkMatch.TransferCostScore * 5.0
			if penalty > 30 {
				penalty = 30
			}
			score -= penalty
		}

		// Host protection penalty
		if result.HostProtectionMatch != nil && result.HostProtectionMatch.ThrottleApplied {
			score *= 1.0 - result.HostProtectionMatch.ThrottleLevel
		}
	} else {
		score = 0
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return &RuntimeCompatibilityResult{
		Compatible:         result.Compatible,
		Explanation:        result.Explanation,
		Score:              score,
		FailedRequirements: result.FailedRequirements,
	}, nil
}

// isWorkerCompatibleWithPortableSpec checks if a worker is compatible with a portable task spec.
// This is used during task selection to ensure runtime compatibility.
func (s *Scheduler) isWorkerCompatibleWithPortableSpec(ctx context.Context, workerID string, taskSpec *adapter.PortableTaskSpec) bool {
	result, err := s.EvaluateRuntimeCompatibility(ctx, workerID, taskSpec)
	if err != nil {
		log.Warn().Err(err).Str("worker_id", workerID).Msg("Failed to evaluate runtime compatibility")
		return false
	}
	return result.Compatible
}

// getCompatibleTaskTypesForWorker returns the subset of supported task types that are
// compatible with the worker's runtime capabilities. This filters out task types
// that the worker cannot execute due to runtime incompatibility.
func (s *Scheduler) getCompatibleTaskTypesForWorker(workerID string, supportedTypes []string) []string {
	if s.runtimeCompat == nil {
		// No runtime compatibility engine - return all supported types
		return supportedTypes
	}

	worker, exists := s.server.workerRegistry.GetWorker(workerID)
	if !exists {
		return nil
	}

	var compatibleTypes []string

	// Check each supported task type against the worker's runtime capabilities
	for _, taskType := range supportedTypes {
		compatible := false

		// Check if worker has a runtime that supports this task type
		for _, rc := range worker.RuntimeCapabilities {
			// Check if runtime supports this task type
			for _, supportedType := range rc.SupportedTaskTypes {
				if supportedType == taskType {
					compatible = true
					break
				}
			}
			if compatible {
				break
			}
		}

		// Also check legacy supported task types for backward compatibility
		if !compatible {
			for _, supportedType := range worker.SupportedWorkloadTypes {
				if supportedType == taskType {
					compatible = true
					break
				}
			}
		}

		// Backward compatibility: if worker has no runtime capabilities and no supported
		// workload types registered, assume it can execute any task type (legacy worker)
		if !compatible && len(worker.RuntimeCapabilities) == 0 && len(worker.SupportedWorkloadTypes) == 0 {
			compatible = true
		}

		if compatible {
			compatibleTypes = append(compatibleTypes, taskType)
		}
	}

	return compatibleTypes
}

// WorkerSuitability represents the suitability score and details for a worker.
type WorkerSuitability struct {
	WorkerID       string
	Score          float64
	Eligible       bool
	Reason         string
	CPUCores       int32
	AvailableSlots int32
	CPUUtil        float64
	MemUtil        float64
}

// scoreWorkerSuitability calculates a suitability score for a worker for a given task type.
// Higher score = more suitable. Returns score in range [0, 100].
// This is used for resource-aware scheduling when EnableResourceScoring is true.
func (s *Scheduler) scoreWorkerSuitability(worker *Worker, taskType string, dataSizeBytes int64) WorkerSuitability {
	networkMonitor := s.NetworkMonitor()
	hostProtection := s.HostProtection()

	worker.mu.RLock()
	status := worker.Status
	lastHeartbeat := worker.LastHeartbeat
	cpuCores := worker.CPUCores
	availSlots := worker.AvailableSlots()
	cpuUtil := worker.CPUUtilization
	memUtil := worker.MemoryUtilization
	worker.mu.RUnlock()

	result := WorkerSuitability{
		WorkerID:       worker.ID,
		CPUCores:       cpuCores,
		AvailableSlots: availSlots,
		CPUUtil:        cpuUtil,
		MemUtil:        memUtil,
	}

	// Hard eligibility checks
	if status != WorkerStatusOnline {
		result.Eligible = false
		result.Reason = "worker not online"
		result.Score = 0
		return result
	}

	if availSlots <= 0 {
		result.Eligible = false
		result.Reason = "no available slots"
		result.Score = 0
		return result
	}

	if s.server.config.WorkerHeartbeatStale > 0 {
		if time.Since(lastHeartbeat) > s.server.config.WorkerHeartbeatStale {
			result.Eligible = false
			result.Reason = "stale heartbeat"
			result.Score = 0
			return result
		}
	}

	// If resource scoring is disabled, all eligible workers get equal score
	if !s.server.config.EnableResourceScoring {
		result.Eligible = true
		result.Reason = "eligible (resource scoring disabled)"
		result.Score = 50 // Neutral score
		return result
	}

	// Resource-based scoring (0-100)
	score := 50.0 // Base score

	// Available slots factor (more slots = higher score, up to 20 points)
	slotBonus := float64(availSlots) * 5.0
	if slotBonus > 20 {
		slotBonus = 20
	}
	score += slotBonus

	// CPU utilization factor (lower utilization = higher score, up to 15 points)
	if cpuUtil >= 0 {
		cpuBonus := (100.0 - cpuUtil) / 100.0 * 15.0
		score += cpuBonus
	} else {
		// Unknown utilization: small penalty
		score -= 5
	}

	// Memory utilization factor (lower utilization = higher score, up to 10 points)
	if memUtil >= 0 {
		memBonus := (100.0 - memUtil) / 100.0 * 10.0
		score += memBonus
	} else {
		// Unknown utilization: small penalty
		score -= 3
	}

	// CPU cores factor (more cores = higher score for CPU-intensive tasks, up to 10 points)
	// Monte Carlo Pi and Mandelbrot are CPU-intensive
	coreBonus := float64(cpuCores) / 64.0 * 10.0 // Normalize to 64 cores
	if coreBonus > 10 {
		coreBonus = 10
	}
	score += coreBonus

	// Task-type specific adjustments
	switch taskType {
	case "monte_carlo_pi":
		// CPU-intensive, benefits from more cores and lower CPU utilization
		// Already factored in above
	case "mandelbrot":
		// CPU-intensive, memory depends on tile size
		// Already factored in above
	}

	reason := "eligible"

	// Network-aware penalty: tasks with a payload pay a transfer-cost penalty.
	// Unknown measurements use the monitor's conservative defaults, so the
	// penalty is applied consistently until real probes are available.
	if networkMonitor != nil && dataSizeBytes > 0 {
		cost := networkMonitor.EstimateTransferCost(worker.ID, dataSizeBytes)
		if !math.IsNaN(cost.CostScore) && !math.IsInf(cost.CostScore, 0) && cost.CostScore > 0 {
			penalty := cost.CostScore * 10.0
			if penalty > 40.0 {
				penalty = 40.0
			}
			score -= penalty
			reason += fmt.Sprintf("; network cost: %.2f", cost.CostScore)
		}
	}

	// Host protection throttle reduces the effective suitability of the local
	// host while the user's foreground workload is under pressure. Remote
	// workers must not be penalized for local desktop activity.
	if hostProtection != nil && worker.ID == LocalWorkerID {
		status := hostProtection.GetStatus()
		throttle := clampThrottle(status.ThrottleLevel)
		if throttle > 0 {
			score *= 1.0 - throttle
			reason += fmt.Sprintf("; host throttle: %.0f%%", throttle*100)
		}
	}

	// Clamp score to [0, 100]
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	result.Eligible = true
	result.Reason = reason
	result.Score = score
	return result
}

func clampThrottle(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// scoreWorkerSuitabilityForTask is a convenience method for task_queue.go
// to get the suitability score for a specific worker and task type.
func (s *Scheduler) scoreWorkerSuitabilityForTask(workerID, taskType string, dataSizeBytes int64) WorkerSuitability {
	worker, ok := s.server.workerRegistry.GetWorker(workerID)
	if !ok {
		return WorkerSuitability{
			WorkerID: workerID,
			Eligible: false,
			Reason:   "worker not found",
			Score:    0,
		}
	}
	return s.scoreWorkerSuitability(worker, taskType, dataSizeBytes)
}

// CanScheduleWithNetwork checks whether a workload can be scheduled and returns
// worker IDs ordered from lowest to highest estimated transfer cost. Unknown
// network conditions are tolerated (the monitor supplies conservative
// defaults); only clearly unhealthy links are excluded.
func (s *Scheduler) CanScheduleWithNetwork(
	ctx context.Context,
	workloadType string,
	requirements adapter.ResourceRequirements,
	dataSizeBytes int64,
) (bool, []string, error) {
	matcher := NewWorkerCapabilityMatcher(s.server)
	compatible := matcher.FilterCompatibleWorkersWithNetwork(
		ctx,
		requirements,
		dataSizeBytes,
		s.NetworkMonitor(),
	)

	// Host protection: the local worker must not receive background work when
	// the host cannot reserve enough resources for the user.
	if hostProtection := s.HostProtection(); hostProtection != nil && len(compatible) > 0 {
		resources := interfaces.ResourceAllocation{
			CPUPercent: int(requirements.CPUCores),
			MemoryMB:   requirements.MemoryBytes / (1024 * 1024),
			DiskMB:     requirements.DiskBytes / (1024 * 1024),
			GPUCount:   requirements.GPUCount,
		}
		if !hostProtection.CanAllocateBackground(resources) {
			filtered := compatible[:0]
			for _, workerID := range compatible {
				if workerID != LocalWorkerID {
					filtered = append(filtered, workerID)
				}
			}
			compatible = filtered
		}
	}

	return len(compatible) > 0, compatible, nil
}

// SubmitResult handles a worker's task result submission. Duplicate submissions
// for an already-completed task are accepted idempotently so a lost response
// cannot make a worker retry forever.
func (s *Scheduler) SubmitResult(ctx context.Context, req *v1.SubmitResultRequest) (*v1.SubmitResultResponse, error) {
	lease, err := s.server.leaseManager.ValidateLease(req.LeaseId, req.WorkerId)
	if err != nil {
		if task, ok := s.server.taskQueue.GetTask(req.TaskId); ok &&
			task.Status == TaskStatusCompleted && task.AssignedWorker == req.WorkerId {
			return &v1.SubmitResultResponse{Accepted: true, Message: "Result already recorded"}, nil
		}
		log.Warn().
			Str("worker_id", req.WorkerId).
			Str("task_id", req.TaskId).
			Str("lease_id", req.LeaseId).
			Err(err).
			Msg("Invalid lease for result submission")
		return &v1.SubmitResultResponse{Accepted: false, Message: err.Error()}, nil
	}

	if lease.TaskID != req.TaskId {
		return &v1.SubmitResultResponse{Accepted: false, Message: "Task ID mismatch"}, nil
	}

	// Verify output artifacts if present
	if s.server.assetStore != nil && len(req.OutputArtifacts) > 0 {
		for _, artifactRef := range req.OutputArtifacts {
			if artifactRef == nil {
				continue
			}
			// Verify the artifact was uploaded and is valid
			if err := s.server.assetStore.VerifyAsset(artifactRef.AssetId); err != nil {
				log.Warn().
					Str("task_id", req.TaskId).
					Str("asset_id", artifactRef.AssetId).
					Err(err).
					Msg("Output artifact verification failed")
				return &v1.SubmitResultResponse{
					Accepted: false,
					Message:  fmt.Sprintf("Output artifact verification failed: %v", err),
				}, nil
			}
			// Verify the artifact belongs to this task and lease
			if err := s.server.assetStore.VerifyAssetOwnership(artifactRef.AssetId, req.TaskId, req.LeaseId); err != nil {
				log.Warn().
					Str("task_id", req.TaskId).
					Str("asset_id", artifactRef.AssetId).
					Str("lease_id", req.LeaseId).
					Err(err).
					Msg("Output artifact ownership verification failed")
				return &v1.SubmitResultResponse{
					Accepted: false,
					Message:  fmt.Sprintf("Output artifact ownership verification failed: %v", err),
				}, nil
			}
			log.Debug().
				Str("task_id", req.TaskId).
				Str("asset_id", artifactRef.AssetId).
				Str("name", artifactRef.Name).
				Msg("Output artifact verified")
		}
	}

	_, err = s.server.taskQueue.CompleteTask(req.TaskId, req.LeaseId, req.Result, req.ExecutionTimeMs, req.OutputArtifacts)
	if err != nil {
		if errors.Is(err, ErrTaskAlreadyCompleted) {
			return &v1.SubmitResultResponse{Accepted: true, Message: "Result already recorded"}, nil
		}
		log.Error().Err(err).Str("task_id", req.TaskId).Msg("Failed to complete task")
		return &v1.SubmitResultResponse{Accepted: false, Message: err.Error()}, nil
	}

	// Record recovery execution succeeded if this task was previously failed over
	// to a replacement worker.
	s.failedOverMu.Lock()
	_, wasFailedOver := s.failedOverTasks[req.TaskId]
	s.failedOverMu.Unlock()
	if wasFailedOver {
		resultStr := ""
		if req.Result != nil {
			resultStr = string(req.Result)
		}
		s.recordRecoveryEvent(req.TaskId, req.LeaseId, req.WorkerId,
			"", resultStr, "", "recovery_execution_succeeded",
			"recovery_execution_succeeded", "RUNTIME_SUCCESS")
		deleteFailedOverTask(s, req.TaskId)
	}

	return &v1.SubmitResultResponse{Accepted: true, Message: "Result accepted"}, nil
}

// deleteFailedOverTask removes a task from the failed-over tracking map.
func deleteFailedOverTask(s *Scheduler, taskID string) {
	s.failedOverMu.Lock()
	delete(s.failedOverTasks, taskID)
	s.failedOverMu.Unlock()
}

// budgetExhausted reports whether the task has used all its retry attempts.
func budgetExhausted(s *Scheduler, taskID string) bool {
	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return false
	}
	return task.Attempt >= task.MaxAttempts
}

// ReportTaskFailure handles a worker's task failure report.
func (s *Scheduler) ReportTaskFailure(ctx context.Context, req *v1.ReportTaskFailureRequest) (*v1.ReportTaskFailureResponse, error) {
	lease, err := s.server.leaseManager.ValidateLease(req.LeaseId, req.WorkerId)
	if err != nil {
		log.Warn().
			Str("worker_id", req.WorkerId).
			Str("task_id", req.TaskId).
			Str("lease_id", req.LeaseId).
			Err(err).
			Msg("Invalid lease for failure report")
		return &v1.ReportTaskFailureResponse{
			Accepted:  false,
			Message:   err.Error(),
			WillRetry: false,
		}, nil
	}

	if lease.TaskID != req.TaskId {
		return &v1.ReportTaskFailureResponse{
			Accepted:  false,
			Message:   "Task ID mismatch",
			WillRetry: false,
		}, nil
	}

	// Coordinator-authoritative error classification. The worker-supplied
	// Retryable field is never trusted: a compromised or misconfigured worker
	// cannot force arbitrary retries by setting Retryable=true, nor suppress
	// legitimate recovery by setting Retryable=false.
	//
	// The supplied ErrorCategory is validated against the supported category
	// set. When valid, it is used as the authoritative category (coordinator
	// does not rely exclusively on error-message substring matching). When
	// empty, message-based classification is used as fallback (backward
	// compatible). Unknown or malformed categories fail safely (not retryable).
	classified := execution.ClassifyError(execution.ExecutionStatusFailed, req.ErrorMessage)
	normalizedCategory, categoryValid := normalizeErrorCategory(req.ErrorCategory)

	// Apply explicit retry policy for all supported error categories.
	// When a category is explicitly provided but invalid, fail safely.
	var retryable bool
	if categoryValid {
		// Worker-supplied category is authoritative when recognized.
		classified.Category = execution.ErrorCategory(normalizedCategory)
		switch classified.Category {
		case execution.ErrorCategorySecurityViolation,
			execution.ErrorCategoryInputInvalid,
			execution.ErrorCategoryCapabilityMismatch,
			execution.ErrorCategoryAssetIntegrityFailure:
			// Fail closed: never retry these categories automatically.
			retryable = false
		case execution.ErrorCategoryCancelled:
			// Cancellation is intentional; never retry.
			retryable = false
		case execution.ErrorCategoryRuntimeUnavailable:
			// Runtime won't appear spontaneously; fail safe.
			retryable = false
		case execution.ErrorCategoryInternalError:
			// Conservative: do not retry internal errors.
			retryable = false
		default:
			// For all other categories (including RUNTIME_CRASH, WORKER_UNAVAILABLE,
			// RESOURCE_EXHAUSTED, TIMEOUT, OUTPUT_INVALID), preserve the classified
			// retry eligibility. The coordinator may still decide not to retry based
			// on budget or compatibility.
			retryable = classified.RetryEligible
		}
	} else if req.ErrorCategory != "" {
		// Explicitly provided but unrecognized category - fail safely.
		retryable = false
	} else {
		// No category supplied - fall back to message-based classification
		// for backward compatibility with legacy workers.
		retryable = classified.RetryEligible
	}

	// Check if the task can be retried at all (budget + eligibility).
	task, ok := s.server.taskQueue.GetTask(req.TaskId)
	if !ok {
		return &v1.ReportTaskFailureResponse{
			Accepted:  false,
			Message:   "Task not found",
			WillRetry: false,
		}, nil
	}

	budgetRemaining := task.Attempt < task.MaxAttempts
	canRetry := retryable && budgetRemaining

	// If the failure is retryable and is a runtime/worker-level issue (not
	// input, security, capability, or asset integrity), attempt targeted
	// failover to a genuinely compatible alternative worker. We call
	// FailAndRequeueTaskToWorker directly (instead of FailTask first) so that
	// the lease is still valid when we validate it, and the task transitions
	// atomically from LEASED to QUEUED-assigned-to-replacement without
	// exposing an intermediate unassigned QUEUED state.
	if canRetry &&
		classified.Category != execution.ErrorCategoryInputInvalid &&
		classified.Category != execution.ErrorCategorySecurityViolation &&
		classified.Category != execution.ErrorCategoryCapabilityMismatch &&
		classified.Category != execution.ErrorCategoryAssetIntegrityFailure &&
		classified.Category != execution.ErrorCategoryCancelled &&
		classified.Category != execution.ErrorCategoryRuntimeUnavailable &&
		classified.Category != execution.ErrorCategoryInternalError {

		alternativeWorkers := s.findCompatibleAlternativeWorkers(task.TaskID, req.WorkerId)
		if len(alternativeWorkers) > 0 {
			altWorker := alternativeWorkers[0]
			_, reassigned := s.server.taskQueue.FailAndRequeueTaskToWorker(
				req.TaskId, req.LeaseId, altWorker, req.ErrorMessage)
			if reassigned {
				// Track that this task was failed over to a replacement worker.
				s.failedOverMu.Lock()
				s.failedOverTasks[req.TaskId] = true
				s.failedOverMu.Unlock()
				// Record recovery event with failover info.
				s.recordRecoveryEvent(req.TaskId, req.LeaseId, req.WorkerId,
					altWorker, req.ErrorMessage, string(classified.Code),
					fmt.Sprintf("runtime_failover_to_%s", altWorker),
					"recovery_assignment_committed", string(classified.Category))
				log.Info().
					Str("task_id", req.TaskId).
					Str("job_id", task.JobID).
					Str("failed_worker", req.WorkerId).
					Str("replacement_worker", altWorker).
					Str("task_type", task.TaskType).
					Str("error_category", string(classified.Category)).
					Msg("Task failed over to alternative runtime worker")
				return &v1.ReportTaskFailureResponse{
					Accepted:  true,
					Message:   "Failure recorded; task failed over to alternative worker",
					WillRetry: true,
				}, nil
			}
		}
	}

	// Standard failure handling (no targeted failover available or applicable).
	willRetry, err := s.server.taskQueue.FailTask(req.TaskId, req.LeaseId, req.ErrorMessage, canRetry)
	if err != nil {
		log.Error().Err(err).Str("task_id", req.TaskId).Msg("Failed to mark task as failed")
		return &v1.ReportTaskFailureResponse{
			Accepted:  false,
			Message:   err.Error(),
			WillRetry: false,
		}, nil
	}

	// Record exactly one recovery outcome for this failure report, so that
	// repeated reports do not create duplicate or contradictory lifecycle
	// events.
	s.failedOverMu.Lock()
	_, wasFailedOver := s.failedOverTasks[req.TaskId]
	s.failedOverMu.Unlock()

	if wasFailedOver {
		// This task was previously failed over to a replacement worker and
		// has now failed again. Record recovery_failed and clean up tracking.
		s.recordRecoveryEvent(req.TaskId, req.LeaseId, req.WorkerId,
			"", req.ErrorMessage, string(classified.Code),
			"worker_failover",
			"recovery_failed", string(classified.Category))
		deleteFailedOverTask(s, req.TaskId)
	} else if canRetry {
		// Not previously failed over; task can still be retried but no
		// compatible replacement worker was found.
		s.recordRecoveryEvent(req.TaskId, req.LeaseId, req.WorkerId,
			"", req.ErrorMessage, string(classified.Code),
			"worker_failover",
			"recovery_no_alternative", string(classified.Category))
	} else if !willRetry {
		// Not previously failed over; retry budget is exhausted.
		s.recordRecoveryEvent(req.TaskId, req.LeaseId, req.WorkerId,
			"", req.ErrorMessage, string(classified.Code),
			"worker_failover",
			"retry_budget_exhausted", string(classified.Category))
	}

	message := "Failure recorded"
	if willRetry {
		message = "Failure recorded; task will be retried"
	} else {
		message = "Failure recorded; task permanently failed"
	}
	return &v1.ReportTaskFailureResponse{
		Accepted:  true,
		Message:   message,
		WillRetry: willRetry,
	}, nil
}

// recordRecoveryEvent persists a recovery event for dashboard visibility and
// cross-runtime failover tracking. recoveryOutcome distinguishes between
// "recovery_attempted", "recovery_assignment_committed", "recovery_execution_succeeded",
// "recovery_failed", "recovery_no_alternative", and "retry_budget_exhausted".
func (s *Scheduler) recordRecoveryEvent(taskID, leaseID, workerID, runtimeID, errorMessage, errorCode, recoveryAction, recoveryOutcome, errorCategory string) {
	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return
	}

	_, ok = s.server.aggregator.GetJob(task.JobID)
	if !ok {
		return
	}

	// Use nanosecond timestamp + taskID for EventID uniqueness to avoid
	// collisions when multiple events occur for one task in a short interval.
	eventID := fmt.Sprintf("evt-%d-%s", time.Now().UnixNano(), taskID)

	event := &storage.RecoveryEvent{
		EventID:        eventID,
		JobID:          task.JobID,
		TaskID:         taskID,
		RuntimeID:      runtimeID,
		WorkerID:       workerID,
		Timestamp:      time.Now().UnixMilli(),
		EventCategory:  errorCategory,
		ErrorCode:      &errorCode,
		RecoveryAction: recoveryAction,
		Result:         recoveryOutcome,
	}

	if err := s.server.db.RecordRecoveryEvent(event); err != nil {
		log.Warn().Err(err).Str("task_id", taskID).Msg("Failed to record recovery event")
		return
	}

	log.Info().
		Str("task_id", taskID).
		Str("job_id", task.JobID).
		Str("worker_id", workerID).
		Str("runtime_id", runtimeID).
		Str("recovery_action", recoveryAction).
		Str("recovery_outcome", recoveryOutcome).
		Str("error_category", errorCategory).
		Msg("Task failure recovery event recorded")
}

// RecordRecoveryEvent is the exported version of recordRecoveryEvent for testing.
func (s *Scheduler) RecordRecoveryEvent(taskID, leaseID, workerID, errorMessage, recoveryAction string) {
	s.recordRecoveryEvent(taskID, leaseID, workerID, "", errorMessage, "E999", recoveryAction, "retry_queued", "RUNTIME_FAILURE")
}

// validErrorCategories is the set of coordinator-recognized error categories.
// Worker-supplied categories are validated against this set; unknown or
// malformed categories fail safely (not retryable).
var validErrorCategories = map[string]bool{
	string(execution.ErrorCategorySecurityViolation):      true,
	string(execution.ErrorCategoryInputInvalid):           true,
	string(execution.ErrorCategoryCapabilityMismatch):     true,
	string(execution.ErrorCategoryAssetIntegrityFailure):  true,
	string(execution.ErrorCategoryRuntimeUnavailable):     true,
	string(execution.ErrorCategoryRuntimeCrash):           true,
	string(execution.ErrorCategoryWorkerUnavailable):      true,
	string(execution.ErrorCategoryResourceExhausted):      true,
	string(execution.ErrorCategoryTimeout):                true,
	string(execution.ErrorCategoryCancelled):              true,
	string(execution.ErrorCategoryOutputInvalid):          true,
	string(execution.ErrorCategoryInternalError):          true,
}

// normalizeErrorCategory trims and validates the worker-supplied error category
// against the supported set. Returns the normalized category and whether it is
// recognized. Unknown or empty categories return the raw value with ok=false,
// causing the coordinator to fail safely (not retryable).
func normalizeErrorCategory(cat string) (string, bool) {
	cat = strings.TrimSpace(cat)
	if cat == "" {
		return "", false
	}
	if validErrorCategories[cat] {
		return cat, true
	}
	return cat, false
}

// findCompatibleAlternativeWorkers returns workers that are genuinely
// compatible with the specified task, excluding the specified worker.
// The task is identified by its ID so that compatibility is evaluated against
// the failed task's own metadata (not an arbitrary task sharing the same type).
//
// Compatibility is determined using the RuntimeCompatibilityEngine where a
// portable task spec is available, and falls back to runtime-capability and
// resource checks for legacy tasks.
//
// The following are checked:
//   - Worker online status
//   - Available execution capacity (slots > 0)
//   - Support for the task type
//   - Required runtime ID (if specified in task spec)
//   - Required runtime capabilities (if specified in task spec)
//   - Runtime availability (Available == true)
//   - Circuit breaker state (Status != "open")
//   - OS/arch constraints
//   - CPU/memory/GPU/resource requirements
//   - Checkpoint compatibility
//   - Security and trust requirements
func (s *Scheduler) findCompatibleAlternativeWorkers(taskID string, excludeWorkerID string) []string {
	allWorkers := s.server.workerRegistry.GetAllWorkers()
	var compatible []string

	// Look up the exact failed task to evaluate against its own metadata.
	task, ok := s.server.taskQueue.GetTask(taskID)
	if !ok {
		return nil
	}

	for _, w := range allWorkers {
		if w.ID == excludeWorkerID {
			continue
		}

		w.mu.RLock()
		status := w.Status
		supportedTypes := w.SupportedWorkloadTypes
		runtimeCaps := w.RuntimeCapabilities
		availableSlots := w.AvailableSlots()
		w.mu.RUnlock()

		// 1. Worker must be online
		if status != WorkerStatusOnline {
			continue
		}

		// 2. Worker must have available capacity
		if availableSlots <= 0 {
			continue
		}

		// 3. Worker must support the task type
		supportsTask := false
		for _, t := range supportedTypes {
			if t == task.TaskType {
				supportsTask = true
				break
			}
		}
		if !supportsTask {
			continue
		}

		// 4. Check if the task has a portable task spec for deep compatibility.
		// If the spec exists but is malformed, fail closed: do not select a
		// worker we cannot verify is compatible.
		if task.Metadata != nil {
			if specJSON, ok := task.Metadata["portable_task_spec"]; ok && specJSON != "" {
				var spec adapter.PortableTaskSpec
				if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
					// Malformed spec - fail closed, skip this worker.
					continue
				}
				// Use the RuntimeCompatibilityEngine for deep evaluation.
				ctx := context.Background()
				result, err := s.runtimeCompat.Evaluate(ctx, w.ID, &spec, s.networkMonitor, s.hostProtection)
				if err != nil || !result.Compatible {
					continue
				}
				compatible = append(compatible, w.ID)
				continue
			}
		}

		// 5. Fallback for legacy tasks (no portable task spec): check runtime
		// capability availability. The worker must have a runtime that supports
		// this task type, is available, and its circuit breaker is not open.
		runtimeAvailable := false
		for _, rc := range runtimeCaps {
			for _, st := range rc.SupportedTaskTypes {
				if st == task.TaskType && rc.Available && rc.Status != "open" {
					runtimeAvailable = true
					break
				}
			}
			if runtimeAvailable {
				break
			}
		}
		if !runtimeAvailable {
			continue
		}

		compatible = append(compatible, w.ID)
	}

	return compatible
}

// FindCompatibleAlternativeWorkers returns workers that can execute the given
// task, excluding the specified worker. The task is identified by its ID so
// compatibility is evaluated against the task's own metadata.
func (s *Scheduler) FindCompatibleAlternativeWorkers(taskID string, excludeWorkerID string) []string {
	return s.findCompatibleAlternativeWorkers(taskID, excludeWorkerID)
}

// CreateJob creates a new computational job and divides it into tasks.
func (s *Scheduler) CreateJob(ctx context.Context, jobID, jobType string, config map[string]any, taskBatchSize int, ownerID ...string) error {
	if _, exists := s.server.aggregator.GetJob(jobID); exists {
		return fmt.Errorf("job already exists: %s", jobID)
	}

	if taskBatchSize <= 0 {
		taskBatchSize = defaultTaskBatchSize
	}
	if config == nil {
		config = map[string]any{}
	}

	var tasks []*Task
	var err error
	switch jobType {
	case "monte_carlo_pi":
		tasks, err = s.createMonteCarloPiTasks(jobID, config, taskBatchSize)
	case "mandelbrot":
		tasks, err = s.createMandelbrotTasks(jobID, config, taskBatchSize)
	default:
		return fmt.Errorf("unsupported job type: %s", jobType)
	}
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return fmt.Errorf("job would contain no tasks")
	}

	priority := intConfig(config, "priority", 0)
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}

	shareWeight := intConfig(config, "share_weight", s.server.config.DefaultShareWeight)
	if shareWeight < 1 {
		shareWeight = 1
	}
	if shareWeight > s.server.config.MaxShareWeight {
		shareWeight = s.server.config.MaxShareWeight
	}

	now := time.Now()
	configJSON, _ := json.Marshal(config)

	// Extract owner ID from variadic parameter
	var ownerIDStr string
	if len(ownerID) > 0 {
		ownerIDStr = ownerID[0]
	}

	// Explicitly list all columns and values to avoid column order issues
	_, err = s.server.db.Exec(`
		INSERT INTO jobs (job_id, job_type, status, priority, total_tasks, completed_tasks, failed_tasks, configuration_json, result_json, last_error, created_at, completed_at, share_weight, virtual_runtime, effective_priority, last_scheduled_at, owner_id)
		VALUES (?, ?, 'QUEUED', ?, ?, 0, 0, ?, NULL, NULL, ?, NULL, ?, 0, ?, NULL, ?)
	`, jobID, jobType, priority, len(tasks), 0, 0, string(configJSON), now.UnixMilli(), shareWeight, 0, priority, ownerIDStr)
	if err != nil {
		return err
	}

	job := &Job{
		JobID:             jobID,
		JobType:           jobType,
		Status:            JobStatusQueued,
		Priority:          priority,
		EffectivePriority: priority,
		ShareWeight:       shareWeight,
		VirtualRuntime:    0,
		TotalTasks:        len(tasks),
		Configuration:     config,
		CreatedAt:         now,
		OwnerID:           ownerIDStr,
	}
	s.server.aggregator.AddJob(job)

	for _, task := range tasks {
		if err := s.server.taskQueue.EnqueueTask(task); err != nil {
			job.mu.Lock()
			job.Status = JobStatusFailed
			job.LastError = "failed to enqueue tasks: " + err.Error()
			job.CompletedAt = time.Now()
			job.mu.Unlock()
			_ = s.server.aggregator.persistJob(job)
			return err
		}
	}

	s.server.RecordActivity("job", "info", fmt.Sprintf("Job %s queued (%s, %d tasks)", jobID, jobType, len(tasks)))
	log.Info().
		Str("job_id", jobID).
		Str("job_type", jobType).
		Int("task_count", len(tasks)).
		Int("priority", priority).
		Msg("Job created and tasks enqueued")

	return nil
}

// createMonteCarloPiTasks creates tasks for Monte Carlo Pi calculation.
func (s *Scheduler) createMonteCarloPiTasks(jobID string, config map[string]any, taskBatchSize int) ([]*Task, error) {
	totalSamples := int64(defaultTaskBatchSize)
	if v, ok := int64Config(config, "samples"); ok {
		totalSamples = v
	}
	if totalSamples <= 0 {
		return nil, errors.New("samples must be greater than zero")
	}
	if totalSamples > maxSamplesPerJob {
		return nil, fmt.Errorf("samples exceeds maximum of %d", int64(maxSamplesPerJob))
	}
	if taskBatchSize <= 0 {
		taskBatchSize = defaultTaskBatchSize
	}

	numTasks := int((totalSamples + int64(taskBatchSize) - 1) / int64(taskBatchSize))
	if numTasks < 1 {
		numTasks = 1
	}
	if numTasks > maxTasksPerJob {
		return nil, fmt.Errorf("job would create %d tasks (maximum %d); increase task_batch_size", numTasks, maxTasksPerJob)
	}

	priority := intConfig(config, "priority", 0)
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}

	tasks := make([]*Task, 0, numTasks)
	baseSeed := rand.Uint64()
	now := time.Now()

	for i := 0; i < numTasks; i++ {
		samples := int64(taskBatchSize)
		if i == numTasks-1 {
			samples = totalSamples - int64(i*taskBatchSize)
		}

		payload := &v1.MonteCarloPiPayload{
			Samples: samples,
			Seed:    int64(baseSeed + uint64(i)),
		}
		payloadBytes, _ := proto.Marshal(payload)

		tasks = append(tasks, &Task{
			TaskID:      fmt.Sprintf("%s-task-%d", jobID, i),
			JobID:       jobID,
			TaskType:    "monte_carlo_pi",
			Priority:    priority,
			Payload:     payloadBytes,
			Status:      TaskStatusQueued,
			Attempt:     0,
			MaxAttempts: s.server.config.MaxRetries,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	return tasks, nil
}

// createMandelbrotTasks creates tasks for Mandelbrot fractal rendering.
// The image is divided into tiles, each tile becomes a task.
func (s *Scheduler) createMandelbrotTasks(jobID string, config map[string]any, taskBatchSize int) ([]*Task, error) {
	// Required configuration
	imageWidth := int32(1920)
	if v, ok := int32Config(config, "width"); ok {
		imageWidth = v
	}
	imageHeight := int32(1080)
	if v, ok := int32Config(config, "height"); ok {
		imageHeight = v
	}
	tileWidth := int32(256)
	if v, ok := int32Config(config, "tile_width"); ok {
		tileWidth = v
	}
	tileHeight := int32(256)
	if v, ok := int32Config(config, "tile_height"); ok {
		tileHeight = v
	}

	if imageWidth <= 0 || imageHeight <= 0 {
		return nil, errors.New("image width and height must be positive")
	}
	if tileWidth <= 0 || tileHeight <= 0 {
		return nil, errors.New("tile width and height must be positive")
	}
	if tileWidth > imageWidth || tileHeight > imageHeight {
		return nil, errors.New("tile dimensions cannot exceed image dimensions")
	}

	// Complex plane bounds
	xMin := -2.5
	if v, ok := float64Config(config, "x_min"); ok {
		xMin = v
	}
	xMax := 1.0
	if v, ok := float64Config(config, "x_max"); ok {
		xMax = v
	}
	yMin := -1.5
	if v, ok := float64Config(config, "y_min"); ok {
		yMin = v
	}
	yMax := 1.5
	if v, ok := float64Config(config, "y_max"); ok {
		yMax = v
	}

	maxIterations := int32(1000)
	if v, ok := int32Config(config, "max_iterations"); ok {
		maxIterations = v
	}
	if maxIterations <= 0 {
		return nil, errors.New("max_iterations must be positive")
	}

	// Calculate number of tiles
	tilesX := int((imageWidth + tileWidth - 1) / tileWidth)
	tilesY := int((imageHeight + tileHeight - 1) / tileHeight)
	numTasks := tilesX * tilesY

	if numTasks < 1 {
		numTasks = 1
	}
	if numTasks > maxTasksPerJob {
		return nil, fmt.Errorf("job would create %d tasks (maximum %d); increase tile size", numTasks, maxTasksPerJob)
	}

	priority := intConfig(config, "priority", 0)
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}

	tasks := make([]*Task, 0, numTasks)
	now := time.Now()
	taskIndex := 0

	for tileY := 0; tileY < tilesY; tileY++ {
		for tileX := 0; tileX < tilesX; tileX++ {
			// Calculate actual tile dimensions (last tiles may be smaller)
			actualTileWidth := tileWidth
			if tileX == tilesX-1 {
				actualTileWidth = imageWidth - int32(tileX*int(tileWidth))
			}
			actualTileHeight := tileHeight
			if tileY == tilesY-1 {
				actualTileHeight = imageHeight - int32(tileY*int(tileHeight))
			}

			payload := &v1.MandelbrotPayload{
				TileX:         int32(tileX),
				TileY:         int32(tileY),
				TileWidth:     actualTileWidth,
				TileHeight:    actualTileHeight,
				ImageWidth:    imageWidth,
				ImageHeight:   imageHeight,
				XMin:          xMin,
				XMax:          xMax,
				YMin:          yMin,
				YMax:          yMax,
				MaxIterations: maxIterations,
			}
			payloadBytes, _ := proto.Marshal(payload)

			tasks = append(tasks, &Task{
				TaskID:      fmt.Sprintf("%s-task-%d", jobID, taskIndex),
				JobID:       jobID,
				TaskType:    "mandelbrot",
				Priority:    priority,
				Payload:     payloadBytes,
				Status:      TaskStatusQueued,
				Attempt:     0,
				MaxAttempts: s.server.config.MaxRetries,
				CreatedAt:   now,
				UpdatedAt:   now,
			})
			taskIndex++
		}
	}

	return tasks, nil
}

// leaseReaper periodically checks for expired leases and recovers tasks.
func (s *Scheduler) leaseReaper() {
	defer s.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("panic", r).Msg("Scheduler reaper panicked")
		}
	}()

	for {
		select {
		case <-s.reaperTicker.C:
			s.recoverExpiredLeases()
			s.checkWorkerHealth()
			s.ageJobPriorities()
		case <-s.reaperDone:
			return
		}
	}
}

// recoverExpiredLeases recovers tasks from expired leases.
func (s *Scheduler) recoverExpiredLeases() {
	expiredLeases := s.server.leaseManager.RecoverExpiredLeases()
	s.recoverLeases(expiredLeases, "lease expired")
}

// recoverLeases requeues tasks associated with leases that are no longer valid.
func (s *Scheduler) recoverLeases(leases []*Lease, reason string) {
	for _, lease := range leases {
		status, requeued := s.server.taskQueue.RequeueTask(lease.TaskID, reason)
		if requeued {
			log.Warn().
				Str("lease_id", lease.LeaseID).
				Str("task_id", lease.TaskID).
				Str("worker_id", lease.WorkerID).
				Msg("Recovered expired lease and requeued task")
			continue
		}
		log.Warn().
			Str("lease_id", lease.LeaseID).
			Str("task_id", lease.TaskID).
			Str("worker_id", lease.WorkerID).
			Str("status", string(status)).
			Msg("Lease recovered; task is no longer runnable")
	}
}

// checkWorkerHealth checks worker health based on heartbeats.
func (s *Scheduler) checkWorkerHealth() {
	now := time.Now()
	workers := s.server.workerRegistry.GetAllWorkers()

	suspectAfter := s.server.config.WorkerSuspectThreshold
	if suspectAfter <= 0 {
		suspectAfter = 10 * time.Second
	}
	offlineAfter := s.server.config.WorkerOfflineThreshold
	if offlineAfter <= 0 {
		offlineAfter = 15 * time.Second
	}

	for _, worker := range workers {
		worker.mu.RLock()
		lastHeartbeat := worker.LastHeartbeat
		status := worker.Status
		workerID := worker.ID
		worker.mu.RUnlock()

		if status == WorkerStatusOffline {
			continue
		}

		timeSinceHeartbeat := now.Sub(lastHeartbeat)

		if status == WorkerStatusOnline && timeSinceHeartbeat > suspectAfter {
			_ = s.server.workerRegistry.UpdateWorkerStatus(workerID, WorkerStatusSuspect)
			log.Warn().Str("worker_id", workerID).Dur("since_heartbeat", timeSinceHeartbeat).Msg("Worker marked as suspect")
			s.server.RecordActivity("worker", "warning", fmt.Sprintf("Worker %s is not responding", workerID))
		} else if status == WorkerStatusSuspect && timeSinceHeartbeat > offlineAfter {
			_ = s.server.workerRegistry.UpdateWorkerStatus(workerID, WorkerStatusOffline)
			log.Error().Str("worker_id", workerID).Dur("since_heartbeat", timeSinceHeartbeat).Msg("Worker marked as offline")
			s.server.RecordActivity("worker", "error", fmt.Sprintf("Worker %s went offline; recovering its tasks", workerID))

			// Reclaim tasks immediately instead of waiting for lease expiry.
			leases := s.server.leaseManager.ExpireWorkerLeases(workerID)
			s.recoverLeases(leases, "worker offline")
		}
	}
}

// ageJobPriorities increments the effective priority of waiting jobs to prevent starvation.
// Effective priority is calculated as: min(base_priority + eligible_wait_intervals, 10)
// where eligible_wait_intervals is the number of complete aging intervals since the job
// was last serviced (scheduled a task) or created.
func (s *Scheduler) ageJobPriorities() {
	if s.server.config.SchedulingPolicy != SchedulingPolicyFairShare {
		return
	}

	agingInterval := s.server.config.PriorityAgingInterval
	if agingInterval <= 0 {
		agingInterval = 30 * time.Second
	}

	s.server.aggregator.mu.Lock()
	defer s.server.aggregator.mu.Unlock()

	now := time.Now()
	for _, job := range s.server.aggregator.jobs {
		job.mu.Lock()
		// Only age jobs that are queued or running but not completed
		if job.Status == JobStatusQueued || job.Status == JobStatusRunning {
			// Calculate eligible intervals since last service (LastScheduledAt) or creation
			lastServiceTime := job.LastScheduledAt
			if lastServiceTime.IsZero() {
				lastServiceTime = job.CreatedAt
			}
			elapsed := now.Sub(lastServiceTime)
			// Count complete aging intervals since last service
			eligibleIntervals := int(elapsed / agingInterval)

			// Calculate effective priority from base priority + eligible intervals
			newPriority := job.Priority + eligibleIntervals
			if newPriority > 10 {
				newPriority = 10
			}
			if newPriority < 0 {
				newPriority = 0
			}

			// Only update if effective priority actually changes
			if newPriority != job.EffectivePriority {
				job.EffectivePriority = newPriority
				log.Debug().
					Str("job_id", job.JobID).
					Int("base_priority", job.Priority).
					Int("eligible_intervals", eligibleIntervals).
					Int("new_effective_priority", newPriority).
					Msg("Job priority aged")
			}
		}
		job.mu.Unlock()
	}
}

// AgeJobPrioritiesForTest manually triggers priority aging for testing.
func (s *Scheduler) AgeJobPrioritiesForTest() {
	s.ageJobPriorities()
}

// updateFairShareState updates the virtual runtime for a job when a task is scheduled.
func (s *Scheduler) updateFairShareState(job *Job) {
	if s.server.config.SchedulingPolicy != SchedulingPolicyFairShare {
		return
	}

	job.mu.Lock()
	defer job.mu.Unlock()

	if job.ShareWeight <= 0 {
		job.ShareWeight = 1
	}
	if job.ShareWeight > s.server.config.MaxShareWeight {
		job.ShareWeight = s.server.config.MaxShareWeight
	}

	// Virtual runtime increment is inversely proportional to share weight
	// Lower weight = larger increment = less frequent scheduling
	// Using a base quantum of 1ms in nanoseconds
	baseQuantum := int64(1_000_000) // 1ms in nanoseconds
	job.VirtualRuntime += baseQuantum * int64(s.server.config.MaxShareWeight) / int64(job.ShareWeight)
	job.LastScheduledAt = time.Now()

	log.Debug().
		Str("job_id", job.JobID).
		Int("share_weight", job.ShareWeight).
		Int64("virtual_runtime", job.VirtualRuntime).
		Msg("Updated fair-share state")
}

// intConfig reads a numeric configuration value from JSON or Go callers.
func intConfig(config map[string]any, key string, fallback int) int {
	if v, ok := int64Config(config, key); ok {
		return int(v)
	}
	return fallback
}

// int64Config reads a number that may arrive as float64 (encoding/json), int,
// int64, json.Number, or a numeric string.
func int64Config(config map[string]any, key string) (int64, bool) {
	v, ok := config[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint:
		return int64(n), true
	case uint64:
		return int64(n), true
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(n, 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

// IsWorkerEligibleForTest exposes the worker eligibility check for testing.
func (s *Scheduler) IsWorkerEligibleForTest(workerID string, supportedTypes []string) bool {
	return s.isWorkerEligible(workerID, supportedTypes)
}

// UpdateJobShareWeight updates the share weight of a job.
func (s *Scheduler) UpdateJobShareWeight(jobID string, weight int) {
	s.server.aggregator.mu.Lock()

	job, ok := s.server.aggregator.jobs[jobID]
	if !ok {
		s.server.aggregator.mu.Unlock()
		return
	}

	job.mu.Lock()
	if weight < 1 {
		weight = 1
	}
	if weight > s.server.config.MaxShareWeight {
		weight = s.server.config.MaxShareWeight
	}
	job.ShareWeight = weight
	job.mu.Unlock()

	s.server.aggregator.mu.Unlock()

	// persistJob acquires job.mu internally, so we must not hold it here.
	_ = s.server.aggregator.persistJob(job)
}

// UpdateJobPriority updates the priority of a job.
func (s *Scheduler) UpdateJobPriority(jobID string, priority int) {
	s.server.aggregator.mu.Lock()

	job, ok := s.server.aggregator.jobs[jobID]
	if !ok {
		s.server.aggregator.mu.Unlock()
		return
	}

	job.mu.Lock()
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}
	job.Priority = priority
	job.EffectivePriority = priority
	job.mu.Unlock()

	s.server.aggregator.mu.Unlock()

	// persistJob acquires job.mu internally, so we must not hold it here.
	_ = s.server.aggregator.persistJob(job)
}

// int32Config reads a numeric configuration value as int32.
func int32Config(config map[string]any, key string) (int32, bool) {
	if v, ok := int64Config(config, key); ok {
		return int32(v), true
	}
	return 0, false
}

// float64Config reads a numeric configuration value as float64.
func float64Config(config map[string]any, key string) (float64, bool) {
	v, ok := config[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		parsed, err := n.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(n, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}


