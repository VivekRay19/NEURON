package compute

import "context"

// TaskType represents a registered computation type.
type TaskType string

const (
	TaskTypeMonteCarloPi   TaskType = "monte_carlo_pi"
	TaskTypeMandelbrot     TaskType = "mandelbrot"
	TaskTypeMatrixMultiply TaskType = "matrix_multiply"
)

// TaskHandler defines the interface for executing a specific computation task.
type TaskHandler interface {
	// Type returns the task type identifier.
	Type() TaskType

	// Execute runs the computation with the given payload and returns the result.
	// The payload and result are serialized Protocol Buffer messages. Execute
	// must return promptly when ctx is cancelled so worker shutdowns are not
	// blocked by long-running work.
	Execute(ctx context.Context, payload []byte) ([]byte, error)
}

// CheckpointableTaskHandler extends TaskHandler with checkpoint support.
// Handlers implementing this interface can save and resume from checkpoints.
type CheckpointableTaskHandler interface {
	TaskHandler

	// ExecuteWithCheckpoint runs the computation with the given payload and
	// an optional checkpoint from a previous attempt. Returns the result and
	// a callback to report periodic checkpoints.
	// The checkpointReporter is called by the handler to save progress.
	ExecuteWithCheckpoint(ctx context.Context, payload []byte, checkpoint []byte, checkpointReporter CheckpointReporter) ([]byte, error)
}

// CheckpointReporter is called by a checkpointable handler to save progress.
// The coordinator will persist the checkpoint data associated with the current task attempt.
type CheckpointReporter func(checkpointData []byte) error

// Registry holds all registered task handlers.
type Registry struct {
	handlers map[TaskType]TaskHandler
}

// NewRegistry creates a new computation registry.
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[TaskType]TaskHandler),
	}
}

// Register adds a task handler to the registry.
func (r *Registry) Register(handler TaskHandler) {
	r.handlers[handler.Type()] = handler
}

// Get retrieves a task handler by type.
func (r *Registry) Get(taskType TaskType) (TaskHandler, bool) {
	handler, ok := r.handlers[taskType]
	return handler, ok
}

// SupportedTypes returns a list of all registered task types.
func (r *Registry) SupportedTypes() []TaskType {
	types := make([]TaskType, 0, len(r.handlers))
	for t := range r.handlers {
		types = append(types, t)
	}
	return types
}

// DefaultRegistry returns a registry with all built-in task handlers registered.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	// Handlers are registered externally to avoid import cycles
	return r
}
