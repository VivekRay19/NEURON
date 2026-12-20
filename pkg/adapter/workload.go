package adapter

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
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
	Required          bool   `json:"required,omitempty"`
	MinVRAMMB         int64  `json:"min_vram_mb,omitempty"`
	PreferredVRAMMB   int64  `json:"preferred_vram_mb,omitempty"`
	ComputeCapability string `json:"compute_capability,omitempty"`
	CUDAVersion       string `json:"cuda_version,omitempty"`
	Vendor            string `json:"vendor,omitempty"`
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

	// OwnerID is the ID of the user who owns this workload (for Host submissions).
	OwnerID string `json:"owner_id,omitempty"`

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

	// OwnerID is the ID of the user who owns this job (for Host submissions).
	OwnerID string `json:"owner_id,omitempty"`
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
	CPUCores             float64          `json:"cpu_cores,omitempty"`
	MemoryBytes          int64            `json:"memory_bytes,omitempty"`
	DiskBytes            int64            `json:"disk_bytes,omitempty"`
	GPUCount             int              `json:"gpu_count,omitempty"`
	GPURequirements      *GPURequirements `json:"gpu_requirements,omitempty"`
	PreferredCPUCores    float64          `json:"preferred_cpu_cores,omitempty"`
	PreferredMemoryBytes int64            `json:"preferred_memory_bytes,omitempty"`
	PreferredDiskBytes   int64            `json:"preferred_disk_bytes,omitempty"`
	OS                   string           `json:"os,omitempty"`
	Arch                 string           `json:"arch,omitempty"`
	Tags                 []string         `json:"tags,omitempty"`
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

	// AssetID is the logical asset identifier (distinct from SHA256).
	AssetID string `json:"asset_id,omitempty"`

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

// =============================================================================
// Portable TaskSpec Types (M19+)
// Language-independent workload contract for multi-runtime execution
// =============================================================================

// PortableTaskSpec is the Go representation of the language-independent
// workload specification. It mirrors the protobuf PortableTaskSpec.
type PortableTaskSpec struct {
	// Workload identity
	WorkloadID        string `json:"workload_id"`
	WorkloadType      string `json:"workload_type"`
	WorkloadVersion   string `json:"workload_version,omitempty"`
	SpecSchemaVersion string `json:"spec_schema_version,omitempty"`

	// Application context (optional)
	ApplicationID      string `json:"application_id,omitempty"`
	ApplicationVersion string `json:"application_version,omitempty"`
	Description        string `json:"description,omitempty"`

	// Input/output contracts
	Input  *InputContract  `json:"input,omitempty"`
	Output *OutputContract `json:"output,omitempty"`

	// Execution requirements (hard constraints)
	ExecutionRequirements *ExecutionRequirements `json:"execution_requirements,omitempty"`

	// Runtime preferences (soft preferences)
	RuntimePreferences *RuntimePreferences `json:"runtime_preferences,omitempty"`

	// Resource requirements (extends existing ResourceRequirements)
	ResourceRequirements *PortableResourceRequirements `json:"resource_requirements,omitempty"`

	// Partitioning and decomposition
	Partitioning *PartitioningSpec `json:"partitioning,omitempty"`

	// Checkpoint and retry semantics
	CheckpointRetry *CheckpointRetrySpec `json:"checkpoint_retry,omitempty"`

	// Security and trust requirements
	Security *SecurityRequirements `json:"security,omitempty"`

	// Metadata and extensions
	Metadata Metadata `json:"metadata,omitempty"`
}

// InputContract defines the input requirements for a workload.
type InputContract struct {
	// Schema/type information for input validation
	Schema map[string]string `json:"schema,omitempty"`

	// Input payload (for small inputs) or artifact references (for large inputs)
	InlinePayload []byte          `json:"inline_payload,omitempty"`
	Artifacts     []InputArtifact `json:"artifacts,omitempty"`

	// Total input size metadata
	TotalSizeBytes int64 `json:"total_size_bytes,omitempty"`

	// Required input fields
	RequiredFields []string `json:"required_fields,omitempty"`
}

