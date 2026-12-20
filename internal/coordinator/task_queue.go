package coordinator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

// TaskStatus represents the status of a task.
type TaskStatus string

const (
	TaskStatusQueued    TaskStatus = "QUEUED"
	TaskStatusLeased    TaskStatus = "LEASED"
	TaskStatusCompleted TaskStatus = "COMPLETED"
	TaskStatusFailed    TaskStatus = "FAILED"
	TaskStatusCancelled TaskStatus = "CANCELLED"
)

var (
	// ErrTaskNotFound is returned when a task no longer exists.
	ErrTaskNotFound = errors.New("task not found")
	// ErrTaskNotLeased is returned when a result arrives for a task that is not leased.
	ErrTaskNotLeased = errors.New("task not in leased state")
	// ErrLeaseMismatch is returned when a result arrives with the wrong lease.
	ErrLeaseMismatch = errors.New("lease mismatch")
	// ErrTaskAlreadyCompleted indicates that a duplicate result arrived for a task
	// that was already completed.
	ErrTaskAlreadyCompleted = errors.New("task already completed")
)

// Task represents a computational task.
type Task struct {
	TaskID          string
	JobID           string
	TaskType        string
	Priority        int
	Payload         []byte
	Status          TaskStatus
	AssignedWorker  string
	LeaseID         string
	LeaseExpiresAt  time.Time
	Attempt         int
	MaxAttempts     int
	Result          []byte
	ExecutionTimeMs int64
	LastError       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	// Checkpoint fields (M10)
	CheckpointData      []byte
	CheckpointVersion   int32
	CheckpointSequence  int64
	CheckpointUpdatedAt time.Time
	// Metadata for portable task specs and other extensible data
	Metadata adapter.Metadata
}

// TaskCounts holds aggregate task counts for a job.
type TaskCounts struct {
	Queued    int
	Leased    int
	Completed int
	Failed    int
	Cancelled int
}

// Terminal returns the number of tasks that will not execute again.
func (c TaskCounts) Terminal() int {
	return c.Completed + c.Failed + c.Cancelled
}

// TaskQueue manages the task queue.
type TaskQueue struct {
	mu       sync.RWMutex
	tasks    map[string]*Task
	jobTasks map[string][]string // jobID -> taskIDs
	server   *Server
}

// NewTaskQueue creates a new task queue.
func NewTaskQueue(server *Server) *TaskQueue {
	return &TaskQueue{
		tasks:    make(map[string]*Task),
		jobTasks: make(map[string][]string),
		server:   server,
	}
}

// EnqueueTask adds a task to the queue.
func (q *TaskQueue) EnqueueTask(task *Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if task.TaskID == "" {
		return errors.New("task ID is required")
	}
	if _, exists := q.tasks[task.TaskID]; exists {
		return fmt.Errorf("task already exists: %s", task.TaskID)
	}
	if task.Status == "" {
		task.Status = TaskStatusQueued
	}
	if task.MaxAttempts <= 0 {
		task.MaxAttempts = q.server.config.MaxRetries
	}
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}
	if task.UpdatedAt.IsZero() {
		task.UpdatedAt = task.CreatedAt
	}

	q.tasks[task.TaskID] = task
	q.jobTasks[task.JobID] = append(q.jobTasks[task.JobID], task.TaskID)

	return q.persistTask(task)
}

// DequeueTask atomically claims a task for a worker. It implements
// either priority-aware FIFO or weighted fair-share scheduling depending
// on the configured SchedulingPolicy.
// When resource scoring is enabled and the worker supports multiple task types,
// the worker's suitability for each task type is considered.
// If runtimeCapabilities is provided, task-level runtime compatibility is evaluated.
func (q *TaskQueue) DequeueTask(workerID string, supportedTypes []string, leaseDuration time.Duration, maxRetries int, runtimeCapabilities []*v1.RuntimeCapability) (*Task, *Lease, error) {
	supported := make(map[string]bool, len(supportedTypes))
	for _, t := range supportedTypes {
		supported[t] = true
	}

	q.mu.Lock()

	var candidates []*Task
	for _, task := range q.tasks {
		if task.Status != TaskStatusQueued || !supported[task.TaskType] {
			continue
		}
		if task.MaxAttempts > 0 && task.Attempt >= task.MaxAttempts {
			continue
		}

		// Skip tasks assigned to a specific worker for failover (not this worker)
		if task.AssignedWorker != "" && task.AssignedWorker != workerID {
			continue
		}

		// Check runtime compatibility - MANDATORY, always runs if runtime capabilities provided
		if len(runtimeCapabilities) > 0 {
			if compat := q.checkRuntimeCompatibility(task, runtimeCapabilities); !compat {
				continue // Skip incompatible tasks
			}
		}

		candidates = append(candidates, task)
	}

	if len(candidates) == 0 {
		q.mu.Unlock()
		return nil, nil, nil
	}

	// Get scheduling policy
	policy := q.server.config.SchedulingPolicy

	var task *Task
	if policy == SchedulingPolicyFairShare {
		// Fair-share scheduling: group by job, select job with lowest virtual runtime
		// among jobs with highest effective priority
		task = q.selectTaskFairShare(candidates, workerID)
	} else {
		// Legacy priority-aware FIFO
		// If resource scoring is enabled and multiple task types are supported,
		// consider worker suitability
		if q.server.config.EnableResourceScoring && len(supportedTypes) > 1 {
			task = q.selectTaskPriorityFIFOWithResource(candidates, workerID)
		} else {
			sort.Slice(candidates, func(i, j int) bool {
				if candidates[i].Priority != candidates[j].Priority {
					return candidates[i].Priority > candidates[j].Priority
				}
				if candidates[i].CreatedAt.Equal(candidates[j].CreatedAt) {
					return candidates[i].TaskID < candidates[j].TaskID
				}
				return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
			})
			task = candidates[0]
		}
	}

	if task == nil {
		q.mu.Unlock()
		return nil, nil, nil
	}

	// Verify job is still eligible (not cancelled, etc.)
	job, ok := q.server.aggregator.GetJob(task.JobID)
	if !ok {
		q.mu.Unlock()
		return nil, nil, nil
	}
	job.mu.Lock()
	if job.Status == JobStatusCancelled {
		job.mu.Unlock()
		q.mu.Unlock()
		return nil, nil, nil
	}
	job.mu.Unlock()

	task.Status = TaskStatusLeased
	task.AssignedWorker = workerID
	task.Attempt++
	task.UpdatedAt = time.Now()

	if task.MaxAttempts <= 0 {
		task.MaxAttempts = maxRetries
	}

	lease := q.server.leaseManager.CreateLease(
		task.TaskID,
		task.JobID,
		workerID,
		task.TaskType,
		task.Payload,
		task.Attempt,
		leaseDuration,
	)

	task.LeaseID = lease.LeaseID
	task.LeaseExpiresAt = lease.ExpiresAt

	if err := q.updateTask(task); err != nil {
		q.mu.Unlock()
		return nil, nil, err
	}

	attempt := *task
	q.mu.Unlock()

	// The lease and task are committed; progress and audit writes happen
	// outside the queue lock to avoid lock-order inversions.
	q.server.aggregator.MarkJobRunning(task.JobID)

	// Update fair-share state for the job and persist it
	if policy == SchedulingPolicyFairShare {
		q.server.scheduler.updateFairShareState(job)
		// Persist the updated fair-share state (virtual runtime, last scheduled time, effective priority)
		if err := q.server.aggregator.persistJob(job); err != nil {
			log.Error().Err(err).Str("job_id", task.JobID).Msg("Failed to persist fair-share state after scheduling")
		}
	}

	if err := q.recordTaskAttempt(&attempt, lease, "STARTED", ""); err != nil {
		log.Debug().Err(err).Str("task_id", task.TaskID).Msg("Failed to record task attempt")
	}

	log.Info().
		Str("task_id", task.TaskID).
		Str("job_id", task.JobID).
		Str("worker_id", workerID).
		Str("lease_id", lease.LeaseID).
		Int("attempt", task.Attempt).
		Msg("Task leased to worker")

	return task, lease, nil
}

