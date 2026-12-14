package adapter

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

// Metadata holds arbitrary string metadata attached to workloads, tasks, and
// results. It is intentionally string-only so it serializes predictably through
// JSON, HTTP, and SQLite.
type Metadata map[string]string

// AdapterCapability identifies an optional capability implemented by an adapter.
type AdapterCapability string

const (
	// CapabilityDiscovery means the adapter can discover workloads.
	CapabilityDiscovery AdapterCapability = "discovery"
	// CapabilityPlanning means the adapter can turn requests into task plans.
	CapabilityPlanning AdapterCapability = "planning"
	// CapabilityAggregation means the adapter can aggregate task results.
	CapabilityAggregation AdapterCapability = "aggregation"
	// CapabilityCheckpointing means adapter tasks can checkpoint their progress.
	CapabilityCheckpointing AdapterCapability = "checkpointing"
	// CapabilityStreaming means the adapter can stream intermediate results.
	CapabilityStreaming AdapterCapability = "streaming"
	// CapabilityDependencies means the adapter needs input assets or task dependencies.
	CapabilityDependencies AdapterCapability = "dependencies"
	// CapabilityResourceRequirements means the adapter describes CPU/memory needs.
	CapabilityResourceRequirements AdapterCapability = "resource_requirements"
)

// GPURequirements describes GPU requirements
type GPURequirements struct {
	Required           bool   `json:"required,omitempty"`
	MinVRAMMB          int64  `json:"min_vram_mb,omitempty"`
	PreferredVRAMMB    int64  `json:"preferred_vram_mb,omitempty"`
	ComputeCapability  string `json:"compute_capability,omitempty"`
	CUDAVersion        string `json:"cuda_version,omitempty"`
	Vendor             string `json:"vendor,omitempty"`
}

