package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/VivekRay19/NEURON/pkg/adapter"
	"github.com/rs/zerolog/log"
)

// CreatePlannedJob registers an adapter-produced workload plan as a job and
// enqueues its tasks in the existing scheduler queue. Adapters never create a
// second queue; they inherit leases, retries, checkpoints, fair-share, and
// priority aging from the coordinator.
func (s *Scheduler) CreatePlannedJob(ctx context.Context, plan adapter.WorkloadPlan) error {
	if err := plan.Validate(); err != nil {
		return fmt.Errorf("invalid workload plan: %w", err)
	}

	jobID := plan.WorkloadID
	if _, exists := s.server.aggregator.GetJob(jobID); exists {
		return fmt.Errorf("job already exists: %s", jobID)
	}

	priority := plan.JobConfig.Priority
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}

	shareWeight := plan.JobConfig.ShareWeight
	if shareWeight <= 0 {
		shareWeight = s.server.config.DefaultShareWeight
	}
	if shareWeight < 1 {
		shareWeight = 1
	}
	if shareWeight > s.server.config.MaxShareWeight {
		shareWeight = s.server.config.MaxShareWeight
	}

	jobType := plan.JobConfig.JobType
	if jobType == "" {
		jobType = plan.WorkloadType
	}

	config := make(map[string]any, len(plan.JobConfig.Config)+8)
	for key, value := range plan.JobConfig.Config {
		config[key] = value
	}
	config["adapter_id"] = plan.AdapterID
	config["adapter_version"] = plan.AdapterVersion
	config["workload_type"] = plan.WorkloadType
	config["priority"] = priority
	config["share_weight"] = shareWeight
	config["aggregation_strategy"] = plan.AggregationStrategy
	if len(plan.InputDependencies) > 0 {
		config["input_dependencies"] = plan.InputDependencies
	}
	if len(plan.CompatibilityRequirements.RequiredTaskTypes) > 0 {
		config["required_task_types"] = plan.CompatibilityRequirements.RequiredTaskTypes
	}

	now := time.Now()
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("encode job configuration: %w", err)
	}

	ownerID := plan.JobConfig.OwnerID
	_, err = s.server.db.Exec(`
		INSERT INTO jobs (job_id, job_type, status, priority, total_tasks, completed_tasks, failed_tasks, configuration_json, result_json, last_error, created_at, completed_at, share_weight, virtual_runtime, effective_priority, last_scheduled_at, owner_id)
		VALUES (?, ?, 'QUEUED', ?, ?, 0, 0, ?, NULL, NULL, ?, NULL, ?, 0, ?, NULL, ?)
	`, jobID, jobType, priority, len(plan.Tasks), string(configJSON), now.UnixMilli(), shareWeight, priority, ownerID)
	if err != nil {
		return fmt.Errorf("persist job: %w", err)
	}

	job := &Job{
		JobID:             jobID,
		JobType:           jobType,
		Status:            JobStatusQueued,
		Priority:          priority,
		EffectivePriority: priority,
		ShareWeight:       shareWeight,
		TotalTasks:        len(plan.Tasks),
		Configuration:     config,
		CreatedAt:         now,
		OwnerID:           ownerID,
	}
	// Bind host-staged assets to the job
	fmt.Printf("DEBUG: Binding host-staged assets to job, num_deps=%d job_id=%s\n", len(plan.InputDependencies), jobID)
	if s.server.assetStore != nil && len(plan.InputDependencies) > 0 {
		for _, dep := range plan.InputDependencies {
			if dep.AssetID != "" {
				fmt.Printf("DEBUG: Binding host-staged asset to job asset_id=%s job_id=%s\n", dep.AssetID, jobID)
				if err := s.server.assetStore.BindAssetToJob(dep.AssetID, jobID); err != nil {
					fmt.Printf("WARN: Failed to bind host-staged asset to job asset_id=%s job_id=%s err=%v\n", dep.AssetID, jobID, err)
				} else {
					fmt.Printf("DEBUG: Successfully bound host-staged asset to job asset_id=%s job_id=%s\n", dep.AssetID, jobID)
				}
			}
		}
	}

	for _, definition := range plan.Tasks {
		task := &Task{
			TaskID:      definition.TaskID,
			JobID:       jobID,
			TaskType:    definition.TaskType,
			Priority:    priority,
			Payload:     definition.Payload,
			Status:      TaskStatusQueued,
			Attempt:     0,
			MaxAttempts: definition.EffectiveMaxAttempts(s.server.config.MaxRetries),
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := s.server.taskQueue.EnqueueTask(task); err != nil {
			// Roll back already-enqueued tasks so a partially submitted job
			// does not linger in the queue.
			s.server.taskQueue.CancelJobTasks(jobID)
			job.mu.Lock()
			job.Status = JobStatusFailed
			job.LastError = "failed to enqueue planned task: " + err.Error()
			job.CompletedAt = time.Now()
			job.mu.Unlock()
			if persistErr := s.server.aggregator.persistJob(job); persistErr != nil {
				log.Error().Err(persistErr).Str("job_id", jobID).Msg("Failed to persist failed planned job")
			}
			return fmt.Errorf("enqueue task %s: %w", definition.TaskID, err)
		}
	}

	s.server.RecordActivity("workload", "info", fmt.Sprintf(
		"Workload %s submitted by adapter %s (%d tasks)", jobID, plan.AdapterID, len(plan.Tasks)))
	log.Info().
		Str("job_id", jobID).
		Str("adapter_id", plan.AdapterID).
		Str("workload_type", plan.WorkloadType).
		Int("task_count", len(plan.Tasks)).
		Msg("Planned workload submitted")

	return nil
}