// InputArtifact references an input asset via the asset cache.
type InputArtifact struct {
	AssetID     string `json:"asset_id,omitempty"`
	Name        string `json:"name,omitempty"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// OutputContract defines the expected output of a workload.
type OutputContract struct {
	Schema             map[string]string `json:"schema,omitempty"`
	Format             string            `json:"format,omitempty"`
	Artifacts          []OutputArtifact  `json:"artifacts,omitempty"`
	RequiredFields     []string          `json:"required_fields,omitempty"`
	EstimatedSizeBytes int64             `json:"estimated_size_bytes,omitempty"`
}

// OutputArtifact describes an expected output artifact.
type OutputArtifact struct {
	Name               string `json:"name,omitempty"`
	Format             string `json:"format,omitempty"`
	SHA256             string `json:"sha256,omitempty"`
	EstimatedSizeBytes int64  `json:"estimated_size_bytes,omitempty"`
	Required           bool   `json:"required,omitempty"`
}

// ExecutionRequirements are hard constraints that must be satisfied for execution.
type ExecutionRequirements struct {
	RequiredCapabilities        []string              `json:"required_capabilities,omitempty"`
	SupportedOS                 []string              `json:"supported_os,omitempty"`
	SupportedArch               []string              `json:"supported_arch,omitempty"`
	MinCPUCores                 float64               `json:"min_cpu_cores,omitempty"`
	MinMemoryBytes              int64                 `json:"min_memory_bytes,omitempty"`
	GPU                         *GPURequirements      `json:"gpu,omitempty"`
	RuntimeDependencies         []RuntimeDependency   `json:"runtime_dependencies,omitempty"`
	RequiredHardwareFeatures    []string              `json:"required_hardware_features,omitempty"`
	RequiredApplicationVersions []string              `json:"required_application_versions,omitempty"`
	RequiredRuntimeID           string                `json:"required_runtime_id,omitempty"`
	LibraryDependencies         []LibraryDependency   `json:"library_dependencies,omitempty"`
	Security                    *SecurityRequirements `json:"security,omitempty"`
}

// RuntimeDependency describes a required runtime or external dependency.
type RuntimeDependency struct {
	Name       string `json:"name,omitempty"`
	MinVersion string `json:"min_version,omitempty"`
	MaxVersion string `json:"max_version,omitempty"`
	Required   bool   `json:"required,omitempty"`
}

// LibraryDependency describes a required library or package.
type LibraryDependency struct {
	Name           string `json:"name,omitempty"`
	MinVersion     string `json:"min_version,omitempty"`
	MaxVersion     string `json:"max_version,omitempty"`
	PackageManager string `json:"package_manager,omitempty"`
	Required       bool   `json:"required,omitempty"`
}

// RuntimePreferences are soft preferences that influence scheduling but don't block execution.
type RuntimePreferences struct {
	PreferredLanguages    []string `json:"preferred_languages,omitempty"`
	PreferredRuntimeIDs   []string `json:"preferred_runtime_ids,omitempty"`
	PreferredWorkerIDs    []string `json:"preferred_worker_ids,omitempty"`
	PreferredLocation     string   `json:"preferred_location,omitempty"`
	PerformancePreference float64  `json:"performance_preference,omitempty"`
	PreferLocal           bool     `json:"prefer_local,omitempty"`
	MaxTransferBytes      int64    `json:"max_transfer_bytes,omitempty"`
	CostSensitivity       float64  `json:"cost_sensitivity,omitempty"`
}

// PortableResourceRequirements extends ResourceRequirements with portable fields.
type PortableResourceRequirements struct {
	// Embed the existing ResourceRequirements
	ResourceRequirements `json:",inline"`

	// Hard minimum requirements (can override embedded)
	MinCPUCores    float64 `json:"min_cpu_cores,omitempty"`
	MinMemoryBytes int64   `json:"min_memory_bytes,omitempty"`
	MinDiskBytes   int64   `json:"min_disk_bytes,omitempty"`
	MinGPUCount    int     `json:"min_gpu_count,omitempty"`

	// GPU requirements (detailed)
	GPU *GPURequirements `json:"gpu,omitempty"`

	// Preferred resources (for optimal scheduling)
	PreferredCPUCores    float64 `json:"preferred_cpu_cores,omitempty"`
	PreferredMemoryBytes int64   `json:"preferred_memory_bytes,omitempty"`
	PreferredDiskBytes   int64   `json:"preferred_disk_bytes,omitempty"`

	// OS and architecture preferences
	OS   string `json:"os,omitempty"`
	Arch string `json:"arch,omitempty"`

	// Tags for specialized resource matching
	Tags []string `json:"tags,omitempty"`

	// Expected execution duration (for scheduling)
	EstimatedDurationMs int64 `json:"estimated_duration_ms,omitempty"`

	// Data transfer requirements
	DataTransferBytes int64 `json:"data_transfer_bytes,omitempty"`
}

// PartitioningSpec describes whether and how a workload can be partitioned.
// Uses PartitioningScheme from compatibility.go
type PartitioningSpec struct {
	Scheme                  PartitioningScheme `json:"scheme,omitempty"`
	SupportsPartitioning    bool               `json:"supports_partitioning,omitempty"`
	EstimatedPartitionCount int32              `json:"estimated_partition_count,omitempty"`
	PartitionSizeBytes      int64              `json:"partition_size_bytes,omitempty"`
	OverheadPct             float64            `json:"overhead_pct,omitempty"`
	IndependentPartitions   bool               `json:"independent_partitions,omitempty"`
	RequiresShuffle         bool               `json:"requires_shuffle,omitempty"`
	Metadata                Metadata           `json:"metadata,omitempty"`
}

// CheckpointRetrySpec describes checkpoint and retry semantics.
type CheckpointRetrySpec struct {
	Checkpointable       bool                 `json:"checkpointable,omitempty"`
	CheckpointFormat     string               `json:"checkpoint_format,omitempty"`
	MaxCheckpointBytes   int64                `json:"max_checkpoint_bytes,omitempty"`
	Cancellation         CancellationBehavior `json:"cancellation,omitempty"`
	Idempotency          IdempotencyLevel     `json:"idempotency,omitempty"`
	Retryable            bool                 `json:"retryable,omitempty"`
	MaxRetries           int32                `json:"max_retries,omitempty"`
	Reassignment         ReassignmentSafety   `json:"reassignment,omitempty"`
	CheckpointIntervalMs int64                `json:"checkpoint_interval_ms,omitempty"`
}

type CancellationBehavior string

const (
	CancellationBehaviorUnspecified  CancellationBehavior = "unspecified"
	CancellationBehaviorSafe         CancellationBehavior = "safe"
	CancellationBehaviorAtCheckpoint CancellationBehavior = "at_checkpoint"
	CancellationBehaviorUnsafe       CancellationBehavior = "unsafe"
)

type IdempotencyLevel string

const (
	IdempotencyLevelUnspecified         IdempotencyLevel = "unspecified"
	IdempotencyLevelIdempotent          IdempotencyLevel = "idempotent"
	IdempotencyLevelIdempotentWithDedup IdempotencyLevel = "idempotent_with_dedup"
	IdempotencyLevelNonIdempotent       IdempotencyLevel = "non_idempotent"
)

type ReassignmentSafety string

const (
	ReassignmentSafetyUnspecified        ReassignmentSafety = "unspecified"
	ReassignmentSafetySafe               ReassignmentSafety = "safe"
	ReassignmentSafetySafeWithCheckpoint ReassignmentSafety = "safe_with_checkpoint"
	ReassignmentSafetyUnsafe             ReassignmentSafety = "unsafe"
)

// SecurityRequirements describes execution security constraints.
// Uses TrustLevel and IsolationLevel from compatibility.go
type SecurityRequirements struct {
	RequiredTrust              TrustLevel     `json:"required_trust,omitempty"`
	RequiredAdapterTrust       TrustLevel     `json:"required_adapter_trust,omitempty"`
	Isolation                  IsolationLevel `json:"isolation,omitempty"`
	RequiredPermissions        []string       `json:"required_permissions,omitempty"`
	MaxCPUTimeMs               int64          `json:"max_cpu_time_ms,omitempty"`
	MaxMemoryBytes             int64          `json:"max_memory_bytes,omitempty"`
	MaxDiskBytes               int64          `json:"max_disk_bytes,omitempty"`
	ValidateInputs             bool           `json:"validate_inputs,omitempty"`
	AllowedNetworkDestinations []string       `json:"allowed_network_destinations,omitempty"`
}

// =============================================================================
// Portable Workload Plan (M19+)
// =============================================================================

// PortableWorkloadPlan extends the adapter WorkloadPlan with portable specifications.
type PortableWorkloadPlan struct {
	// Base workload plan fields
	WorkloadID     string `json:"workload_id"`
	AdapterID      string `json:"adapter_id"`
	AdapterVersion string `json:"adapter_version,omitempty"`
	WorkloadType   string `json:"workload_type"`

	JobConfig                 JobConfig                 `json:"job_config"`
	Tasks                     []PortableTaskSpec        `json:"tasks"`
	InputDependencies         []InputDependency         `json:"input_dependencies,omitempty"`
	ResultExpectations        ResultExpectations        `json:"result_expectations,omitempty"`
	AggregationStrategy       string                    `json:"aggregation_strategy,omitempty"`
	CompatibilityRequirements CompatibilityRequirements `json:"compatibility_requirements,omitempty"`
	CheckpointPolicy          CheckpointPolicy          `json:"checkpoint_policy,omitempty"`
	ExecutionConstraints      ExecutionConstraints      `json:"execution_constraints,omitempty"`
	Metadata                  Metadata                  `json:"metadata,omitempty"`
	CreatedAt                 time.Time                 `json:"created_at,omitempty"`

	// Runtime-agnostic execution hints
	ExecutionHints *ExecutionHints `json:"execution_hints,omitempty"`
}

// ExecutionHints provides scheduler hints without dictating execution.
type ExecutionHints struct {
	PreferredRuntimePerTask    map[string]string `json:"preferred_runtime_per_task,omitempty"`
	AllowAnyCompatibleRuntime  bool              `json:"allow_any_compatible_runtime,omitempty"`
	MinCompatibilityConfidence float64           `json:"min_compatibility_confidence,omitempty"`
}

// =============================================================================
// Validation Result (M19+)
// Uses ValidationError and ValidationSeverity from manifest.go and compatibility.go
// =============================================================================

// ValidationResult is the result of validating a PortableTaskSpec.
type ValidationResult struct {
	Valid    bool                        `json:"valid"`
	Errors   []PortableValidationError   `json:"errors,omitempty"`
	Warnings []PortableValidationWarning `json:"warnings,omitempty"`
	Summary  ValidationSummary           `json:"summary,omitempty"`
}

// PortableValidationError is a validation error for portable workloads.
// Uses a different name to avoid conflict with manifest.ValidationError.
type PortableValidationError struct {
	Field    string                     `json:"field"`
	Code     string                     `json:"code"`
	Message  string                     `json:"message"`
	Severity PortableValidationSeverity `json:"severity"`
}

type PortableValidationWarning struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ValidationSummary struct {
	RequiredFieldsChecked      int32 `json:"required_fields_checked"`
	OptionalFieldsPresent      int32 `json:"optional_fields_present"`
	HasHardRequirements        bool  `json:"has_hard_requirements"`
	HasSoftPreferences         bool  `json:"has_soft_preferences"`
	CompatibleRuntimesExist    bool  `json:"compatible_runtimes_exist"`
	EstimatedCompatibleWorkers int32 `json:"estimated_compatible_workers"`
}

type PortableValidationSeverity string

const (
	PortableValidationSeverityError   PortableValidationSeverity = "error"
	PortableValidationSeverityWarning PortableValidationSeverity = "warning"
	PortableValidationSeverityInfo    PortableValidationSeverity = "info"
)

// =============================================================================
// Conversion Functions: Portable <-> Existing Go Types
// =============================================================================

// ToPortableTaskSpec converts an existing TaskDefinition to a PortableTaskSpec.
// This preserves all existing information while adding portable structure.
func ToPortableTaskSpec(task *TaskDefinition) *PortableTaskSpec {
	if task == nil {
		return nil
	}

	spec := &PortableTaskSpec{
		WorkloadID:           task.TaskID,
		WorkloadType:         task.TaskType,
		WorkloadVersion:      "1.0",
		SpecSchemaVersion:    "1.0",
		Description:          fmt.Sprintf("Task %s from workload plan", task.TaskID),
		ResourceRequirements: toPortableResourceRequirements(&task.ResourceNeeds),
		Partitioning: &PartitioningSpec{
			Scheme:                PartitioningNone,
			SupportsPartitioning:  false,
			IndependentPartitions: true,
		},
		CheckpointRetry: &CheckpointRetrySpec{
			Checkpointable: task.Checkpointable,
			Retryable:      task.MaxRetries > 0 || task.RetryPolicy.MaxRetries > 0,
			MaxRetries:     int32(task.EffectiveMaxAttempts(3) - 1),
		},
		Metadata: task.Metadata,
	}

	return spec
}

// ToPortableResourceRequirements converts adapter.ResourceRequirements to portable format.
func toPortableResourceRequirements(r *ResourceRequirements) *PortableResourceRequirements {
	if r == nil {
		return nil
	}
	return &PortableResourceRequirements{
		ResourceRequirements: *r,
		MinCPUCores:          r.CPUCores,
		MinMemoryBytes:       r.MemoryBytes,
		MinDiskBytes:         r.DiskBytes,
		MinGPUCount:          r.GPUCount,
		GPU:                  r.GPURequirements,
		PreferredCPUCores:    r.PreferredCPUCores,
		PreferredMemoryBytes: r.PreferredMemoryBytes,
		PreferredDiskBytes:   r.PreferredDiskBytes,
		OS:                   r.OS,
		Arch:                 r.Arch,
		Tags:                 r.Tags,
	}
}

// =============================================================================
// Protobuf Conversion Functions
// =============================================================================

// ToProto converts a PortableTaskSpec to its protobuf representation.
func (pts *PortableTaskSpec) ToProto() *v1.PortableTaskSpec {
	if pts == nil {
		return nil
	}

	proto := &v1.PortableTaskSpec{
		WorkloadId:         pts.WorkloadID,
		WorkloadType:       pts.WorkloadType,
		WorkloadVersion:    pts.WorkloadVersion,
		SpecSchemaVersion:  pts.SpecSchemaVersion,
		ApplicationId:      pts.ApplicationID,
		ApplicationVersion: pts.ApplicationVersion,
		Description:        pts.Description,
	}

	if pts.Input != nil {
		proto.Input = &v1.InputContract{
			Schema:         pts.Input.Schema,
			InlinePayload:  pts.Input.InlinePayload,
			TotalSizeBytes: pts.Input.TotalSizeBytes,
			RequiredFields: pts.Input.RequiredFields,
		}
		for _, a := range pts.Input.Artifacts {
			proto.Input.Artifacts = append(proto.Input.Artifacts, &v1.InputArtifact{
				AssetId:     a.AssetID,
				Name:        a.Name,
				Sha256:      a.SHA256,
				SizeBytes:   a.SizeBytes,
				ContentType: a.ContentType,
				Required:    a.Required,
			})
		}
	}

	if pts.Output != nil {
		proto.Output = &v1.OutputContract{
			Schema:             pts.Output.Schema,
			Format:             pts.Output.Format,
			RequiredFields:     pts.Output.RequiredFields,
			EstimatedSizeBytes: pts.Output.EstimatedSizeBytes,
		}
		for _, a := range pts.Output.Artifacts {
			proto.Output.Artifacts = append(proto.Output.Artifacts, &v1.OutputArtifact{
				Name:               a.Name,
				Format:             a.Format,
				Sha256:             a.SHA256,
				EstimatedSizeBytes: a.EstimatedSizeBytes,
				Required:           a.Required,
			})
		}
	}

	if pts.ExecutionRequirements != nil {
		proto.ExecutionRequirements = &v1.ExecutionRequirements{
			RequiredCapabilities:        pts.ExecutionRequirements.RequiredCapabilities,
			SupportedOs:                 pts.ExecutionRequirements.SupportedOS,
			SupportedArch:               pts.ExecutionRequirements.SupportedArch,
			MinCpuCores:                 pts.ExecutionRequirements.MinCPUCores,
			MinMemoryBytes:              pts.ExecutionRequirements.MinMemoryBytes,
			RuntimeDependencies:         toProtoRuntimeDependencies(pts.ExecutionRequirements.RuntimeDependencies),
			RequiredHardwareFeatures:    pts.ExecutionRequirements.RequiredHardwareFeatures,
			RequiredApplicationVersions: pts.ExecutionRequirements.RequiredApplicationVersions,
			RequiredRuntimeId:           pts.ExecutionRequirements.RequiredRuntimeID,
			LibraryDependencies:         toProtoLibraryDependencies(pts.ExecutionRequirements.LibraryDependencies),
		}
		if pts.ExecutionRequirements.GPU != nil {
			proto.ExecutionRequirements.Gpu = &v1.GPURequirements{
				Required:          pts.ExecutionRequirements.GPU.Required,
				MinVramMb:         pts.ExecutionRequirements.GPU.MinVRAMMB,
				PreferredVramMb:   pts.ExecutionRequirements.GPU.PreferredVRAMMB,
				ComputeCapability: pts.ExecutionRequirements.GPU.ComputeCapability,
				CudaVersion:       pts.ExecutionRequirements.GPU.CUDAVersion,
				Vendor:            pts.ExecutionRequirements.GPU.Vendor,
			}
		}
		if pts.ExecutionRequirements.Security != nil {
			proto.ExecutionRequirements.Security = pts.ExecutionRequirements.Security.ToProto()
		}
	}

	if pts.RuntimePreferences != nil {
		proto.RuntimePreferences = &v1.RuntimePreferences{
			PreferredLanguages:    pts.RuntimePreferences.PreferredLanguages,
			PreferredRuntimeIds:   pts.RuntimePreferences.PreferredRuntimeIDs,
			PreferredWorkerIds:    pts.RuntimePreferences.PreferredWorkerIDs,
			PreferredLocation:     pts.RuntimePreferences.PreferredLocation,
			PerformancePreference: pts.RuntimePreferences.PerformancePreference,
			PreferLocal:           pts.RuntimePreferences.PreferLocal,
			MaxTransferBytes:      pts.RuntimePreferences.MaxTransferBytes,
			CostSensitivity:       pts.RuntimePreferences.CostSensitivity,
		}
	}

	if pts.ResourceRequirements != nil {
		proto.ResourceRequirements = pts.ResourceRequirements.ToProto()
	}

	if pts.Partitioning != nil {
		proto.Partitioning = &v1.PartitioningSpec{
			Scheme:                  toProtoPartitioningScheme(pts.Partitioning.Scheme),
			SupportsPartitioning:    pts.Partitioning.SupportsPartitioning,
			EstimatedPartitionCount: pts.Partitioning.EstimatedPartitionCount,
			PartitionSizeBytes:      pts.Partitioning.PartitionSizeBytes,
			OverheadPct:             pts.Partitioning.OverheadPct,
			IndependentPartitions:   pts.Partitioning.IndependentPartitions,
			RequiresShuffle:         pts.Partitioning.RequiresShuffle,
			Metadata:                pts.Partitioning.Metadata,
		}
	}

	if pts.CheckpointRetry != nil {
		proto.CheckpointRetry = &v1.CheckpointRetrySpec{
			Checkpointable:       pts.CheckpointRetry.Checkpointable,
			CheckpointFormat:     pts.CheckpointRetry.CheckpointFormat,
			MaxCheckpointBytes:   pts.CheckpointRetry.MaxCheckpointBytes,
			Cancellation:         toProtoCancellationBehavior(pts.CheckpointRetry.Cancellation),
			Idempotency:          toProtoIdempotencyLevel(pts.CheckpointRetry.Idempotency),
			Retryable:            pts.CheckpointRetry.Retryable,
			MaxRetries:           pts.CheckpointRetry.MaxRetries,
			Reassignment:         toProtoReassignmentSafety(pts.CheckpointRetry.Reassignment),
			CheckpointIntervalMs: pts.CheckpointRetry.CheckpointIntervalMs,
		}
	}

	if pts.Security != nil {
		proto.Security = pts.Security.ToProto()
	}

	if len(pts.Metadata) > 0 {
		proto.Metadata = &v1.Metadata{Annotations: pts.Metadata}
	}

	return proto
}

// ToProto converts PortableResourceRequirements to protobuf.
func (r *PortableResourceRequirements) ToProto() *v1.ResourceRequirements {
	if r == nil {
		return nil
	}
	proto := &v1.ResourceRequirements{
		MinCpuCores:          r.MinCPUCores,
		MinMemoryBytes:       r.MinMemoryBytes,
		MinDiskBytes:         r.MinDiskBytes,
		MinGpuCount:          int32(r.MinGPUCount),
		PreferredCpuCores:    r.PreferredCPUCores,
		PreferredMemoryBytes: r.PreferredMemoryBytes,
		PreferredDiskBytes:   r.PreferredDiskBytes,
		Os:                   r.OS,
		Arch:                 r.Arch,
		Tags:                 r.Tags,
		EstimatedDurationMs:  r.EstimatedDurationMs,
		DataTransferBytes:    r.DataTransferBytes,
	}
	if r.GPU != nil {
		proto.Gpu = &v1.GPURequirements{
			Required:          r.GPU.Required,
			MinVramMb:         r.GPU.MinVRAMMB,
			PreferredVramMb:   r.GPU.PreferredVRAMMB,
			ComputeCapability: r.GPU.ComputeCapability,
			CudaVersion:       r.GPU.CUDAVersion,
			Vendor:            r.GPU.Vendor,
		}
	}
	// Also include embedded ResourceRequirements fields
	proto.MinCpuCores = r.CPUCores
	proto.MinMemoryBytes = r.MemoryBytes
	proto.MinDiskBytes = r.DiskBytes
	proto.MinGpuCount = int32(r.GPUCount)
	proto.PreferredCpuCores = r.PreferredCPUCores
	proto.PreferredMemoryBytes = r.PreferredMemoryBytes
	proto.PreferredDiskBytes = r.PreferredDiskBytes
	if r.GPURequirements != nil {
		proto.Gpu = &v1.GPURequirements{
			Required:          r.GPURequirements.Required,
			MinVramMb:         r.GPURequirements.MinVRAMMB,
			PreferredVramMb:   r.GPURequirements.PreferredVRAMMB,
			ComputeCapability: r.GPURequirements.ComputeCapability,
			CudaVersion:       r.GPURequirements.CUDAVersion,
			Vendor:            r.GPURequirements.Vendor,
		}
	}
	return proto
}

// ToProto converts SecurityRequirements to protobuf.
func (s *SecurityRequirements) ToProto() *v1.SecurityRequirements {
	if s == nil {
		return nil
	}
	return &v1.SecurityRequirements{
		RequiredTrust:              toProtoTrustLevel(s.RequiredTrust),
		RequiredAdapterTrust:       toProtoTrustLevel(s.RequiredAdapterTrust),
		Isolation:                  toProtoIsolationLevel(s.Isolation),
		RequiredPermissions:        s.RequiredPermissions,
		MaxCpuTimeMs:               s.MaxCPUTimeMs,
		MaxMemoryBytes:             s.MaxMemoryBytes,
		MaxDiskBytes:               s.MaxDiskBytes,
		ValidateInputs:             s.ValidateInputs,
		AllowedNetworkDestinations: s.AllowedNetworkDestinations,
	}
}

// =============================================================================
// Enum Conversion Functions
// =============================================================================

// toProtoPartitioningScheme converts Go PartitioningScheme to protobuf.
func toProtoPartitioningScheme(scheme PartitioningScheme) v1.PartitioningScheme {
	switch scheme {
	case PartitioningByFile:
		return v1.PartitioningScheme_PARTITIONING_BY_FILE
	case PartitioningByChunk:
		return v1.PartitioningScheme_PARTITIONING_BY_CHUNK
	case PartitioningByRow:
		return v1.PartitioningScheme_PARTITIONING_BY_ROW
	case PartitioningByTile:
		return v1.PartitioningScheme_PARTITIONING_BY_TILE
	case PartitioningByFrame:
		return v1.PartitioningScheme_PARTITIONING_BY_FRAME
	case PartitioningBySample:
		return v1.PartitioningScheme_PARTITIONING_BY_SAMPLE
	case PartitioningCustom:
		return v1.PartitioningScheme_PARTITIONING_CUSTOM
	case PartitioningNone:
		return v1.PartitioningScheme_PARTITIONING_NONE
	default:
		return v1.PartitioningScheme_PARTITIONING_SCHEME_UNSPECIFIED
	}
}

// toProtoCancellationBehavior converts Go CancellationBehavior to protobuf.
func toProtoCancellationBehavior(c CancellationBehavior) v1.CancellationBehavior {
	switch c {
	case CancellationBehaviorSafe:
		return v1.CancellationBehavior_CANCELLATION_SAFE
	case CancellationBehaviorAtCheckpoint:
		return v1.CancellationBehavior_CANCELLATION_AT_CHECKPOINT
	case CancellationBehaviorUnsafe:
		return v1.CancellationBehavior_CANCELLATION_UNSAFE
	default:
		return v1.CancellationBehavior_CANCELLATION_BEHAVIOR_UNSPECIFIED
	}
}

// toProtoIdempotencyLevel converts Go IdempotencyLevel to protobuf.
func toProtoIdempotencyLevel(i IdempotencyLevel) v1.IdempotencyLevel {
	switch i {
	case IdempotencyLevelIdempotent:
		return v1.IdempotencyLevel_IDEMPOTENT
	case IdempotencyLevelIdempotentWithDedup:
		return v1.IdempotencyLevel_IDEMPOTENT_WITH_DEDUP
	case IdempotencyLevelNonIdempotent:
		return v1.IdempotencyLevel_NON_IDEMPOTENT
	default:
		return v1.IdempotencyLevel_IDEMPOTENCY_UNSPECIFIED
	}
}

// toProtoReassignmentSafety converts Go ReassignmentSafety to protobuf.
func toProtoReassignmentSafety(r ReassignmentSafety) v1.ReassignmentSafety {
	switch r {
	case ReassignmentSafetySafe:
		return v1.ReassignmentSafety_SAFE_TO_REASSIGN
	case ReassignmentSafetySafeWithCheckpoint:
		return v1.ReassignmentSafety_SAFE_WITH_CHECKPOINT
	case ReassignmentSafetyUnsafe:
		return v1.ReassignmentSafety_UNSAFE_TO_REASSIGN
	default:
		return v1.ReassignmentSafety_REASSIGNMENT_SAFETY_UNSPECIFIED
	}
}

// toProtoTrustLevel converts Go TrustLevel to protobuf.
func toProtoTrustLevel(t TrustLevel) v1.TrustLevel {
	switch t {
	case TrustLevelTrusted:
		return v1.TrustLevel_TRUST_LEVEL_TRUSTED
	case TrustLevelSystem:
		return v1.TrustLevel_TRUST_LEVEL_SYSTEM
	case TrustLevelUntrusted:
		return v1.TrustLevel_TRUST_LEVEL_UNTRUSTED
	default:
		return v1.TrustLevel_TRUST_LEVEL_UNSPECIFIED
	}
}

// toProtoIsolationLevel converts Go IsolationLevel to protobuf.
func toProtoIsolationLevel(i IsolationLevel) v1.IsolationLevel {
	switch i {
	case IsolationProcess:
		return v1.IsolationLevel_ISOLATION_PROCESS
	case IsolationContainer:
		return v1.IsolationLevel_ISOLATION_CONTAINER
	case IsolationVM:
		return v1.IsolationLevel_ISOLATION_VM
	case IsolationHardware:
		return v1.IsolationLevel_ISOLATION_HARDWARE
	case IsolationNone:
		return v1.IsolationLevel_ISOLATION_NONE
	default:
		return v1.IsolationLevel_ISOLATION_LEVEL_UNSPECIFIED
	}
}

// toProtoRuntimeDependencies converts []RuntimeDependency to protobuf.
func toProtoRuntimeDependencies(deps []RuntimeDependency) []*v1.RuntimeDependency {
	if deps == nil {
		return nil
	}
	result := make([]*v1.RuntimeDependency, len(deps))
	for i, d := range deps {
		result[i] = &v1.RuntimeDependency{
			Name:       d.Name,
			MinVersion: d.MinVersion,
			MaxVersion: d.MaxVersion,
			Required:   d.Required,
		}
	}
	return result
}

// toProtoLibraryDependencies converts []LibraryDependency to protobuf.
func toProtoLibraryDependencies(deps []LibraryDependency) []*v1.LibraryDependency {
	if deps == nil {
		return nil
	}
	result := make([]*v1.LibraryDependency, len(deps))
	for i, d := range deps {
		result[i] = &v1.LibraryDependency{
			Name:           d.Name,
			MinVersion:     d.MinVersion,
			MaxVersion:     d.MaxVersion,
			PackageManager: d.PackageManager,
			Required:       d.Required,
		}
	}
	return result
}

// ToProto converts JobConfig to protobuf.
func (jc *JobConfig) ToProto() *v1.JobConfig {
	if jc == nil {
		return nil
	}
	config := make(map[string]string, len(jc.Config))
	for k, v := range jc.Config {
		config[k] = fmt.Sprintf("%v", v)
	}
	return &v1.JobConfig{
		JobType:       jc.JobType,
		Priority:      int32(jc.Priority),
		ShareWeight:   int32(jc.ShareWeight),
		TaskBatchSize: int32(jc.TaskBatchSize),
		Config:        config,
	}
}

// ToProto converts InputDependency to protobuf.
func (id *InputDependency) ToProto() *v1.InputDependency {
	if id == nil {
		return nil
	}
	return &v1.InputDependency{
		Name:        id.Name,
		Url:         id.URL,
		Path:        id.Path,
		Sha256:      id.SHA256,
		SizeBytes:   id.SizeBytes,
		Required:    id.Required,
		ContentType: id.ContentType,
	}
}

// ToProto converts ResultExpectations to protobuf.
func (re *ResultExpectations) ToProto() *v1.ResultExpectations {
	if re == nil {
		return nil
	}
	return &v1.ResultExpectations{
		ExpectedTaskCount:    int32(re.ExpectedTaskCount),
		RequiredResultFields: re.RequiredResultFields,
		AggregationOutput:    re.AggregationOutput.ToProto(),
	}
}

// ToProto converts AggregationOutput to protobuf.
func (ao *AggregationOutput) ToProto() *v1.AggregationOutput {
	if ao == nil {
		return nil
	}
	config := make(map[string]string, len(ao.Config))
	for k, v := range ao.Config {
		config[k] = fmt.Sprintf("%v", v)
	}
	return &v1.AggregationOutput{
		Type:   ao.Type,
		Format: ao.Format,
		Config: config,
	}
}

// ToProto converts CompatibilityRequirements to protobuf.
func (cr *CompatibilityRequirements) ToProto() *v1.CompatibilityRequirements {
	if cr == nil {
		return nil
	}
	return &v1.CompatibilityRequirements{
		RequiredTaskTypes:    cr.RequiredTaskTypes,
		MinApiVersion:        int32(cr.MinAPIVersion),
		RequiredCapabilities: cr.RequiredCapabilities,
		RequiredOs:           cr.RequiredOS,
		RequiredArch:         cr.RequiredArch,
	}
}

// ToProto converts CheckpointPolicy to protobuf.
func (cp *CheckpointPolicy) ToProto() *v1.CheckpointPolicy {
	if cp == nil {
		return nil
	}
	return &v1.CheckpointPolicy{
		Enabled:            cp.Enabled,
		Interval:           cp.Interval.Nanoseconds(),
		MaxCheckpointBytes: cp.MaxCheckpointBytes,
		Strategy:           cp.Strategy,
	}
}

// ToProto converts ExecutionConstraints to protobuf.
func (ec *ExecutionConstraints) ToProto() *v1.ExecutionConstraints {
	if ec == nil {
		return nil
	}
	return &v1.ExecutionConstraints{
		MaxConcurrentTasks: int32(ec.MaxConcurrentTasks),
		AllowedWorkers:     ec.AllowedWorkers,
		RequiredTags:       ec.RequiredTags,
		Deadline:           timestamppb.New(ec.Deadline),
	}
}

// FromProtoPortableTaskSpec creates a PortableTaskSpec from protobuf.
func FromProtoPortableTaskSpec(proto *v1.PortableTaskSpec) *PortableTaskSpec {
	if proto == nil {
		return nil
	}

	spec := &PortableTaskSpec{
		WorkloadID:         proto.WorkloadId,
		WorkloadType:       proto.WorkloadType,
		WorkloadVersion:    proto.WorkloadVersion,
		SpecSchemaVersion:  proto.SpecSchemaVersion,
		ApplicationID:      proto.ApplicationId,
		ApplicationVersion: proto.ApplicationVersion,
		Description:        proto.Description,
		Metadata:           Metadata(proto.Metadata.Annotations),
	}

	if proto.Input != nil {
		spec.Input = &InputContract{
			Schema:         proto.Input.Schema,
			InlinePayload:  proto.Input.InlinePayload,
			TotalSizeBytes: proto.Input.TotalSizeBytes,
			RequiredFields: proto.Input.RequiredFields,
		}
		for _, a := range proto.Input.Artifacts {
			spec.Input.Artifacts = append(spec.Input.Artifacts, InputArtifact{
				AssetID:     a.AssetId,
				Name:        a.Name,
				SHA256:      a.Sha256,
				SizeBytes:   a.SizeBytes,
				ContentType: a.ContentType,
				Required:    a.Required,
			})
		}
	}

	if proto.Output != nil {
		spec.Output = &OutputContract{
			Schema:             proto.Output.Schema,
			Format:             proto.Output.Format,
			RequiredFields:     proto.Output.RequiredFields,
			EstimatedSizeBytes: proto.Output.EstimatedSizeBytes,
		}
		for _, a := range proto.Output.Artifacts {
			spec.Output.Artifacts = append(spec.Output.Artifacts, OutputArtifact{
				Name:               a.Name,
				Format:             a.Format,
				SHA256:             a.Sha256,
				EstimatedSizeBytes: a.EstimatedSizeBytes,
				Required:           a.Required,
			})
		}
	}

	if proto.ExecutionRequirements != nil {
		spec.ExecutionRequirements = &ExecutionRequirements{
			RequiredCapabilities:        proto.ExecutionRequirements.RequiredCapabilities,
			SupportedOS:                 proto.ExecutionRequirements.SupportedOs,
			SupportedArch:               proto.ExecutionRequirements.SupportedArch,
			MinCPUCores:                 proto.ExecutionRequirements.MinCpuCores,
			MinMemoryBytes:              proto.ExecutionRequirements.MinMemoryBytes,
			RuntimeDependencies:         fromProtoRuntimeDependencies(proto.ExecutionRequirements.RuntimeDependencies),
			RequiredHardwareFeatures:    proto.ExecutionRequirements.RequiredHardwareFeatures,
			RequiredApplicationVersions: proto.ExecutionRequirements.RequiredApplicationVersions,
			RequiredRuntimeID:           proto.ExecutionRequirements.RequiredRuntimeId,
			LibraryDependencies:         fromProtoLibraryDependencies(proto.ExecutionRequirements.LibraryDependencies),
		}
		if proto.ExecutionRequirements.Gpu != nil {
			spec.ExecutionRequirements.GPU = &GPURequirements{
				Required:          proto.ExecutionRequirements.Gpu.Required,
				MinVRAMMB:         proto.ExecutionRequirements.Gpu.MinVramMb,
				PreferredVRAMMB:   proto.ExecutionRequirements.Gpu.PreferredVramMb,
				ComputeCapability: proto.ExecutionRequirements.Gpu.ComputeCapability,
				CUDAVersion:       proto.ExecutionRequirements.Gpu.CudaVersion,
				Vendor:            proto.ExecutionRequirements.Gpu.Vendor,
			}
		}
		if proto.ExecutionRequirements.Security != nil {
			spec.ExecutionRequirements.Security = FromProtoSecurityRequirements(proto.ExecutionRequirements.Security)
		}
	}

	if proto.RuntimePreferences != nil {
		spec.RuntimePreferences = &RuntimePreferences{
			PreferredLanguages:    proto.RuntimePreferences.PreferredLanguages,
			PreferredRuntimeIDs:   proto.RuntimePreferences.PreferredRuntimeIds,
			PreferredWorkerIDs:    proto.RuntimePreferences.PreferredWorkerIds,
			PreferredLocation:     proto.RuntimePreferences.PreferredLocation,
			PerformancePreference: proto.RuntimePreferences.PerformancePreference,
			PreferLocal:           proto.RuntimePreferences.PreferLocal,
			MaxTransferBytes:      proto.RuntimePreferences.MaxTransferBytes,
			CostSensitivity:       proto.RuntimePreferences.CostSensitivity,
		}
	}

	if proto.ResourceRequirements != nil {
		spec.ResourceRequirements = FromProtoPortableResourceRequirements(proto.ResourceRequirements)
	}

	if proto.Partitioning != nil {
		spec.Partitioning = &PartitioningSpec{
			Scheme:                  PartitioningScheme(proto.Partitioning.Scheme),
			SupportsPartitioning:    proto.Partitioning.SupportsPartitioning,
			EstimatedPartitionCount: proto.Partitioning.EstimatedPartitionCount,
			PartitionSizeBytes:      proto.Partitioning.PartitionSizeBytes,
			OverheadPct:             proto.Partitioning.OverheadPct,
			IndependentPartitions:   proto.Partitioning.IndependentPartitions,
			RequiresShuffle:         proto.Partitioning.RequiresShuffle,
			Metadata:                Metadata(proto.Partitioning.Metadata),
		}
	}

	if proto.CheckpointRetry != nil {
		spec.CheckpointRetry = &CheckpointRetrySpec{
			Checkpointable:       proto.CheckpointRetry.Checkpointable,
			CheckpointFormat:     proto.CheckpointRetry.CheckpointFormat,
			MaxCheckpointBytes:   proto.CheckpointRetry.MaxCheckpointBytes,
			Cancellation:         CancellationBehavior(proto.CheckpointRetry.Cancellation),
			Idempotency:          IdempotencyLevel(proto.CheckpointRetry.Idempotency),
			Retryable:            proto.CheckpointRetry.Retryable,
			MaxRetries:           proto.CheckpointRetry.MaxRetries,
			Reassignment:         ReassignmentSafety(proto.CheckpointRetry.Reassignment),
			CheckpointIntervalMs: proto.CheckpointRetry.CheckpointIntervalMs,
		}
	}

	if proto.Security != nil {
		spec.Security = FromProtoSecurityRequirements(proto.Security)
	}

	return spec
}

// FromProtoPortableResourceRequirements creates PortableResourceRequirements from protobuf.
func FromProtoPortableResourceRequirements(proto *v1.ResourceRequirements) *PortableResourceRequirements {
	if proto == nil {
		return nil
	}
	r := &PortableResourceRequirements{
		MinCPUCores:          proto.MinCpuCores,
		MinMemoryBytes:       proto.MinMemoryBytes,
		MinDiskBytes:         proto.MinDiskBytes,
		MinGPUCount:          int(proto.MinGpuCount),
		PreferredCPUCores:    proto.PreferredCpuCores,
		PreferredMemoryBytes: proto.PreferredMemoryBytes,
		PreferredDiskBytes:   proto.PreferredDiskBytes,
		OS:                   proto.Os,
		Arch:                 proto.Arch,
		Tags:                 proto.Tags,
		EstimatedDurationMs:  proto.EstimatedDurationMs,
		DataTransferBytes:    proto.DataTransferBytes,
	}
	if proto.Gpu != nil {
		r.GPU = &GPURequirements{
			Required:          proto.Gpu.Required,
			MinVRAMMB:         proto.Gpu.MinVramMb,
			PreferredVRAMMB:   proto.Gpu.PreferredVramMb,
			ComputeCapability: proto.Gpu.ComputeCapability,
			CUDAVersion:       proto.Gpu.CudaVersion,
			Vendor:            proto.Gpu.Vendor,
		}
	}
	// Also populate embedded fields
	r.CPUCores = proto.MinCpuCores
	r.MemoryBytes = proto.MinMemoryBytes
	r.DiskBytes = proto.MinDiskBytes
	r.GPUCount = int(proto.MinGpuCount)
	r.PreferredCPUCores = proto.PreferredCpuCores
	r.PreferredMemoryBytes = proto.PreferredMemoryBytes
	r.PreferredDiskBytes = proto.PreferredDiskBytes
	r.OS = proto.Os
	r.Arch = proto.Arch
	r.Tags = proto.Tags
	return r
}

// FromProtoSecurityRequirements creates SecurityRequirements from protobuf.
func FromProtoSecurityRequirements(proto *v1.SecurityRequirements) *SecurityRequirements {
	if proto == nil {
		return nil
	}
	return &SecurityRequirements{
		RequiredTrust:              TrustLevel(proto.RequiredTrust),
		RequiredAdapterTrust:       TrustLevel(proto.RequiredAdapterTrust),
		Isolation:                  IsolationLevel(proto.Isolation),
		RequiredPermissions:        proto.RequiredPermissions,
		MaxCPUTimeMs:               proto.MaxCpuTimeMs,
		MaxMemoryBytes:             proto.MaxMemoryBytes,
		MaxDiskBytes:               proto.MaxDiskBytes,
		ValidateInputs:             proto.ValidateInputs,
		AllowedNetworkDestinations: proto.AllowedNetworkDestinations,
	}
}

// fromProtoRuntimeDependencies converts protobuf RuntimeDependency to Go.
func fromProtoRuntimeDependencies(deps []*v1.RuntimeDependency) []RuntimeDependency {
	if deps == nil {
		return nil
	}
	result := make([]RuntimeDependency, len(deps))
	for i, d := range deps {
		result[i] = RuntimeDependency{
			Name:       d.Name,
			MinVersion: d.MinVersion,
			MaxVersion: d.MaxVersion,
			Required:   d.Required,
		}
	}
	return result
}

// fromProtoLibraryDependencies converts protobuf LibraryDependency to Go.
func fromProtoLibraryDependencies(deps []*v1.LibraryDependency) []LibraryDependency {
	if deps == nil {
		return nil
	}
	result := make([]LibraryDependency, len(deps))
	for i, d := range deps {
		result[i] = LibraryDependency{
			Name:           d.Name,
			MinVersion:     d.MinVersion,
			MaxVersion:     d.MaxVersion,
			PackageManager: d.PackageManager,
			Required:       d.Required,
		}
	}
	return result
}

// PortableWorkloadPlanToProto converts a PortableWorkloadPlan to protobuf.
func (pwp *PortableWorkloadPlan) ToProto() *v1.PortableWorkloadPlan {
	if pwp == nil {
		return nil
	}

	proto := &v1.PortableWorkloadPlan{
		WorkloadId:          pwp.WorkloadID,
		AdapterId:           pwp.AdapterID,
		AdapterVersion:      pwp.AdapterVersion,
		WorkloadType:        pwp.WorkloadType,
		JobConfig:           pwp.JobConfig.ToProto(),
		AggregationStrategy: pwp.AggregationStrategy,
		CreatedAt:           timestamppb.New(pwp.CreatedAt),
		Metadata:            &v1.Metadata{Annotations: pwp.Metadata},
	}

	for _, t := range pwp.Tasks {
		proto.Tasks = append(proto.Tasks, t.ToProto())
	}

	for _, dep := range pwp.InputDependencies {
		proto.InputDependencies = append(proto.InputDependencies, dep.ToProto())
	}

	if pwp.hasResultExpectations() {
		proto.ResultExpectations = pwp.ResultExpectations.ToProto()
	}

	if pwp.hasCompatibilityRequirements() {
		proto.CompatibilityRequirements = pwp.CompatibilityRequirements.ToProto()
	}

	if pwp.hasCheckpointPolicy() {
		proto.CheckpointPolicy = pwp.CheckpointPolicy.ToProto()
	}

	if pwp.hasExecutionConstraints() {
		proto.ExecutionConstraints = pwp.ExecutionConstraints.ToProto()
	}

	if pwp.ExecutionHints != nil {
		proto.ExecutionHints = &v1.ExecutionHints{
			PreferredRuntimePerTask:    pwp.ExecutionHints.PreferredRuntimePerTask,
			AllowAnyCompatibleRuntime:  pwp.ExecutionHints.AllowAnyCompatibleRuntime,
			MinCompatibilityConfidence: pwp.ExecutionHints.MinCompatibilityConfidence,
		}
	}

	return proto
}

func (pwp *PortableWorkloadPlan) hasResultExpectations() bool {
	return pwp.ResultExpectations.ExpectedTaskCount > 0 ||
		len(pwp.ResultExpectations.RequiredResultFields) > 0 ||
		pwp.ResultExpectations.AggregationOutput.Type != "" ||
		pwp.ResultExpectations.AggregationOutput.Format != ""
}

func (pwp *PortableWorkloadPlan) hasCompatibilityRequirements() bool {
	return len(pwp.CompatibilityRequirements.RequiredTaskTypes) > 0 ||
		pwp.CompatibilityRequirements.MinAPIVersion > 0 ||
		len(pwp.CompatibilityRequirements.RequiredCapabilities) > 0 ||
		len(pwp.CompatibilityRequirements.RequiredOS) > 0 ||
		len(pwp.CompatibilityRequirements.RequiredArch) > 0
}

func (pwp *PortableWorkloadPlan) hasCheckpointPolicy() bool {
	return pwp.CheckpointPolicy.Enabled ||
		pwp.CheckpointPolicy.Interval > 0 ||
		pwp.CheckpointPolicy.MaxCheckpointBytes > 0 ||
		pwp.CheckpointPolicy.Strategy != ""
}

func (pwp *PortableWorkloadPlan) hasExecutionConstraints() bool {
	return pwp.ExecutionConstraints.MaxConcurrentTasks > 0 ||
		len(pwp.ExecutionConstraints.AllowedWorkers) > 0 ||
		len(pwp.ExecutionConstraints.RequiredTags) > 0 ||
		!pwp.ExecutionConstraints.Deadline.IsZero()
}

// =============================================================================
// Validation Functions
// =============================================================================

// ValidatePortableTaskSpec validates a PortableTaskSpec and returns a ValidationResult.
func ValidatePortableTaskSpec(spec *PortableTaskSpec) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []PortableValidationError{},
		Warnings: []PortableValidationWarning{},
		Summary:  ValidationSummary{},
	}

	if spec == nil {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "spec",
			Code:     "nil_spec",
			Message:  "PortableTaskSpec is nil",
			Severity: PortableValidationSeverityError,
		})
		return result
	}

	// Required fields
	requiredFields := 0
	if spec.WorkloadID == "" {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "workload_id",
			Code:     "missing_required_field",
			Message:  "workload_id is required",
			Severity: PortableValidationSeverityError,
		})
	} else {
		requiredFields++
	}

	if spec.WorkloadType == "" {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "workload_type",
			Code:     "missing_required_field",
			Message:  "workload_type is required",
			Severity: PortableValidationSeverityError,
		})
	} else {
		requiredFields++
	}

	if spec.WorkloadVersion == "" {
		result.Warnings = append(result.Warnings, PortableValidationWarning{
			Field:   "workload_version",
			Code:    "missing_optional_field",
			Message: "workload_version is recommended for versioning",
		})
	} else {
		requiredFields++
	}

	// Validate execution requirements if present
	if spec.ExecutionRequirements != nil {
		result.Summary.HasHardRequirements = true
		if err := validateExecutionRequirements(spec.ExecutionRequirements); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, PortableValidationError{
				Field:    "execution_requirements",
				Code:     "invalid_execution_requirements",
				Message:  err.Error(),
				Severity: PortableValidationSeverityError,
			})
		}
	}

	// Validate runtime preferences
	if spec.RuntimePreferences != nil {
		result.Summary.HasSoftPreferences = true
	}

	// Validate resource requirements
	if spec.ResourceRequirements != nil {
		if err := spec.ResourceRequirements.Validate(); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, PortableValidationError{
				Field:    "resource_requirements",
				Code:     "invalid_resource_requirements",
				Message:  err.Error(),
				Severity: PortableValidationSeverityError,
			})
		}
	}

	// Validate checkpoint/retry
	if spec.CheckpointRetry != nil {
		if err := spec.CheckpointRetry.Validate(); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, PortableValidationError{
				Field:    "checkpoint_retry",
				Code:     "invalid_checkpoint_retry",
				Message:  err.Error(),
				Severity: PortableValidationSeverityError,
			})
		}
	}

	// Validate security
	if spec.Security != nil {
		if err := spec.Security.Validate(); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, PortableValidationError{
				Field:    "security",
				Code:     "invalid_security",
				Message:  err.Error(),
				Severity: PortableValidationSeverityError,
			})
		}
	}

	// Validate partitioning
	if spec.Partitioning != nil {
		if err := spec.Partitioning.Validate(); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, PortableValidationError{
				Field:    "partitioning",
				Code:     "invalid_partitioning",
				Message:  err.Error(),
				Severity: PortableValidationSeverityError,
			})
		}
	}

	result.Summary.RequiredFieldsChecked = int32(requiredFields)
	result.Summary.OptionalFieldsPresent = int32(countOptionalFields(spec))

	return result
}

func countOptionalFields(spec *PortableTaskSpec) int {
	count := 0
	if spec.ApplicationID != "" {
		count++
	}
	if spec.ApplicationVersion != "" {
		count++
	}
	if spec.Description != "" {
		count++
	}
	if spec.Input != nil {
		count++
	}
	if spec.Output != nil {
		count++
	}
	if spec.ExecutionRequirements != nil {
		count++
	}
	if spec.RuntimePreferences != nil {
		count++
	}
	if spec.ResourceRequirements != nil {
		count++
	}
	if spec.Partitioning != nil {
		count++
	}
	if spec.CheckpointRetry != nil {
		count++
	}
	if spec.Security != nil {
		count++
	}
	if len(spec.Metadata) > 0 {
		count++
	}
	return count
}

// Validate validates execution requirements.
func (er *ExecutionRequirements) Validate() error {
	if er == nil {
		return nil
	}

	if er.MinCPUCores < 0 {
		return fmt.Errorf("min_cpu_cores must not be negative")
	}
	if er.MinMemoryBytes < 0 {
		return fmt.Errorf("min_memory_bytes must not be negative")
	}
	if er.GPU != nil {
		if err := er.GPU.Validate(); err != nil {
			return fmt.Errorf("gpu requirements: %w", err)
		}
	}
	for _, dep := range er.RuntimeDependencies {
		if dep.Name == "" {
			return fmt.Errorf("runtime dependency name is required")
		}
	}
	for _, dep := range er.LibraryDependencies {
		if dep.Name == "" {
			return fmt.Errorf("library dependency name is required")
		}
	}
	if er.Security != nil {
		if err := er.Security.Validate(); err != nil {
			return fmt.Errorf("security requirements: %w", err)
		}
	}
	return nil
}

// Validate validates portable resource requirements.
func (r *PortableResourceRequirements) Validate() error {
	if r == nil {
		return nil
	}
	if r.MinCPUCores < 0 {
		return fmt.Errorf("min_cpu_cores must not be negative")
	}
	if r.MinMemoryBytes < 0 {
		return fmt.Errorf("min_memory_bytes must not be negative")
	}
	if r.MinDiskBytes < 0 {
		return fmt.Errorf("min_disk_bytes must not be negative")
	}
	if r.MinGPUCount < 0 {
		return fmt.Errorf("min_gpu_count must not be negative")
	}
	if r.PreferredCPUCores < 0 {
		return fmt.Errorf("preferred_cpu_cores must not be negative")
	}
	if r.PreferredMemoryBytes < 0 {
		return fmt.Errorf("preferred_memory_bytes must not be negative")
	}
	if r.PreferredDiskBytes < 0 {
		return fmt.Errorf("preferred_disk_bytes must not be negative")
	}
	if r.MinGPUCount < 0 {
		return fmt.Errorf("min_gpu_count must not be negative")
	}
	if r.GPU != nil {
		if err := r.GPU.Validate(); err != nil {
			return fmt.Errorf("gpu requirements: %w", err)
		}
	}
	// Also validate embedded ResourceRequirements
	if err := r.ResourceRequirements.Validate(); err != nil {
		return fmt.Errorf("embedded resource requirements: %w", err)
	}
	return nil
}

// Validate validates GPU requirements.
func (g *GPURequirements) Validate() error {
	if g == nil {
		return nil
	}
	if g.MinVRAMMB < 0 {
		return fmt.Errorf("min_vram_mb must not be negative")
	}
	if g.PreferredVRAMMB < 0 {
		return fmt.Errorf("preferred_vram_mb must not be negative")
	}
	return nil
}

// Validate validates checkpoint/retry spec.
func (cr *CheckpointRetrySpec) Validate() error {
	if cr == nil {
		return nil
	}
	if cr.MaxRetries < 0 {
		return fmt.Errorf("max_retries must not be negative")
	}
	if cr.MaxCheckpointBytes < 0 {
		return fmt.Errorf("max_checkpoint_bytes must not be negative")
	}
	if cr.CheckpointIntervalMs < 0 {
		return fmt.Errorf("checkpoint_interval_ms must not be negative")
	}
	return nil
}

// Validate validates security requirements.
func (s *SecurityRequirements) Validate() error {
	if s == nil {
		return nil
	}
	if s.MaxCPUTimeMs < 0 {
		return fmt.Errorf("max_cpu_time_ms must not be negative")
	}
	if s.MaxMemoryBytes < 0 {
		return fmt.Errorf("max_memory_bytes must not be negative")
	}
	if s.MaxDiskBytes < 0 {
		return fmt.Errorf("max_disk_bytes must not be negative")
	}
	return nil
}

// Validate validates partitioning spec.
func (p *PartitioningSpec) Validate() error {
	if p == nil {
		return nil
	}
	if p.EstimatedPartitionCount < 0 {
		return fmt.Errorf("estimated_partition_count must not be negative")
	}
	if p.PartitionSizeBytes < 0 {
		return fmt.Errorf("partition_size_bytes must not be negative")
	}
	if p.OverheadPct < 0 || p.OverheadPct > 100 {
		return fmt.Errorf("overhead_pct must be between 0 and 100")
	}
	return nil
}

// ValidatePortableWorkloadPlan validates a PortableWorkloadPlan.
func ValidatePortableWorkloadPlan(plan *PortableWorkloadPlan) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []PortableValidationError{},
		Warnings: []PortableValidationWarning{},
	}

	if plan == nil {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "plan",
			Code:     "nil_plan",
			Message:  "PortableWorkloadPlan is nil",
			Severity: PortableValidationSeverityError,
		})
		return result
	}

	if plan.WorkloadID == "" {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "workload_id",
			Code:     "missing_required_field",
			Message:  "workload_id is required",
			Severity: PortableValidationSeverityError,
		})
	}

	if plan.AdapterID == "" {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "adapter_id",
			Code:     "missing_required_field",
			Message:  "adapter_id is required",
			Severity: PortableValidationSeverityError,
		})
	}

	if plan.WorkloadType == "" {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "workload_type",
			Code:     "missing_required_field",
			Message:  "workload_type is required",
			Severity: PortableValidationSeverityError,
		})
	}

	if len(plan.Tasks) == 0 {
		result.Valid = false
		result.Errors = append(result.Errors, PortableValidationError{
			Field:    "tasks",
			Code:     "missing_required_field",
			Message:  "at least one task is required",
			Severity: PortableValidationSeverityError,
		})
	}

	// Validate each task
	for i, task := range plan.Tasks {
		taskResult := ValidatePortableTaskSpec(&task)
		if !taskResult.Valid {
			result.Valid = false
			for _, err := range taskResult.Errors {
				result.Errors = append(result.Errors, PortableValidationError{
					Field:    fmt.Sprintf("tasks[%d].%s", i, err.Field),
					Code:     err.Code,
					Message:  err.Message,
					Severity: err.Severity,
				})
			}
		}
	}

	return result
}

func validateExecutionRequirements(er *ExecutionRequirements) error {
	if er == nil {
		return nil
	}
	if er.MinCPUCores < 0 {
		return fmt.Errorf("min_cpu_cores must not be negative")
	}
	if er.MinMemoryBytes < 0 {
		return fmt.Errorf("min_memory_bytes must not be negative")
	}
	if er.GPU != nil {
		if err := er.GPU.Validate(); err != nil {
			return fmt.Errorf("gpu requirements: %w", err)
		}
	}
	for _, dep := range er.RuntimeDependencies {
		if dep.Name == "" {
			return fmt.Errorf("runtime dependency name is required")
		}
	}
	for _, dep := range er.LibraryDependencies {
		if dep.Name == "" {
			return fmt.Errorf("library dependency name is required")
		}
	}
	if er.Security != nil {
		if err := er.Security.Validate(); err != nil {
			return fmt.Errorf("security requirements: %w", err)
		}
	}
	return nil
}