// checkRuntimeCompatibility checks if a task is compatible with the worker's runtime capabilities.
// Returns true if compatible, false if not compatible or if compatibility cannot be determined.
// Returns false for malformed JSON, unsupported schema versions, or unverifiable mandatory requirements.
func (q *TaskQueue) checkRuntimeCompatibility(task *Task, workerRuntimeCapabilities []*v1.RuntimeCapability) bool {
	// Check if task has portable task spec metadata
	specJSON, ok := task.Metadata["portable_task_spec"]
	if !ok || specJSON == "" {
		// No portable spec - assume compatible for backward compatibility (legacy tasks)
		return true
	}

	// Parse the portable task spec
	var spec adapter.PortableTaskSpec
	if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
		// Malformed JSON - FAIL CLOSED: do not lease task with malformed spec
		log.Warn().Err(err).Str("task_id", task.TaskID).Msg("Failed to parse portable task spec, rejecting task")
		return false
	}

	// Check spec schema version
	if spec.SpecSchemaVersion != "" && spec.SpecSchemaVersion != "1.0" {
		log.Warn().Str("task_id", task.TaskID).Str("schema_version", spec.SpecSchemaVersion).Msg("Unsupported portable task spec schema version, rejecting task")
		return false
	}

	// Check execution requirements if present
	if spec.ExecutionRequirements != nil {
		execReq := spec.ExecutionRequirements

		// Check explicitly required runtime
		if execReq.RequiredRuntimeID != "" {
			runtimeFound := false
			for _, rc := range workerRuntimeCapabilities {
				if rc.RuntimeId == execReq.RequiredRuntimeID {
					runtimeFound = true
					break
				}
			}
			if !runtimeFound {
				log.Debug().Str("task_id", task.TaskID).Str("required_runtime", execReq.RequiredRuntimeID).Msg("Required runtime not available on worker")
				return false
			}
		}

		// Check required capabilities
		for _, reqCap := range execReq.RequiredCapabilities {
			capFound := false
			for _, rc := range workerRuntimeCapabilities {
				for _, ec := range rc.ExecutionCapabilities {
					if ec.CapabilityId == reqCap {
						capFound = true
						break
					}
				}
				if capFound {
					break
				}
			}
			if !capFound {
				log.Debug().Str("task_id", task.TaskID).Str("required_capability", reqCap).Msg("Required capability not available on worker")
				return false
			}
		}

		// Check supported OS
		if len(execReq.SupportedOS) > 0 {
			osMatch := false
			// We'd need worker OS here - for now, check if any runtime supports the OS
			for _, rc := range workerRuntimeCapabilities {
				for _, os := range rc.SupportedOs {
					for _, reqOS := range execReq.SupportedOS {
						if strings.EqualFold(os, reqOS) {
							osMatch = true
							break
						}
					}
					if osMatch {
						break
					}
				}
				if osMatch {
					break
				}
			}
			if !osMatch && len(workerRuntimeCapabilities) > 0 {
				log.Debug().Str("task_id", task.TaskID).Strs("required_os", execReq.SupportedOS).Msg("Worker OS not supported")
				return false
			}
		}

		// Check supported architecture
		if len(execReq.SupportedArch) > 0 {
			archMatch := false
			for _, rc := range workerRuntimeCapabilities {
				for _, arch := range rc.SupportedArch {
					for _, reqArch := range execReq.SupportedArch {
						if strings.EqualFold(arch, reqArch) {
							archMatch = true
							break
						}
					}
					if archMatch {
						break
					}
				}
				if archMatch {
					break
				}
			}
			if !archMatch && len(workerRuntimeCapabilities) > 0 {
				log.Debug().Str("task_id", task.TaskID).Strs("required_arch", execReq.SupportedArch).Msg("Worker architecture not supported")
				return false
			}
		}
	}

	// Check resource requirements
	if spec.ResourceRequirements != nil {
		rr := spec.ResourceRequirements

		// Minimum GPU count check
		if rr.MinGPUCount > 0 {
			hasGPU := false
			for _, rc := range workerRuntimeCapabilities {
				if rc.Resources != nil && len(rc.Resources.Gpus) > 0 {
					hasGPU = true
					break
				}
			}
			if !hasGPU {
				log.Debug().Str("task_id", task.TaskID).Int("required_gpu", int(rr.MinGPUCount)).Msg("Worker has no GPU but task requires GPU")
				return false
			}

			// Check VRAM if specified
			if rr.GPU != nil && rr.GPU.MinVRAMMB > 0 {
				hasEnoughVRAM := false
				for _, rc := range workerRuntimeCapabilities {
					if rc.Resources != nil {
						for _, gpu := range rc.Resources.Gpus {
							vramMB := gpu.VramBytes / (1024 * 1024)
							if vramMB >= rr.GPU.MinVRAMMB {
								hasEnoughVRAM = true
								break
							}
						}
					}
					if hasEnoughVRAM {
						break
					}
				}
				if !hasEnoughVRAM {
					log.Debug().Str("task_id", task.TaskID).Int64("required_vram_mb", rr.GPU.MinVRAMMB).Msg("Worker GPU VRAM insufficient")
					return false
				}
			}
		}
	}

	// Check checkpoint/retry requirements
	if spec.CheckpointRetry != nil && spec.CheckpointRetry.Checkpointable {
		hasCheckpointCap := false
		for _, rc := range workerRuntimeCapabilities {
			if rc.CheckpointFeatures != nil && rc.CheckpointFeatures.SupportsCheckpoint {
				hasCheckpointCap = true
				break
			}
		}
		if !hasCheckpointCap && len(workerRuntimeCapabilities) > 0 {
			log.Debug().Str("task_id", task.TaskID).Msg("Task requires checkpointing but worker runtime does not support it")
			return false
		}
	}

	// All checks passed
	return true
}