// CreatePortablePlannedJob registers a portable workload plan as a job and
// enqueues its tasks in the existing scheduler queue. This version supports
// the portable task specification with runtime requirements.
func (s *Scheduler) CreatePortablePlannedJob(ctx context.Context, plan *adapter.PortableWorkloadPlan) error {
	result := adapter.ValidatePortableWorkloadPlan(plan)
	if !result.Valid {
		errMsg := "invalid portable workload plan"
		for _, e := range result.Errors {
			errMsg += fmt.Sprintf(": %s (%s)", e.Message, e.Field)
		}
		return fmt.Errorf("invalid portable workload plan: %s", errMsg)
	}

	jobID := plan.WorkloadID
	if _, exists := s.server.aggregator.GetJob(jobID); exists {
		return fmt.Errorf("job already exists: %s", jobID)
	}

	priority := plan.JobConfig.Priority
	if priority < 0 {
		priority = 0
	}
	if priority > 10 {
		priority = 10
	}

	shareWeight := plan.JobConfig.ShareWeight
	if shareWeight <= 0 {
		shareWeight = s.server.config.DefaultShareWeight
	}
	if shareWeight < 1 {
		shareWeight = 1
	}
	if shareWeight > s.server.config.MaxShareWeight {
		shareWeight = s.server.config.MaxShareWeight
	}

	jobType := plan.JobConfig.JobType
	if jobType == "" {
		jobType = plan.WorkloadType
	}

	config := make(map[string]any, len(plan.JobConfig.Config)+16)
	for key, value := range plan.JobConfig.Config {
		config[key] = value
	}
	config["adapter_id"] = plan.AdapterID
	config["adapter_version"] = plan.AdapterVersion
	config["workload_type"] = plan.WorkloadType
	config["priority"] = priority
	config["share_weight"] = shareWeight
	config["aggregation_strategy"] = plan.AggregationStrategy
	if len(plan.InputDependencies) > 0 {
		config["input_dependencies"] = plan.InputDependencies
	}
	if len(plan.CompatibilityRequirements.RequiredTaskTypes) > 0 {
		config["required_task_types"] = plan.CompatibilityRequirements.RequiredTaskTypes
	}

	// Store portable execution hints for runtime-aware scheduling
	if plan.ExecutionHints != nil {
		hintsJSON, _ := json.Marshal(plan.ExecutionHints)
		config["execution_hints"] = string(hintsJSON)
	}

	// Store portable task specs for runtime-aware scheduling
	// We store a summary that can be used for compatibility checks
	portableTaskSpecs := make([]map[string]any, len(plan.Tasks))
	for i, spec := range plan.Tasks {
		specMap := map[string]any{
			"workload_id":            spec.WorkloadID,
			"workload_type":          spec.WorkloadType,
			"task_type":              spec.WorkloadType, // default to workload type
			"description":            spec.Description,
			"execution_requirements": spec.ExecutionRequirements,
			"runtime_preferences":    spec.RuntimePreferences,
			"resource_requirements":  spec.ResourceRequirements,
			"partitioning":           spec.Partitioning,
			"checkpoint_retry":       spec.CheckpointRetry,
			"security":               spec.Security,
		}
		portableTaskSpecs[i] = specMap
	}
	specsJSON, _ := json.Marshal(portableTaskSpecs)
	config["portable_task_specs"] = string(specsJSON)

	now := time.Now()
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("encode job configuration: %w", err)
	}

	ownerID := plan.JobConfig.OwnerID
	_, err = s.server.db.Exec(`
		INSERT INTO jobs (job_id, job_type, status, priority, total_tasks, completed_tasks, failed_tasks, configuration_json, result_json, last_error, created_at, completed_at, share_weight, virtual_runtime, effective_priority, last_scheduled_at, owner_id)
		VALUES (?, ?, 'QUEUED', ?, ?, 0, 0, ?, NULL, NULL, ?, NULL, ?, 0, ?, NULL, ?)
	`, jobID, jobType, priority, len(plan.Tasks), string(configJSON), now.UnixMilli(), shareWeight, priority, ownerID)
	if err != nil {
		return fmt.Errorf("persist job: %w", err)
	}

	job := &Job{
		JobID:             jobID,
		JobType:           jobType,
		Status:            JobStatusQueued,
		Priority:          priority,
		EffectivePriority: priority,
		ShareWeight:       shareWeight,
		TotalTasks:        len(plan.Tasks),
		Configuration:     config,
		CreatedAt:         now,
		OwnerID:           ownerID,
	}
	// Bind host-staged assets to the job
	fmt.Printf("DEBUG: Binding host-staged assets to job, num_deps=%d job_id=%s\n", len(plan.InputDependencies), jobID)
	if s.server.assetStore != nil && len(plan.InputDependencies) > 0 {
		for _, dep := range plan.InputDependencies {
			if dep.AssetID != "" {
				fmt.Printf("DEBUG: Binding host-staged asset to job asset_id=%s job_id=%s\n", dep.AssetID, jobID)
				if err := s.server.assetStore.BindAssetToJob(dep.AssetID, jobID); err != nil {
					fmt.Printf("WARN: Failed to bind host-staged asset to job asset_id=%s job_id=%s err=%v\n", dep.AssetID, jobID, err)
				} else {
					fmt.Printf("DEBUG: Successfully bound host-staged asset to job asset_id=%s job_id=%s\n", dep.AssetID, jobID)
				}
			}
		}
	}

	for _, definition := range plan.Tasks {
		// Create portable task spec JSON for this specific task
		specJSON, _ := json.Marshal(definition)

		task := &Task{
			TaskID:      definition.WorkloadID,
			JobID:       jobID,
			TaskType:    definition.WorkloadType,
			Priority:    priority,
			Payload:     definition.Input.InlinePayload, // Use input payload
			Status:      TaskStatusQueued,
			Attempt:     0,
			MaxAttempts: 3, // Default, can be overridden by checkpoint retry
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		// Store portable task spec in task metadata
		if task.Metadata == nil {
			task.Metadata = make(adapter.Metadata)
		}
		task.Metadata["portable_task_spec"] = string(specJSON)
		task.Metadata["workload_type"] = definition.WorkloadType

		if err := s.server.taskQueue.EnqueueTask(task); err != nil {
			// Roll back already-enqueued tasks so a partially submitted job
			// does not linger in the queue.
			s.server.taskQueue.CancelJobTasks(jobID)
			job.mu.Lock()
			job.Status = JobStatusFailed
			job.LastError = "failed to enqueue planned task: " + err.Error()
			job.CompletedAt = time.Now()
			job.mu.Unlock()
			if persistErr := s.server.aggregator.persistJob(job); persistErr != nil {
				log.Error().Err(persistErr).Str("job_id", jobID).Msg("Failed to persist failed planned job")
			}
			return fmt.Errorf("enqueue task %s: %w", definition.WorkloadID, err)
		}
	}

	s.server.RecordActivity("workload", "info", fmt.Sprintf(
		"Portable workload %s submitted by adapter %s (%d tasks)", jobID, plan.AdapterID, len(plan.Tasks)))
	log.Info().
		Str("job_id", jobID).
		Str("adapter_id", plan.AdapterID).
		Str("workload_type", plan.WorkloadType).
		Int("task_count", len(plan.Tasks)).
		Msg("Portable workload submitted")

	return nil
}

