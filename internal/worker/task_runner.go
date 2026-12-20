package worker

import (
	"context"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/compute"
	"github.com/rs/zerolog/log"
)

// TaskRunner executes tasks using registered handlers.
type TaskRunner struct {
	registry *compute.Registry
	mu       sync.Mutex
	running  int
	idle     chan struct{}
}

// NewTaskRunner creates a new task runner.
func NewTaskRunner(registry *compute.Registry) *TaskRunner {
	idle := make(chan struct{})
	close(idle)
	return &TaskRunner{
		registry: registry,
		idle:     idle,
	}
}

// Run executes a task with the given handler.
func (r *TaskRunner) Run(ctx context.Context, handler compute.TaskHandler, payload []byte) ([]byte, error) {
	r.mu.Lock()
	if r.running == 0 {
		r.idle = make(chan struct{})
	}
	r.running++
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.running--
		if r.running == 0 {
			close(r.idle)
		}
		r.mu.Unlock()
	}()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	log.Debug().
		Str("task_type", string(handler.Type())).
		Msg("Starting task execution")

	start := time.Now()
	result, err := handler.Execute(ctx, payload)
	elapsed := time.Since(start)

	if err != nil {
		log.Error().
			Err(err).
			Str("task_type", string(handler.Type())).
			Dur("elapsed", elapsed).
			Msg("Task execution failed")
		return nil, err
	}

	log.Debug().
		Str("task_type", string(handler.Type())).
		Dur("elapsed", elapsed).
		Int("result_size", len(result)).
		Msg("Task execution completed")

	return result, nil
}

// Wait waits for all running tasks to complete.
func (r *TaskRunner) Wait(ctx context.Context) error {
	r.mu.Lock()
	if r.running == 0 {
		r.mu.Unlock()
		return nil
	}
	idle := r.idle
	r.mu.Unlock()

	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// RunningCount returns the number of currently running tasks.
func (r *TaskRunner) RunningCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

