package execution

import (
	"context"
	"fmt"
	"sync"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// ExecutionRequest contains all information needed to execute a task.
type ExecutionRequest struct {
	// Task identification
	TaskID     string
	JobID      string
	TaskType   string
	WorkloadID string

	// Portable task specification (may be nil for legacy tasks)
	PortableTaskSpec *adapter.PortableTaskSpec

	// Task payload (may be empty if input is via artifacts)
	Payload []byte

	// Input artifacts (resolved paths from asset cache)
	InputArtifacts map[string]string

	// Lease and fencing context
	LeaseID        string
	LeaseExpiresAt int64 // Unix milliseconds
	CheckpointData []byte
	CheckpointSeq  int64

	// Execution constraints
	Timeout       int64 // milliseconds
	MaxRetries    int32
	AttemptNumber int32
}

// TaskExecutionResult contains the result of task execution.
type TaskExecutionResult struct {
	TaskID          string
	Status          ExecutionStatus
	Result          []byte
	Error           string
	ExecutionTimeMs int64
	CheckpointData  []byte
	CheckpointSeq   int64
	OutputArtifacts map[string]string
	ResourcesUsed   *ResourceUsage
	Metadata        map[string]string
}

// ExecutionStatus represents the status of task execution.
type ExecutionStatus int32

const (
	ExecutionStatusUnspecified       ExecutionStatus = 0
	ExecutionStatusSuccess           ExecutionStatus = 1
	ExecutionStatusFailed            ExecutionStatus = 2
	ExecutionStatusCancelled         ExecutionStatus = 3
	ExecutionStatusRetryable         ExecutionStatus = 4 // Failed but can be retried
	ExecutionStatusTimeout           ExecutionStatus = 5
	ExecutionStatusOOM               ExecutionStatus = 6
	ExecutionStatusResourceExhausted ExecutionStatus = 7
	ExecutionStatusInvalidInput      ExecutionStatus = 8
	ExecutionStatusUnsupported       ExecutionStatus = 9
)

// ResourceUsage tracks resource consumption during execution.
type ResourceUsage struct {
	CPUTimeMs      int64
	MemoryBytes    int64
	DiskBytes      int64
	GPUTimeMs      int64
	NetworkBytesRx int64
	NetworkBytesTx int64
}

// ProgressReporter allows an executor to report progress during execution.
type ProgressReporter func(progress float64, message string)

// CheckpointReporter allows an executor to save checkpoint data.
type CheckpointReporter func(data []byte) error

// TaskExecutor defines the interface for executing tasks.
// Implementations can be in Go, Rust, Python, or other languages.
type TaskExecutor interface {
	// Execute runs a task and returns the result.
	// The executor must respect context cancellation and deadlines.
	Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error)

	// Cancel signals the executor to cancel any ongoing execution for the given task.
	Cancel(taskID string) error

	// SupportedTaskTypes returns the task types this executor can handle.
	SupportedTaskTypes() []string

	// RuntimeID returns the unique identifier for this executor's runtime.
	RuntimeID() string

	// RuntimeVersion returns the version of this executor's runtime.
	RuntimeVersion() string
}

// ExecutionContext provides context for task execution.
type ExecutionContext struct {
	TaskID     string
	JobID      string
	WorkloadID string
	LeaseID    string
	Deadline   int64 // Unix milliseconds
	Progress   ProgressReporter
	Checkpoint CheckpointReporter
	Metadata   map[string]string
}

// ExecutorRegistry manages multiple task executors.
type ExecutorRegistry struct {
	executors map[string]TaskExecutor
	mu        sync.RWMutex
}

// NewExecutorRegistry creates a new executor registry.
func NewExecutorRegistry() *ExecutorRegistry {
	return &ExecutorRegistry{
		executors: make(map[string]TaskExecutor),
	}
}

// Register registers an executor in the registry.
func (r *ExecutorRegistry) Register(executor TaskExecutor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, taskType := range executor.SupportedTaskTypes() {
		if _, exists := r.executors[taskType]; exists {
			return fmt.Errorf("executor for task type %s already registered", taskType)
		}
		r.executors[taskType] = executor
	}
	return nil
}

// Get retrieves an executor for a task type.
func (r *ExecutorRegistry) Get(taskType string) (TaskExecutor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	executor, ok := r.executors[taskType]
	return executor, ok
}

// GetByRuntimeID retrieves an executor by runtime ID.
func (r *ExecutorRegistry) GetByRuntimeID(runtimeID string) (TaskExecutor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, executor := range r.executors {
		if executor.RuntimeID() == runtimeID {
			return executor, true
		}
	}
	return nil, false
}

// List returns all registered executors.
func (r *ExecutorRegistry) List() []TaskExecutor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	executors := make([]TaskExecutor, 0, len(r.executors))
	for _, executor := range r.executors {
		executors = append(executors, executor)
	}
	return executors
}

// SupportedTaskTypes returns all task types supported by registered executors.
func (r *ExecutorRegistry) SupportedTaskTypes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	types := make([]string, 0, len(r.executors))
	for taskType := range r.executors {
		types = append(types, taskType)
	}
	return types
}