// selectTaskFairShare selects a task using weighted fair-share scheduling.
// It groups candidates by job, finds the job with the lowest virtual runtime
// among those with the highest effective priority, and returns the oldest task from that job.
// When resource scoring is enabled, it considers worker suitability for the task type.
func (q *TaskQueue) selectTaskFairShare(candidates []*Task, workerID string) *Task {
	// Group tasks by job
	jobTasks := make(map[string][]*Task)
	for _, task := range candidates {
		jobTasks[task.JobID] = append(jobTasks[task.JobID], task)
	}

	if len(jobTasks) == 0 {
		return nil
	}

	// Find the highest effective priority among jobs with queued tasks
	maxEffectivePriority := -1
	for jobID := range jobTasks {
		job, ok := q.server.aggregator.GetJob(jobID)
		if !ok {
			continue
		}
		job.mu.Lock()
		effPri := job.EffectivePriority
		job.mu.Unlock()
		if effPri > maxEffectivePriority {
			maxEffectivePriority = effPri
		}
	}

	// Filter to jobs with the highest effective priority
	type jobCandidate struct {
		jobID          string
		virtualRuntime int64
		createdAt      time.Time
		task           *Task
		suitability    float64 // Worker suitability score for this task type
	}

	var eligible []jobCandidate
	for jobID, tasks := range jobTasks {
		job, ok := q.server.aggregator.GetJob(jobID)
		if !ok {
			continue
		}
		job.mu.Lock()
		effPri := job.EffectivePriority
		vr := job.VirtualRuntime
		job.mu.Unlock()

		if effPri == maxEffectivePriority {
			// Find oldest task in this job
			oldest := tasks[0]
			for _, t := range tasks {
				if t.CreatedAt.Before(oldest.CreatedAt) {
					oldest = t
				}
			}

			// Calculate worker suitability for this task type
			suitability := 50.0 // Neutral default
			if q.server.config.EnableResourceScoring {
				suit := q.server.scheduler.scoreWorkerSuitabilityForTask(workerID, oldest.TaskType, int64(len(oldest.Payload)))
				suitability = suit.Score
			}

			eligible = append(eligible, jobCandidate{
				jobID:          jobID,
				virtualRuntime: vr,
				createdAt:      oldest.CreatedAt,
				task:           oldest,
				suitability:    suitability,
			})
		}
	}

	if len(eligible) == 0 {
		return nil
	}

	// Select job with lowest virtual runtime (has received least service relative to weight)
	// When resource scoring is enabled, use suitability as a tiebreaker (higher is better)
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].virtualRuntime != eligible[j].virtualRuntime {
			return eligible[i].virtualRuntime < eligible[j].virtualRuntime
		}
		// Tiebreaker: higher suitability score preferred
		if q.server.config.EnableResourceScoring {
			return eligible[i].suitability > eligible[j].suitability
		}
		return eligible[i].createdAt.Before(eligible[j].createdAt)
	})

	return eligible[0].task
}

// selectTaskPriorityFIFOWithResource selects a task using priority FIFO
// but considers worker suitability when multiple task types are available.
func (q *TaskQueue) selectTaskPriorityFIFOWithResource(candidates []*Task, workerID string) *Task {
	// Group by task type to evaluate suitability per type
	type taskCandidate struct {
		task        *Task
		suitability float64
	}

	var typedCandidates []taskCandidate
	for _, task := range candidates {
		suitability := 50.0 // Neutral default
		if q.server.config.EnableResourceScoring {
			suit := q.server.scheduler.scoreWorkerSuitabilityForTask(workerID, task.TaskType, int64(len(task.Payload)))
			suitability = suit.Score
		}
		typedCandidates = append(typedCandidates, taskCandidate{
			task:        task,
			suitability: suitability,
		})
	}

	// Sort by priority first, then suitability, then creation time
	sort.Slice(typedCandidates, func(i, j int) bool {
		if typedCandidates[i].task.Priority != typedCandidates[j].task.Priority {
			return typedCandidates[i].task.Priority > typedCandidates[j].task.Priority
		}
		// Higher suitability preferred
		if typedCandidates[i].suitability != typedCandidates[j].suitability {
			return typedCandidates[i].suitability > typedCandidates[j].suitability
		}
		if typedCandidates[i].task.CreatedAt.Equal(typedCandidates[j].task.CreatedAt) {
			return typedCandidates[i].task.TaskID < typedCandidates[j].task.TaskID
		}
		return typedCandidates[i].task.CreatedAt.Before(typedCandidates[j].task.CreatedAt)
	})

	return typedCandidates[0].task
}

// GetTask returns a copy of a task by ID.
func (q *TaskQueue) GetTask(taskID string) (*Task, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	task, ok := q.tasks[taskID]
	if !ok {
		return nil, false
	}
	return copyTask(task), true
}

// allTasks returns all tasks in the queue (caller must not modify returned tasks).
func (q *TaskQueue) allTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	result := make([]*Task, 0, len(q.tasks))
	for _, task := range q.tasks {
		result = append(result, task)
	}
	return result
}

