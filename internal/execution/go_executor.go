package execution

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/rs/zerolog/log"
)

// GoExecutor implements TaskExecutor using Go's compute.Registry.
type GoExecutor struct {
	registry *compute.Registry
	mu       sync.RWMutex
	running  map[string]context.CancelFunc
}

// NewGoExecutor creates a new Go executor.
func NewGoExecutor(registry *compute.Registry) *GoExecutor {
	return &GoExecutor{
		registry: registry,
		running:  make(map[string]context.CancelFunc),
	}
}

// RuntimeID returns the unique identifier for this executor's runtime.
func (e *GoExecutor) RuntimeID() string {
	return "go"
}

// RuntimeVersion returns the version of this executor's runtime.
func (e *GoExecutor) RuntimeVersion() string {
	return "1.0"
}

// Cancel signals the executor to cancel any ongoing execution for the given task.
func (e *GoExecutor) Cancel(taskID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, ok := e.running[taskID]; ok {
		cancel()
		return nil
	}
	return fmt.Errorf("task %s not running", taskID)
}

// SupportedTaskTypes returns the task types this executor can handle.
func (e *GoExecutor) SupportedTaskTypes() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	types := make([]string, 0, len(e.registry.SupportedTypes()))
	for _, t := range e.registry.SupportedTypes() {
		types = append(types, string(t))
	}
	return types
}

// Execute runs a task and returns the result.
func (e *GoExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	// Get the handler for the task type
	handler, ok := e.registry.Get(compute.TaskType(req.TaskType))
	if !ok {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusUnsupported,
			Error:           fmt.Sprintf("no handler registered for task type %s", req.TaskType),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Check if the task is already running (shouldn't happen, but safety check)
	e.mu.Lock()
	if _, running := e.running[req.TaskID]; running {
		e.mu.Unlock()
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("task %s is already running", req.TaskID),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Create a cancellable context for this task execution
	taskCtx, cancel := context.WithCancel(ctx)
	e.running[req.TaskID] = cancel
	e.mu.Unlock()

	// Ensure cleanup
	defer func() {
		e.mu.Lock()
		delete(e.running, req.TaskID)
		e.mu.Unlock()
	}()

	// Create checkpoint reporter (convert to compute.CheckpointReporter if needed)
	var checkpointReporter func([]byte) error
	if req.CheckpointData != nil || (req.PortableTaskSpec != nil && req.PortableTaskSpec.CheckpointRetry != nil && req.PortableTaskSpec.CheckpointRetry.Checkpointable) {
		checkpointReporter = func(data []byte) error {
			// In a real implementation, this would send the checkpoint to the coordinator
			// For now, we just log it
			log.Debug().
				Str("task_id", req.TaskID).
				Int("data_size", len(data)).
				Msg("Checkpoint reported (not persisted to coordinator)")
			return nil
		}
	}

	// Execute the task
	var result []byte
	var err error

	// Check if handler supports checkpointing
	if checkpointableHandler, ok := handler.(compute.CheckpointableTaskHandler); ok && req.CheckpointData != nil {
		// Convert execution.CheckpointReporter to compute.CheckpointReporter
		computeCheckpointReporter := func(data []byte) error {
			if checkpointReporter != nil {
				return checkpointReporter(data)
			}
			return nil
		}
		result, err = checkpointableHandler.ExecuteWithCheckpoint(taskCtx, req.Payload, req.CheckpointData, computeCheckpointReporter)
	} else {
		// Fall back to regular Execute
		result, err = handler.Execute(taskCtx, req.Payload)
	}

	executionTimeMs := time.Since(startTime).Milliseconds()

	if err != nil {
		if errors.Is(err, context.Canceled) {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusCancelled,
				Error:           "task cancelled",
				ExecutionTimeMs: executionTimeMs,
			}, nil
		}

		// Determine if error is retryable
		status := ExecutionStatusFailed
		if isRetryableError(err) {
			status = ExecutionStatusRetryable
		}

		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          status,
			Error:           err.Error(),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          result,
		ExecutionTimeMs: executionTimeMs,
	}, nil
}

// isRetryableError determines if an error is retryable.
func isRetryableError(err error) bool {
	message := fmt.Sprintf("%v", err)
	// Don't retry unsupported or invalid errors
	if strings.Contains(message, "unsupported") || strings.Contains(message, "invalid") {
		return false
	}
	return true
}