// schedulerWorkloadBridge adapts the coordinator scheduler to the public
type schedulerWorkloadBridge struct {
	server *Server
}

// CreatePlannedJob implements adapter.WorkloadBridge.
func (b *schedulerWorkloadBridge) CreatePlannedJob(ctx context.Context, plan adapter.WorkloadPlan) error {
	return b.server.scheduler.CreatePlannedJob(ctx, plan)
}

// GetJobProgress implements adapter.WorkloadBridge.
func (b *schedulerWorkloadBridge) GetJobProgress(ctx context.Context, jobID string) (adapter.JobProgress, bool, error) {
	progress, ok := b.server.GetJobProgress(jobID)
	return progress, ok, nil
}

// GetTaskResults implements adapter.WorkloadBridge.
func (b *schedulerWorkloadBridge) GetTaskResults(ctx context.Context, jobID string) ([]adapter.TaskResult, error) {
	return b.server.GetAdapterTaskResults(jobID), nil
}

// CancelJob implements adapter.WorkloadBridge.
func (b *schedulerWorkloadBridge) CancelJob(ctx context.Context, jobID string) error {
	return b.server.CancelJob(jobID)
}

// GetJobProgress returns scheduler progress in the adapter-neutral shape.
func (s *Server) GetJobProgress(jobID string) (adapter.JobProgress, bool) {
	job, ok := s.aggregator.GetJob(jobID)
	if !ok {
		return adapter.JobProgress{}, false
	}

	job.mu.Lock()
	defer job.mu.Unlock()
	return adapter.JobProgress{
		JobID:          job.JobID,
		Status:         string(job.Status),
		TotalTasks:     job.TotalTasks,
		CompletedTasks: job.CompletedTasks,
		FailedTasks:    job.FailedTasks,
		LastError:      job.LastError,
		CreatedAt:      job.CreatedAt,
		CompletedAt:    job.CompletedAt,
	}, true
}