// SaveCheckpoint atomically stores checkpoint data for a leased task in both
// the in-memory queue and the database. The in-memory update is required for
// subsequent scheduling/rebalancing decisions, which read from the queue.
func (q *TaskQueue) SaveCheckpoint(taskID string, data []byte, version int32, sequence int64) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, ok := q.tasks[taskID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, taskID)
	}
	if task.Status != TaskStatusLeased {
		return fmt.Errorf("%w: %s", ErrTaskNotLeased, task.Status)
	}
	if sequence <= task.CheckpointSequence {
		return fmt.Errorf("checkpoint sequence %d is not greater than current sequence %d", sequence, task.CheckpointSequence)
	}

	task.CheckpointData = append([]byte(nil), data...)
	task.CheckpointVersion = version
	task.CheckpointSequence = sequence
	task.CheckpointUpdatedAt = time.Now()
	task.UpdatedAt = time.Now()

	return q.updateTask(task)
}

// CompleteTask marks a task as completed with a result. The returned task is a
// snapshot that is safe to use after the call.
// Output artifacts are persisted BEFORE the task is marked completed to ensure
// data integrity - if persistence fails, the task is not marked as successful.
// In-memory task state is only mutated AFTER successful database persistence.
func (q *TaskQueue) CompleteTask(taskID, leaseID string, result []byte, executionTimeMs int64, outputArtifacts []*v1.OutputArtifactReference) (*Task, error) {
	q.mu.Lock()

	task, ok := q.tasks[taskID]
	if !ok {
		q.mu.Unlock()
		return nil, fmt.Errorf("%w: %s", ErrTaskNotFound, taskID)
	}
	if task.Status == TaskStatusCompleted {
		q.mu.Unlock()
		return copyTask(task), ErrTaskAlreadyCompleted
	}
	if task.Status != TaskStatusLeased {
		q.mu.Unlock()
		return copyTask(task), fmt.Errorf("%w: %s", ErrTaskNotLeased, task.Status)
	}
	if task.LeaseID != leaseID {
		q.mu.Unlock()
		return copyTask(task), ErrLeaseMismatch
	}

	jobID := task.JobID
	previousLeaseID := task.LeaseID
	assignedWorker := task.AssignedWorker

	// Validate and persist output artifacts FIRST (before any state mutation)
	if q.server.assetStore != nil && len(outputArtifacts) > 0 {
		for _, artifactRef := range outputArtifacts {
			if artifactRef == nil {
				continue
			}
			// Verify the artifact exists and belongs to this task/lease
			if err := q.server.assetStore.VerifyAssetOwnership(artifactRef.AssetId, taskID, leaseID); err != nil {
				q.mu.Unlock()
				return nil, fmt.Errorf("output artifact ownership verification failed: %w", err)
			}
			if err := q.server.assetStore.PersistTaskOutputArtifact(taskID, jobID, artifactRef); err != nil {
				q.mu.Unlock()
				return nil, fmt.Errorf("failed to persist output artifact: %w", err)
			}
		}
	}

	// Prepare the completed task snapshot
	task.Status = TaskStatusCompleted
	task.Result = append([]byte(nil), result...)
	task.ExecutionTimeMs = executionTimeMs
	task.LeaseID = ""
	task.LeaseExpiresAt = time.Time{}
	task.UpdatedAt = time.Now()
	snapshot := copyTask(task)

	// Now persist the completed task
	err := q.updateTask(task)
	q.mu.Unlock()

	if err != nil {
		return snapshot, err
	}

	q.server.leaseManager.ReleaseLease(previousLeaseID)
	// Release the lease-specific reservation for this worker
	q.server.workerRegistry.ReleaseLease(assignedWorker, previousLeaseID)
	attemptRecord := *snapshot
	attemptRecord.LeaseID = previousLeaseID
	_ = q.recordTaskAttempt(&attemptRecord, nil, "COMPLETED", "")
	q.server.aggregator.OnTaskCompleted(task.JobID, snapshot)

	log.Info().
		Str("task_id", taskID).
		Str("job_id", task.JobID).
		Int64("execution_time_ms", executionTimeMs).
		Msg("Task completed")

	return snapshot, nil
}

// FailTask marks a task as failed. If retryable and attempts remain, the task
// is requeued and willRetry is true.
func (q *TaskQueue) FailTask(taskID, leaseID, errorMsg string, retryable bool) (bool, error) {
	q.mu.Lock()

	task, ok := q.tasks[taskID]
	if !ok {
		q.mu.Unlock()
		return false, fmt.Errorf("%w: %s", ErrTaskNotFound, taskID)
	}
	if task.Status != TaskStatusLeased {
		q.mu.Unlock()
		return false, fmt.Errorf("%w: %s", ErrTaskNotLeased, task.Status)
	}
	if task.LeaseID != leaseID {
		q.mu.Unlock()
		return false, ErrLeaseMismatch
	}

	previousLeaseID := task.LeaseID
	previousWorker := task.AssignedWorker
	task.LastError = errorMsg
	task.LeaseID = ""
	task.LeaseExpiresAt = time.Time{}
	task.UpdatedAt = time.Now()

	retry := retryable && task.Attempt < task.MaxAttempts
	if retry {
		task.Status = TaskStatusQueued
		task.AssignedWorker = ""
	} else {
		task.Status = TaskStatusFailed
	}
	snapshot := copyTask(task)

	err := q.updateTask(task)
	q.mu.Unlock()

	if err != nil {
		return false, err
	}

	q.server.leaseManager.ReleaseLease(previousLeaseID)
	// Release the lease-specific reservation for this worker
	if previousWorker != "" {
		q.server.workerRegistry.ReleaseLease(previousWorker, previousLeaseID)
	}

	if retry {
		_ = q.recordTaskAttempt(snapshot, nil, "RETRY", errorMsg)
		log.Info().
			Str("task_id", taskID).
			Str("job_id", task.JobID).
			Int("attempt", task.Attempt).
			Int("max_attempts", task.MaxAttempts).
			Msg("Task requeued for retry")
		return true, nil
	}

	_ = q.recordTaskAttempt(snapshot, nil, "FAILED", errorMsg)
	q.server.aggregator.OnTaskFailed(task.JobID, snapshot)

	log.Warn().
		Str("task_id", taskID).
		Str("job_id", task.JobID).
		Str("error", errorMsg).
		Msg("Task failed permanently")

	return false, nil
}