// WorkloadRequest is a request to execute an application workload.
type WorkloadRequest struct {
	// WorkloadID is a caller-supplied unique identifier for the workload.
	WorkloadID string `json:"workload_id"`

	// AdapterID selects the adapter. It may be empty when WorkloadType
	// uniquely identifies an enabled adapter.
	AdapterID string `json:"adapter_id,omitempty"`

	// WorkloadType is the application-level workload type (for example
	// "batch-text-analysis").
	WorkloadType string `json:"workload_type"`

	// Config is adapter-specific configuration validated by the adapter.
	Config map[string]any `json:"config,omitempty"`

	// Priority is the job priority from 0 (lowest) to 10 (highest).
	Priority int `json:"priority,omitempty"`

	// ShareWeight is the fair-share weight from 1 to 10. Zero means the
	// coordinator default.
	ShareWeight int `json:"share_weight,omitempty"`

	// ExecutionConstraints limits placement and concurrency.
	ExecutionConstraints ExecutionConstraints `json:"execution_constraints,omitempty"`

	// Metadata is free-form request metadata.
	Metadata Metadata `json:"metadata,omitempty"`

	// CreatedAt is when the request was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// Validate checks the request for required fields and valid ranges.
func (r *WorkloadRequest) Validate() error {
	if r.WorkloadID == "" {
		return ErrMissingField("workload_id")
	}
	if !isValidWorkloadID(r.WorkloadID) {
		return ErrInvalidField("workload_id", "must contain only letters, digits, '.', '_', ':', or '-'")
	}
	if r.WorkloadType == "" {
		return ErrMissingField("workload_type")
	}
	if r.Priority < 0 || r.Priority > 10 {
		return ErrInvalidField("priority", "must be between 0 and 10")
	}
	if r.ShareWeight < 0 || r.ShareWeight > 10 {
		return ErrInvalidField("share_weight", "must be between 0 and 10")
	}
	return nil
}

// WorkloadPlan is the adapter-produced execution plan for a workload. The
// coordinator turns each TaskDefinition into a task in the existing scheduler
// queue; the adapter does not run its own queue.
type WorkloadPlan struct {
	WorkloadID     string `json:"workload_id"`
	AdapterID      string `json:"adapter_id"`
	AdapterVersion string `json:"adapter_version,omitempty"`
	WorkloadType   string `json:"workload_type"`

	// JobConfig controls how the coordinator registers the job.
	JobConfig JobConfig `json:"job_config"`

	// Tasks are the units of work submitted to the scheduler.
	Tasks []TaskDefinition `json:"tasks"`

	// InputDependencies are files or remote assets required before execution.
	InputDependencies []InputDependency `json:"input_dependencies,omitempty"`

	// ResultExpectations describes results used for validation and aggregation.
	ResultExpectations ResultExpectations `json:"result_expectations,omitempty"`

	// AggregationStrategy is an adapter-defined strategy name (for example "merge").
	AggregationStrategy string `json:"aggregation_strategy,omitempty"`

	// CompatibilityRequirements restricts which workers may execute tasks.
	CompatibilityRequirements CompatibilityRequirements `json:"compatibility_requirements,omitempty"`

	// CheckpointPolicy controls checkpoint persistence for this workload.
	CheckpointPolicy CheckpointPolicy `json:"checkpoint_policy,omitempty"`

	// ExecutionConstraints limits placement and concurrency.
	ExecutionConstraints ExecutionConstraints `json:"execution_constraints,omitempty"`

	Metadata  Metadata  `json:"metadata,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// JobConfig controls job registration in the coordinator scheduler.
type JobConfig struct {
	// JobType is the coordinator-visible job type. It defaults to WorkloadType.
	JobType string `json:"job_type,omitempty"`

	// Priority is the job priority from 0 to 10.
	Priority int `json:"priority,omitempty"`

	// ShareWeight is the fair-share weight from 1 to 10. Zero means default.
	ShareWeight int `json:"share_weight,omitempty"`

	// TaskBatchSize is retained for coordinator compatibility. Plugin plans
	// generally use one task per TaskDefinition and leave this at 1.
	TaskBatchSize int `json:"task_batch_size,omitempty"`

	// Config is stored as the job configuration JSON for observability.
	Config map[string]any `json:"config,omitempty"`
}

// TaskDefinition describes one schedulable task in a workload plan.
type TaskDefinition struct {
	TaskID   string `json:"task_id"`
	TaskType string `json:"task_type"`

	// Payload is opaque adapter-defined task payload (typically JSON or protobuf).
	Payload []byte `json:"payload,omitempty"`

	// ResourceNeeds describes the resources required by this task.
	ResourceNeeds ResourceRequirements `json:"resource_needs,omitempty"`

	// Dependencies lists task IDs that must complete before this task starts.
	// Dependencies are validated to form an acyclic graph. Per-task DAG gating
	// is not yet enforced by the coordinator (see docs/ADAPTER_SDK.md).
	Dependencies []string `json:"dependencies,omitempty"`

	// RetryPolicy controls retries for this task.
	RetryPolicy RetryPolicy `json:"retry_policy,omitempty"`

	// Checkpointable indicates the handler supports checkpoint/resume.
	Checkpointable bool `json:"checkpointable,omitempty"`

	// MaxRetries overrides RetryPolicy.MaxRetries when set.
	MaxRetries int `json:"max_retries,omitempty"`

	// Timeout is the optional task execution timeout.
	Timeout time.Duration `json:"timeout,omitempty"`

	Metadata Metadata `json:"metadata,omitempty"`
}

// ResourceRequirements describes the resources a workload or task needs.
// CPUCores and MemoryBytes are hard minimums; preferred values guide placement.
type ResourceRequirements struct {
	CPUCores             float64         `json:"cpu_cores,omitempty"`
	MemoryBytes          int64           `json:"memory_bytes,omitempty"`
	DiskBytes            int64           `json:"disk_bytes,omitempty"`
	GPUCount             int             `json:"gpu_count,omitempty"`
	GPURequirements      *GPURequirements `json:"gpu_requirements,omitempty"`
	PreferredCPUCores    float64         `json:"preferred_cpu_cores,omitempty"`
	PreferredMemoryBytes int64           `json:"preferred_memory_bytes,omitempty"`
	PreferredDiskBytes   int64           `json:"preferred_disk_bytes,omitempty"`
	OS                   string          `json:"os,omitempty"`
	Arch                 string          `json:"arch,omitempty"`
	Tags                 []string        `json:"tags,omitempty"`
}

// Validate checks that resource requirements are not negative.
func (r ResourceRequirements) Validate() error {
	if r.CPUCores < 0 || r.PreferredCPUCores < 0 {
		return ErrInvalidField("cpu_cores", "must not be negative")
	}
	if r.MemoryBytes < 0 || r.PreferredMemoryBytes < 0 {
		return ErrInvalidField("memory_bytes", "must not be negative")
	}
	if r.DiskBytes < 0 || r.PreferredDiskBytes < 0 {
		return ErrInvalidField("disk_bytes", "must not be negative")
	}
	if r.GPUCount < 0 {
		return ErrInvalidField("gpu_count", "must not be negative")
	}
	return nil
}

// RetryPolicy controls retry backoff for a task. The coordinator currently
// uses MaxRetries; backoff fields are carried for future scheduling policies.
type RetryPolicy struct {
	MaxRetries        int           `json:"max_retries,omitempty"`
	BackoffBase       time.Duration `json:"backoff_base,omitempty"`
	BackoffMax        time.Duration `json:"backoff_max,omitempty"`
	BackoffMultiplier float64       `json:"backoff_multiplier,omitempty"`
}

// InputDependency identifies a local or remote asset needed by a workload.
type InputDependency struct {
	// Name is a human-readable asset name.
	Name string `json:"name,omitempty"`

	// URL is an http(s):// or file:// URL. Exactly one of URL or Path is required.
	URL string `json:"url,omitempty"`

	// Path is a path relative to the configured asset base directory.
	Path string `json:"path,omitempty"`

	// SHA256 is the lowercase hex SHA-256 digest of the asset content. Required.
	SHA256 string `json:"sha256"`

	// SizeBytes is the expected size, when known.
	SizeBytes int64 `json:"size_bytes,omitempty"`

	// Required fails workload submission when the asset cannot be resolved.
	Required bool `json:"required,omitempty"`

	// ContentType is an optional MIME type hint.
	ContentType string `json:"content_type,omitempty"`
}

// Validate checks an input dependency for a usable source and digest.
func (d InputDependency) Validate() error {
	if d.URL == "" && d.Path == "" {
		return ErrInvalidField("input_dependency", "url or path is required")
	}
	if d.URL != "" && d.Path != "" {
		return ErrInvalidField("input_dependency", "url and path are mutually exclusive")
	}
	if err := ValidateSHA256(d.SHA256); err != nil {
		return err
	}
	if d.SizeBytes < 0 {
		return ErrInvalidField("size_bytes", "must not be negative")
	}
	return nil
}

// ResultExpectations describes expected task results.
type ResultExpectations struct {
	ExpectedTaskCount    int               `json:"expected_task_count,omitempty"`
	RequiredResultFields []string          `json:"required_result_fields,omitempty"`
	AggregationOutput    AggregationOutput `json:"aggregation_output,omitempty"`
}

// AggregationOutput describes the format of aggregated output.
type AggregationOutput struct {
	Type   string         `json:"type,omitempty"`
	Format string         `json:"format,omitempty"`
	Config map[string]any `json:"config,omitempty"`
}

// CompatibilityRequirements restricts worker eligibility.
type CompatibilityRequirements struct {
	RequiredTaskTypes    []string `json:"required_task_types,omitempty"`
	MinAPIVersion        int      `json:"min_api_version,omitempty"`
	RequiredCapabilities []string `json:"required_capabilities,omitempty"`
	RequiredOS           []string `json:"required_os,omitempty"`
	RequiredArch         []string `json:"required_arch,omitempty"`
}

// CheckpointPolicy controls checkpointing for a workload.
type CheckpointPolicy struct {
	Enabled            bool          `json:"enabled,omitempty"`
	Interval           time.Duration `json:"interval,omitempty"`
	MaxCheckpointBytes int64         `json:"max_checkpoint_bytes,omitempty"`
	Strategy           string        `json:"strategy,omitempty"`
}

// ExecutionConstraints limits where and how tasks run.
type ExecutionConstraints struct {
	MaxConcurrentTasks int       `json:"max_concurrent_tasks,omitempty"`
	AllowedWorkers     []string  `json:"allowed_workers,omitempty"`
	RequiredTags       []string  `json:"required_tags,omitempty"`
	Deadline           time.Time `json:"deadline,omitempty"`
}

// DiscoveredWorkload describes a workload found by adapter discovery.
type DiscoveredWorkload struct {
	WorkloadID        string               `json:"workload_id"`
	AdapterID         string               `json:"adapter_id"`
	WorkloadType      string               `json:"workload_type"`
	Description       string               `json:"description,omitempty"`
	EstimatedTasks    int                  `json:"estimated_tasks,omitempty"`
	EstimatedDuration time.Duration        `json:"estimated_duration,omitempty"`
	ResourceEstimate  ResourceRequirements `json:"resource_estimate,omitempty"`
	Configuration     map[string]any       `json:"configuration,omitempty"`
	Metadata          Metadata             `json:"metadata,omitempty"`
	DiscoveredAt      time.Time            `json:"discovered_at,omitempty"`
}

// TaskResultStatus is the terminal (or in-flight) status of a task result.
type TaskResultStatus string

const (
	TaskResultStatusPending   TaskResultStatus = "PENDING"
	TaskResultStatusRunning   TaskResultStatus = "RUNNING"
	TaskResultStatusCompleted TaskResultStatus = "COMPLETED"
	TaskResultStatusFailed    TaskResultStatus = "FAILED"
	TaskResultStatusCancelled TaskResultStatus = "CANCELLED"
)

// TaskResult is a task outcome returned to the adapter for aggregation.
type TaskResult struct {
	TaskID          string           `json:"task_id"`
	TaskType        string           `json:"task_type,omitempty"`
	Status          TaskResultStatus `json:"status"`
	Result          json.RawMessage  `json:"result,omitempty"`
	Error           string           `json:"error,omitempty"`
	WorkerID        string           `json:"worker_id,omitempty"`
	Attempt         int              `json:"attempt,omitempty"`
	ExecutionTimeMs int64            `json:"execution_time_ms,omitempty"`
	StartedAt       time.Time        `json:"started_at,omitempty"`
	CompletedAt     time.Time        `json:"completed_at,omitempty"`
}

// ApplicationResultStatus is the final status of an aggregated workload.
type ApplicationResultStatus string

const (
	ApplicationResultStatusCompleted ApplicationResultStatus = "COMPLETED"
	ApplicationResultStatusPartial   ApplicationResultStatus = "PARTIAL"
	ApplicationResultStatusFailed    ApplicationResultStatus = "FAILED"
	ApplicationResultStatusCancelled ApplicationResultStatus = "CANCELLED"
)

// ApplicationResult is the adapter-aggregated result of a workload.
type ApplicationResult struct {
	WorkloadID        string                  `json:"workload_id"`
	Status            ApplicationResultStatus `json:"status"`
	Results           []TaskResult            `json:"results,omitempty"`
	AggregatedOutput  json.RawMessage         `json:"aggregated_output,omitempty"`
	AggregationOutput AggregationOutput       `json:"aggregation_output,omitempty"`
	Error             string                  `json:"error,omitempty"`
	CompletedAt       time.Time               `json:"completed_at,omitempty"`
	Statistics        WorkloadStatistics      `json:"statistics,omitempty"`
}

// WorkloadStatistics summarizes workload execution.
type WorkloadStatistics struct {
	TotalTasks       int           `json:"total_tasks"`
	CompletedTasks   int           `json:"completed_tasks"`
	FailedTasks      int           `json:"failed_tasks"`
	RetriedTasks     int           `json:"retried_tasks,omitempty"`
	TotalDuration    time.Duration `json:"total_duration,omitempty"`
	TotalComputeTime time.Duration `json:"total_compute_time,omitempty"`
	DataTransferred  int64         `json:"data_transferred,omitempty"`
}

// Validate verifies the plan is internally consistent and safe to submit.
func (p *WorkloadPlan) Validate() error {
	if p.WorkloadID == "" {
		return ErrMissingField("workload_id")
	}
	if !isValidWorkloadID(p.WorkloadID) {
		return ErrInvalidField("workload_id", "must contain only letters, digits, '.', '_', ':', or '-'")
	}
	if p.AdapterID == "" {
		return ErrMissingField("adapter_id")
	}
	if p.WorkloadType == "" {
		return ErrMissingField("workload_type")
	}
	if len(p.Tasks) == 0 {
		return ErrInvalidField("tasks", "at least one task is required")
	}
	if p.ResultExpectations.ExpectedTaskCount < 0 {
		return ErrInvalidField("expected_task_count", "must not be negative")
	}

	seen := make(map[string]bool, len(p.Tasks))
	for i := range p.Tasks {
		task := &p.Tasks[i]
		if err := task.Validate(); err != nil {
			return fmt.Errorf("task %d: %w", i, err)
		}
		if seen[task.TaskID] {
			return ErrInvalidField("task_id", "duplicate task ID: "+task.TaskID)
		}
		seen[task.TaskID] = true
	}

	// Validate dependency references and reject cycles.
	for i := range p.Tasks {
		task := &p.Tasks[i]
		for _, dep := range task.Dependencies {
			if dep == task.TaskID {
				return ErrInvalidField("dependencies", "task "+task.TaskID+" depends on itself")
			}
			if !seen[dep] {
				return ErrInvalidField("dependencies", "task "+task.TaskID+" depends on unknown task "+dep)
			}
		}
	}
	if err := validateAcyclic(p.Tasks); err != nil {
		return err
	}

	for i, dep := range p.InputDependencies {
		if err := dep.Validate(); err != nil {
			return fmt.Errorf("input dependency %d: %w", i, err)
		}
	}
	return nil
}

// Validate checks a single task definition.
func (t *TaskDefinition) Validate() error {
	if t.TaskID == "" {
		return ErrMissingField("task_id")
	}
	if !isValidWorkloadID(t.TaskID) {
		return ErrInvalidField("task_id", "must contain only letters, digits, '.', '_', ':', or '-'")
	}
	if t.TaskType == "" {
		return ErrMissingField("task_type")
	}
	if err := t.ResourceNeeds.Validate(); err != nil {
		return err
	}
	if t.MaxRetries < 0 || t.RetryPolicy.MaxRetries < 0 {
		return ErrInvalidField("max_retries", "must not be negative")
	}
	if t.Timeout < 0 {
		return ErrInvalidField("timeout", "must not be negative")
	}
	if t.RetryPolicy.BackoffMultiplier < 0 {
		return ErrInvalidField("backoff_multiplier", "must not be negative")
	}
	return nil
}

// EffectiveMaxAttempts returns the total number of attempts to allow for a task.
func (t *TaskDefinition) EffectiveMaxAttempts(defaultRetries int) int {
	retries := t.MaxRetries
	if t.RetryPolicy.MaxRetries > retries {
		retries = t.RetryPolicy.MaxRetries
	}
	if retries == 0 {
		retries = defaultRetries
	}
	if retries < 0 {
		retries = 0
	}
	return retries + 1
}

// JobProgress is a scheduler-neutral snapshot used by the workload runtime.
type JobProgress struct {
	JobID          string    `json:"job_id"`
	Status         string    `json:"status"`
	TotalTasks     int       `json:"total_tasks"`
	CompletedTasks int       `json:"completed_tasks"`
	FailedTasks    int       `json:"failed_tasks"`
	LastError      string    `json:"last_error,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	CompletedAt    time.Time `json:"completed_at,omitempty"`
}

var workloadIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)

func isValidWorkloadID(s string) bool {
	return workloadIDPattern.MatchString(s)
}

// validateAcyclic performs a depth-first cycle check over task dependencies.
func validateAcyclic(tasks []TaskDefinition) error {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(tasks))
	byID := make(map[string]*TaskDefinition, len(tasks))
	for i := range tasks {
		byID[tasks[i].TaskID] = &tasks[i]
	}
	var visit func(id string) error
	visit = func(id string) error {
		switch state[id] {
		case visiting:
			return ErrInvalidField("dependencies", "dependency cycle includes task "+id)
		case visited:
			return nil
		}
		state[id] = visiting
		for _, dep := range byID[id].Dependencies {
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[id] = visited
		return nil
	}
	for id := range byID {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