// GetAdapterTaskResults returns per-task outcomes in the adapter result shape.
func (s *Server) GetAdapterTaskResults(jobID string) []adapter.TaskResult {
	tasks := s.taskQueue.GetJobTasks(jobID)
	results := make([]adapter.TaskResult, 0, len(tasks))
	for _, task := range tasks {
		status := adapter.TaskResultStatusPending
		switch task.Status {
		case TaskStatusCompleted:
			status = adapter.TaskResultStatusCompleted
		case TaskStatusFailed:
			status = adapter.TaskResultStatusFailed
		case TaskStatusCancelled:
			status = adapter.TaskResultStatusCancelled
		case TaskStatusLeased:
			status = adapter.TaskResultStatusRunning
		}
		result := adapter.TaskResult{
			TaskID:          task.TaskID,
			TaskType:        task.TaskType,
			Status:          status,
			WorkerID:        task.AssignedWorker,
			Attempt:         task.Attempt,
			ExecutionTimeMs: task.ExecutionTimeMs,
			Error:           task.LastError,
			CompletedAt:     task.UpdatedAt,
		}
		if len(task.Result) > 0 {
			result.Result = json.RawMessage(task.Result)
		}
		results = append(results, result)
	}
	return results
}

// RegisterAdapter registers an application adapter with the coordinator.
func (s *Server) RegisterAdapter(applicationAdapter adapter.ApplicationAdapter) error {
	if s.adapterRegistry == nil {
		return fmt.Errorf("adapter registry is not initialized")
	}
	if err := s.adapterRegistry.Register(applicationAdapter); err != nil {
		return err
	}
	manifest := applicationAdapter.Manifest()
	s.RecordActivity("adapter", "info", fmt.Sprintf("Adapter %s registered (v%s)", manifest.ID, manifest.Version))
	return nil
}

// AdapterRegistry returns the coordinator adapter registry.
func (s *Server) AdapterRegistry() *adapter.AdapterRegistry {
	return s.adapterRegistry
}

// WorkloadRuntime returns the coordinator workload runtime.
func (s *Server) WorkloadRuntime() *adapter.WorkloadRuntime {
	return s.workloadRuntime
}