// RequeueTask requeues a leased task, or marks it failed when attempts are
// exhausted. It is used when a worker disconnects or a lease expires.
// It returns the resulting task state and whether the task was requeued.
func (q *TaskQueue) RequeueTask(taskID, reason string) (TaskStatus, bool) {
	q.mu.Lock()

	task, ok := q.tasks[taskID]
	if !ok {
		q.mu.Unlock()
		return "", false
	}
	if task.Status != TaskStatusLeased {
		status := task.Status
		q.mu.Unlock()
		return status, false
	}

	// Capture original worker and lease ID BEFORE modifying the task
	originalWorker := task.AssignedWorker
	originalLeaseID := task.LeaseID

	task.LastError = reason
	task.AssignedWorker = ""
	task.LeaseID = ""
	task.LeaseExpiresAt = time.Time{}
	task.UpdatedAt = time.Now()

	requeued := task.Attempt < task.MaxAttempts
	if requeued {
		task.Status = TaskStatusQueued
	} else {
		task.Status = TaskStatusFailed
	}
	snapshot := copyTask(task)
	err := q.updateTask(task)
	q.mu.Unlock()

	if err != nil {
		log.Error().Err(err).Str("task_id", taskID).Msg("Failed to requeue task")
		return snapshot.Status, false
	}

	// Release the lease-specific reservation for this worker using captured original values
	if originalWorker != "" && originalLeaseID != "" {
		q.server.workerRegistry.ReleaseLease(originalWorker, originalLeaseID)
	}

	if !requeued {
		q.server.aggregator.OnTaskFailed(snapshot.JobID, snapshot)
	}
	return snapshot.Status, requeued
}

// FailAndRequeueTaskToWorker atomically transitions a leased task to queued
// state assigned to a specific replacement worker, without exposing an
// intermediate unassigned QUEUED state. This is used for targeted failover
// when a task fails on one worker and must be reassigned to a compatible
// alternative in a single safe operation.
//
// The operation:
//   - Validates the original task state (must be LEASED)
//   - Validates the original lease ID
//   - Verifies retry eligibility (attempts < maxAttempts)
//   - Clears the old lease
//   - Records the failure
//   - Assigns the selected replacement worker
//   - Preserves the retry budget
//   - Persists the new state
//   - Releases the original worker's reserved slot
//   - Records the attempt and recovery outcome
//
// Returns the resulting task status and whether the reassignment was committed.
func (q *TaskQueue) FailAndRequeueTaskToWorker(taskID, leaseID, targetWorkerID, errorMsg string) (TaskStatus, bool) {
	q.mu.Lock()

	task, ok := q.tasks[taskID]
	if !ok {
		q.mu.Unlock()
		return "", false
	}
	if task.Status != TaskStatusLeased {
		q.mu.Unlock()
		return task.Status, false
	}
	if task.LeaseID != leaseID {
		q.mu.Unlock()
		return "", false
	}

	// Verify retry budget: if attempts are exhausted, mark permanently failed.
	if task.Attempt >= task.MaxAttempts {
		task.Status = TaskStatusFailed
		task.LastError = errorMsg
		task.LeaseID = ""
		task.LeaseExpiresAt = time.Time{}
		task.UpdatedAt = time.Now()
		snapshot := copyTask(task)
		err := q.updateTask(task)
		q.mu.Unlock()

		if err != nil {
			return snapshot.Status, false
		}
		q.server.leaseManager.ReleaseLease(leaseID)
		if task.AssignedWorker != "" {
			q.server.workerRegistry.ReleaseLease(task.AssignedWorker, leaseID)
		}
		q.server.aggregator.OnTaskFailed(task.JobID, snapshot)
		return snapshot.Status, false
	}

	// Revalidate the target worker at commit time. The worker may have gone
	// offline, become full, or lost runtime compatibility between selection
	// and assignment. If the target is no longer valid, refuse reassignment
	// so the caller can fall back to standard failure handling.
	targetWorker, targetOk := q.server.workerRegistry.GetWorker(targetWorkerID)
	if !targetOk {
		q.mu.Unlock()
		log.Warn().
			Str("task_id", taskID).
			Str("target_worker", targetWorkerID).
			Msg("Failover target worker not registered, refusing reassignment")
		return "", false
	}
	targetWorker.mu.RLock()
	targetStatus := targetWorker.Status
	targetAvailableSlots := targetWorker.AvailableSlots()
	targetSupportedTypes := targetWorker.SupportedWorkloadTypes
	targetRuntimeCaps := targetWorker.RuntimeCapabilities
	targetWorker.mu.RUnlock()

	if targetStatus != WorkerStatusOnline {
		q.mu.Unlock()
		log.Warn().
			Str("task_id", taskID).
			Str("target_worker", targetWorkerID).
			Str("target_status", string(targetStatus)).
			Msg("Failover target worker not online, refusing reassignment")
		return "", false
	}

	if targetAvailableSlots <= 0 {
		q.mu.Unlock()
		log.Warn().
			Str("task_id", taskID).
			Str("target_worker", targetWorkerID).
			Msg("Failover target worker has no available slots, refusing reassignment")
		return "", false
	}

	// Verify target worker supports the task type
	targetSupportsTask := false
	for _, t := range targetSupportedTypes {
		if t == task.TaskType {
			targetSupportsTask = true
			break
		}
	}
	if !targetSupportsTask {
		// Also check runtime capabilities for the task type
		for _, rc := range targetRuntimeCaps {
			for _, st := range rc.SupportedTaskTypes {
				if st == task.TaskType && rc.Available && rc.Status != "open" {
					targetSupportsTask = true
					break
				}
			}
			if targetSupportsTask {
				break
			}
		}
	}
	if !targetSupportsTask {
		q.mu.Unlock()
		log.Warn().
			Str("task_id", taskID).
			Str("target_worker", targetWorkerID).
			Str("task_type", task.TaskType).
			Msg("Failover target worker does not support task type, refusing reassignment")
		return "", false
	}

	// Deep compatibility check using the task's PortableTaskSpec if available.
	// This validates required runtime ID, availability, circuit breaker state,
	// required capabilities, CPU/memory/GPU/disk requirements, OS/arch,
	// checkpoint requirements, and security/trust requirements.
	// Malformed specs, unsupported schema versions, and evaluation errors all
	// cause fail-closed rejection of reassignment.
	if task.Metadata != nil {
		if specJSON, ok := task.Metadata["portable_task_spec"]; ok && specJSON != "" {
			var spec adapter.PortableTaskSpec
			if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
				// Malformed PortableTaskSpec JSON - fail closed.
				q.mu.Unlock()
				log.Warn().
					Str("task_id", taskID).
					Str("target_worker", targetWorkerID).
					Str("reason", "malformed PortableTaskSpec JSON").
					Msg("Failover target worker rejected due to malformed task spec")
				return "", false
			}

			// Validate schema version.
			if spec.SpecSchemaVersion != "" && spec.SpecSchemaVersion != "1.0" {
				q.mu.Unlock()
				log.Warn().
					Str("task_id", taskID).
					Str("target_worker", targetWorkerID).
					Str("schema_version", spec.SpecSchemaVersion).
					Msg("Failover target worker rejected due to unsupported schema version")
				return "", false
			}

			ctx := context.Background()
			result, err := q.server.scheduler.RuntimeCompatibility().Evaluate(
				ctx, targetWorkerID, &spec,
				q.server.scheduler.NetworkMonitor(),
				q.server.scheduler.HostProtection(),
			)
			if err != nil {
				// Evaluation error - fail closed, never dereference nil result.
				q.mu.Unlock()
				log.Warn().
					Str("task_id", taskID).
					Str("target_worker", targetWorkerID).
					Str("reason", err.Error()).
					Msg("Failover target worker rejected due to compatibility evaluation error")
				return "", false
			}
			if result == nil {
				// Nil result - fail closed.
				q.mu.Unlock()
				log.Warn().
					Str("task_id", taskID).
					Str("target_worker", targetWorkerID).
					Msg("Failover target worker rejected due to nil compatibility result")
				return "", false
			}
			if !result.Compatible {
				q.mu.Unlock()
				log.Warn().
					Str("task_id", taskID).
					Str("target_worker", targetWorkerID).
					Str("reason", result.Explanation).
					Msg("Failover target worker failed deep compatibility check, refusing reassignment")
				return "", false
			}
		}
	}

	previousLeaseID := task.LeaseID
	previousWorker := task.AssignedWorker
	task.LastError = errorMsg
	task.LeaseID = ""
	task.LeaseExpiresAt = time.Time{}
	task.AssignedWorker = targetWorkerID
	task.Status = TaskStatusQueued
	task.UpdatedAt = time.Now()
	snapshot := copyTask(task)

	err := q.updateTask(task)
	q.mu.Unlock()

	if err != nil {
		return snapshot.Status, false
	}

	// Release the original lease and the original worker's slot
	q.server.leaseManager.ReleaseLease(previousLeaseID)
	if previousWorker != "" && previousLeaseID != "" {
		q.server.workerRegistry.ReleaseLease(previousWorker, previousLeaseID)
	}

	_ = q.recordTaskAttempt(snapshot, nil, "FAILOVER", errorMsg)

	log.Info().
		Str("task_id", taskID).
		Str("job_id", task.JobID).
		Str("failed_worker", previousWorker).
		Str("replacement_worker", targetWorkerID).
		Int("attempt", task.Attempt).
		Int("max_attempts", task.MaxAttempts).
		Msg("Task failed over to replacement worker")

	return snapshot.Status, true
}

// RequeueTaskToWorker requeues a leased task and assigns it to a specific
// worker for failover. It is used when a task fails on one runtime and needs
// to be reassigned to a compatible alternative. The task is marked as Queued
// with AssignedWorker set to the target worker, so only that worker can lease it.
func (q *TaskQueue) RequeueTaskToWorker(taskID, leaseID, targetWorkerID, reason string) (TaskStatus, bool) {
	q.mu.Lock()

	task, ok := q.tasks[taskID]
	if !ok {
		q.mu.Unlock()
		return "", false
	}
	if task.Status != TaskStatusLeased {
		status := task.Status
		q.mu.Unlock()
		return status, false
	}
	// If the task already has a lease, it must match the one being released.
	// If the task's lease is already empty (e.g., cleared by FailTask), allow
	// reassignment to a new worker for failover.
	if task.LeaseID != "" && task.LeaseID != leaseID {
		q.mu.Unlock()
		return "", false
	}

	originalWorker := task.AssignedWorker
	originalLeaseID := task.LeaseID

	task.LastError = reason
	task.AssignedWorker = targetWorkerID
	task.LeaseID = ""
	task.LeaseExpiresAt = time.Time{}
	task.UpdatedAt = time.Now()

	requeued := task.Attempt < task.MaxAttempts
	if requeued {
		task.Status = TaskStatusQueued
	} else {
		task.Status = TaskStatusFailed
	}
	snapshot := copyTask(task)
	err := q.updateTask(task)
	q.mu.Unlock()

	if err != nil {
		log.Error().Err(err).Str("task_id", taskID).Msg("Failed to requeue task to worker")
		return snapshot.Status, false
	}

	// Release the original lease
	if originalWorker != "" && originalLeaseID != "" {
		q.server.workerRegistry.ReleaseLease(originalWorker, originalLeaseID)
	}

	if !requeued {
		q.server.aggregator.OnTaskFailed(snapshot.JobID, snapshot)
	}
	return snapshot.Status, requeued
}

// CancelJobTasks cancels every queued or leased task for a job. It returns the
// number of affected tasks and the lease IDs that must be released by the
// caller.
func (q *TaskQueue) CancelJobTasks(jobID string) (int, []string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	cancelled := 0
	var leases []string
	for _, taskID := range q.jobTasks[jobID] {
		task, ok := q.tasks[taskID]
		if !ok {
			continue
		}
		if task.Status != TaskStatusQueued && task.Status != TaskStatusLeased {
			continue
		}
		assignedWorker := task.AssignedWorker
		leaseID := task.LeaseID
		if leaseID != "" {
			leases = append(leases, leaseID)
		}
		task.Status = TaskStatusCancelled
		task.AssignedWorker = ""
		task.LeaseID = ""
		task.LeaseExpiresAt = time.Time{}
		task.UpdatedAt = time.Now()
		if err := q.updateTask(task); err != nil {
			log.Error().Err(err).Str("task_id", task.TaskID).Msg("Failed to cancel task")
			continue
		}
		// Release lease-specific reservation if task was leased
		if assignedWorker != "" && leaseID != "" {
			q.server.workerRegistry.ReleaseLease(assignedWorker, leaseID)
		}
		cancelled++
	}
	return cancelled, leases
}

// GetJobTasks returns copies of all tasks for a job ordered by creation time
// and task ID.
func (q *TaskQueue) GetJobTasks(jobID string) []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	fmt.Printf("GetJobTasks: jobID=%s, jobTasks map has %d entries for this job\n", jobID, len(q.jobTasks[jobID]))

	taskIDs := q.jobTasks[jobID]
	tasks := make([]*Task, 0, len(taskIDs))
	for _, id := range taskIDs {
		fmt.Printf("  Looking up task %s\n", id)
		if task, ok := q.tasks[id]; ok {
			fmt.Printf("    Found task: ID=%s, Status=%s\n", task.TaskID, task.Status)
			tasks = append(tasks, copyTask(task))
		} else {
			fmt.Printf("    Task NOT FOUND in tasks map: %s\n", id)
		}
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].CreatedAt.Equal(tasks[j].CreatedAt) {
			return tasks[i].TaskID < tasks[j].TaskID
		}
		return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
	})
	fmt.Printf("GetJobTasks: returning %d tasks\n", len(tasks))
	return tasks
}

// GetQueuedTaskCount returns the number of queued tasks for a job.
func (q *TaskQueue) GetQueuedTaskCount(jobID string) int {
	q.mu.RLock()
	defer q.mu.RUnlock()

	count := 0
	for _, id := range q.jobTasks[jobID] {
		if task, ok := q.tasks[id]; ok && task.Status == TaskStatusQueued {
			count++
		}
	}
	return count
}

// GetTaskCounts returns task counts by status for a job.
func (q *TaskQueue) GetTaskCounts(jobID string) TaskCounts {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var counts TaskCounts
	for _, id := range q.jobTasks[jobID] {
		if task, ok := q.tasks[id]; ok {
			switch task.Status {
			case TaskStatusQueued:
				counts.Queued++
			case TaskStatusLeased:
				counts.Leased++
			case TaskStatusCompleted:
				counts.Completed++
			case TaskStatusFailed:
				counts.Failed++
			case TaskStatusCancelled:
				counts.Cancelled++
			}
		}
	}
	return counts
}

// GetAllTasks returns all tasks in the queue.
func (q *TaskQueue) GetAllTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	tasks := make([]*Task, 0, len(q.tasks))
	for _, task := range q.tasks {
		tasks = append(tasks, copyTask(task))
	}
	return tasks
}

// LoadTasks loads tasks from the database on startup. Leased tasks without a
// live lease are returned to the queue so they cannot become orphaned.
func (q *TaskQueue) LoadTasks() error {
	rows, err := q.server.db.Query(`
		SELECT task_id, job_id, assigned_worker, status, lease_id, lease_expires_at,
		       attempt, max_attempts, task_type, payload_json, result_json,
		       execution_time_ms, COALESCE(last_error, ''), COALESCE(priority, 0),
		       created_at, updated_at,
		       COALESCE(checkpoint_data, ''), COALESCE(checkpoint_version, 0), COALESCE(checkpoint_sequence, 0), COALESCE(checkpoint_updated_at, 0),
		       COALESCE(metadata_json, '')
		FROM tasks
		ORDER BY created_at, task_id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	q.mu.Lock()
	defer q.mu.Unlock()

	// Repairs are written after the result set closes: SQLite is configured
	// with a single connection, so writing while reading would deadlock.
	var repairs []*Task

	now := time.Now()
	rowCount := 0
	for rows.Next() {
		rowCount++
		task := &Task{}
		var assignedWorker, leaseID, taskType, payloadJSON, resultJSON, lastError, checkpointData, metadataJSON sql.NullString
		var leaseExpiresAt, executionTimeMs, checkpointUpdatedAt sql.NullInt64
		var createdAt, updatedAt, checkpointVersion, checkpointSequence int64

		if err := rows.Scan(
			&task.TaskID, &task.JobID, &assignedWorker, &task.Status, &leaseID, &leaseExpiresAt,
			&task.Attempt, &task.MaxAttempts, &taskType, &payloadJSON, &resultJSON, &executionTimeMs,
			&lastError, &task.Priority, &createdAt, &updatedAt,
			&checkpointData, &checkpointVersion, &checkpointSequence, &checkpointUpdatedAt,
			&metadataJSON,
		); err != nil {
			return err
		}

		if assignedWorker.Valid {
			task.AssignedWorker = assignedWorker.String
		}
		if leaseID.Valid {
			task.LeaseID = leaseID.String
		}
		if leaseExpiresAt.Valid {
			task.LeaseExpiresAt = time.UnixMilli(leaseExpiresAt.Int64)
		}
		if payloadJSON.Valid {
			task.Payload = []byte(payloadJSON.String)
		}
		if resultJSON.Valid {
			task.Result = []byte(resultJSON.String)
		}
		if taskType.Valid && taskType.String != "" && taskType.String != "unknown" {
			task.TaskType = taskType.String
		} else {
			task.TaskType = extractTaskType(task.Payload)
		}
		if executionTimeMs.Valid {
			task.ExecutionTimeMs = executionTimeMs.Int64
		}
		if lastError.Valid {
			task.LastError = lastError.String
		}
		if task.MaxAttempts <= 0 {
			task.MaxAttempts = q.server.config.MaxRetries
		}
		task.CreatedAt = time.UnixMilli(createdAt)
		task.UpdatedAt = time.UnixMilli(updatedAt)

		// Load checkpoint fields
		if checkpointData.Valid {
			task.CheckpointData = []byte(checkpointData.String)
		}
		task.CheckpointVersion = int32(checkpointVersion)
		task.CheckpointSequence = checkpointSequence
		if checkpointUpdatedAt.Valid && checkpointUpdatedAt.Int64 > 0 {
			task.CheckpointUpdatedAt = time.UnixMilli(checkpointUpdatedAt.Int64)
		}

		// Load metadata
		if metadataJSON.Valid && metadataJSON.String != "" {
			if err := json.Unmarshal([]byte(metadataJSON.String), &task.Metadata); err != nil {
				log.Warn().Err(err).Str("task_id", task.TaskID).Msg("Failed to parse task metadata, using empty metadata")
				task.Metadata = make(adapter.Metadata)
			}
		} else {
			task.Metadata = make(adapter.Metadata)
		}

		// A task persisted as LEASED without a usable lease is orphaned. Put it
		// back in the queue rather than waiting for a worker that may never
		// return. Tasks that have exhausted their attempts are failed so their
		// job can be finalized instead of waiting forever.
		if task.Status == TaskStatusLeased && (task.LeaseID == "" || task.LeaseExpiresAt.IsZero() || now.After(task.LeaseExpiresAt)) {
			if task.MaxAttempts > 0 && task.Attempt >= task.MaxAttempts {
				task.Status = TaskStatusFailed
				if task.LastError == "" {
					task.LastError = "attempts exhausted during coordinator restart"
				}
			} else {
				task.Status = TaskStatusQueued
			}
			task.AssignedWorker = ""
			task.LeaseID = ""
			task.LeaseExpiresAt = time.Time{}
			task.UpdatedAt = now
			repairs = append(repairs, task)
		}

		q.tasks[task.TaskID] = task
		q.jobTasks[task.JobID] = append(q.jobTasks[task.JobID], task.TaskID)
	}

	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	fmt.Printf("LoadTasks: scanned %d rows, loaded %d tasks, %d repairs\n", rowCount, len(q.tasks), len(repairs))

	for _, task := range repairs {
		if err := q.updateTask(task); err != nil {
			log.Error().Err(err).Str("task_id", task.TaskID).Msg("Failed to repair orphaned task")
		}
	}

	return nil
}

// persistTask saves a task to the database.
func (q *TaskQueue) persistTask(task *Task) error {
	metadataJSON := ""
	if task.Metadata != nil && len(task.Metadata) > 0 {
		if data, err := json.Marshal(task.Metadata); err == nil {
			metadataJSON = string(data)
		}
	}
	result, err := q.server.db.Exec(`
		INSERT INTO tasks (task_id, job_id, assigned_worker, status, lease_id, lease_expires_at,
		                  attempt, max_attempts, task_type, priority, payload_json, result_json,
		                  execution_time_ms, last_error, created_at, updated_at,
		                  checkpoint_data, checkpoint_version, checkpoint_sequence, checkpoint_updated_at,
		                  metadata_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, task.TaskID, task.JobID, task.AssignedWorker, task.Status, task.LeaseID,
		nullTime(task.LeaseExpiresAt), task.Attempt, task.MaxAttempts, task.TaskType, task.Priority,
		string(task.Payload), string(task.Result), task.ExecutionTimeMs, task.LastError,
		task.CreatedAt.UnixMilli(), task.UpdatedAt.UnixMilli(),
		task.CheckpointData, task.CheckpointVersion, task.CheckpointSequence, nullTime(task.CheckpointUpdatedAt),
		metadataJSON)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	fmt.Printf("persistTask: task_id=%s rows_affected=%d\n", task.TaskID, rowsAffected)
	return err
}

// updateTask updates a task in the database.
func (q *TaskQueue) updateTask(task *Task) error {
	metadataJSON := ""
	if task.Metadata != nil && len(task.Metadata) > 0 {
		if data, err := json.Marshal(task.Metadata); err == nil {
			metadataJSON = string(data)
		}
	}
	_, err := q.server.db.Exec(`
		UPDATE tasks SET assigned_worker=?, status=?, lease_id=?, lease_expires_at=?,
		                 attempt=?, max_attempts=?, task_type=?, priority=?, payload_json=?,
		                 result_json=?, execution_time_ms=?, last_error=?, updated_at=?,
		                 checkpoint_data=?, checkpoint_version=?, checkpoint_sequence=?, checkpoint_updated_at=?,
		                 metadata_json=?
		WHERE task_id=?
	`, task.AssignedWorker, task.Status, task.LeaseID, nullTime(task.LeaseExpiresAt),
		task.Attempt, task.MaxAttempts, task.TaskType, task.Priority, string(task.Payload),
		string(task.Result), task.ExecutionTimeMs, task.LastError, task.UpdatedAt.UnixMilli(),
		task.CheckpointData, task.CheckpointVersion, task.CheckpointSequence, nullTime(task.CheckpointUpdatedAt),
		metadataJSON, task.TaskID)
	return err
}

// recordTaskAttempt records a task attempt in the database.
func (q *TaskQueue) recordTaskAttempt(task *Task, lease *Lease, status, errorMsg string) error {
	attemptID := fmt.Sprintf("attempt-%s-%d-%s", task.TaskID, task.Attempt, status)
	workerID := task.AssignedWorker
	leaseID := ""
	startedAt := task.UpdatedAt
	if lease != nil {
		leaseID = lease.LeaseID
		workerID = lease.WorkerID
		startedAt = lease.CreatedAt
	} else if task.LeaseID != "" {
		leaseID = task.LeaseID
	}
	if startedAt.IsZero() {
		startedAt = task.CreatedAt
	}

	_, err := q.server.db.Exec(`
		INSERT OR REPLACE INTO task_attempts
			(attempt_id, task_id, worker_id, lease_id, status, error_message, started_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, attemptID, task.TaskID, workerID, leaseID, status, errorMsg,
		startedAt.UnixMilli(), time.Now().UnixMilli())
	return err
}

// extractTaskType extracts the task type from the payload for legacy rows.
func extractTaskType(payload []byte) string {
	var piPayload v1.MonteCarloPiPayload
	if proto.Unmarshal(payload, &piPayload) == nil && piPayload.Samples > 0 {
		return "monte_carlo_pi"
	}
	var mandelbrotPayload v1.MandelbrotPayload
	if proto.Unmarshal(payload, &mandelbrotPayload) == nil && mandelbrotPayload.TileWidth > 0 {
		return "mandelbrot"
	}
	var matrixPayload v1.MatrixMultiplyPayload
	if proto.Unmarshal(payload, &matrixPayload) == nil && matrixPayload.BlockSize > 0 {
		return "matrix_multiply"
	}
	return "unknown"
}

func copyTask(task *Task) *Task {
	if task == nil {
		return nil
	}
	clone := *task
	if task.Payload != nil {
		clone.Payload = append([]byte(nil), task.Payload...)
	}
	if task.Result != nil {
		clone.Result = append([]byte(nil), task.Result...)
	}
	if task.CheckpointData != nil {
		clone.CheckpointData = append([]byte(nil), task.CheckpointData...)
	}
	if task.Metadata != nil {
		clone.Metadata = make(adapter.Metadata, len(task.Metadata))
		for k, v := range task.Metadata {
			clone.Metadata[k] = v
		}
	}
	return &clone
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UnixMilli()
}


