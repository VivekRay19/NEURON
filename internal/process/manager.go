package process

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// ProcessType represents the type of process
type ProcessType string

const (
	ProcessTypeCoordinator ProcessType = "coordinator"
	ProcessTypeWorker      ProcessType = "worker"
)

// ProcessStatus represents the status of a managed process
type ProcessStatus struct {
	Name      string            `json:"name"`
	Type      ProcessType       `json:"type"`
	PID       int               `json:"pid"`
	Status    string            `json:"status"` // "stopped", "starting", "running", "stopping", "error"
	StartedAt *time.Time        `json:"started_at,omitempty"`
	StoppedAt *time.Time        `json:"stopped_at,omitempty"`
	Error     string            `json:"error,omitempty"`
	Config    map[string]string `json:"config,omitempty"`
	mu        sync.RWMutex
}

// ProcessManager manages coordinator and worker processes
type ProcessManager struct {
	mu        sync.RWMutex
	processes map[string]*ProcessStatus
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewProcessManager creates a new process manager
func NewProcessManager() *ProcessManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &ProcessManager{
		processes: make(map[string]*ProcessStatus),
		ctx:       ctx,
		cancel:    cancel,
	}
}

// StartCoordinator starts the coordinator process
func (m *ProcessManager) StartCoordinator(ctx context.Context, config map[string]string) (*ProcessStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already running
	if proc, ok := m.processes["coordinator"]; ok && proc.Status == "running" {
		return proc, fmt.Errorf("coordinator already running (PID: %d)", proc.PID)
	}

	// Create process status
	proc := &ProcessStatus{
		Name:   "coordinator",
		Type:   ProcessTypeCoordinator,
		Status: "starting",
		Config: config,
	}
	m.processes["coordinator"] = proc

	// Start process in background
	go m.runCoordinator(proc, config)

	return proc, nil
}

// StopCoordinator stops the coordinator process
func (m *ProcessManager) StopCoordinator(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	proc, ok := m.processes["coordinator"]
	if !ok {
		return fmt.Errorf("coordinator not managed")
	}

	if proc.Status == "stopped" {
		return nil
	}

	proc.mu.Lock()
	proc.Status = "stopping"
	proc.mu.Unlock()

	// In real implementation, send SIGTERM to process
	// For now, just update status
	now := time.Now()
	proc.mu.Lock()
	proc.Status = "stopped"
	proc.StoppedAt = &now
	proc.mu.Unlock()

	log.Info().Msg("Coordinator stopped")
	return nil
}

// StartWorker starts the worker process
func (m *ProcessManager) StartWorker(ctx context.Context, config map[string]string) (*ProcessStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	workerID := config["worker_id"]
	if workerID == "" {
		workerID = "worker-1"
	}

	key := "worker:" + workerID
	if proc, ok := m.processes[key]; ok && proc.Status == "running" {
		return proc, fmt.Errorf("worker %s already running (PID: %d)", workerID, proc.PID)
	}

	proc := &ProcessStatus{
		Name:   workerID,
		Type:   ProcessTypeWorker,
		Status: "starting",
		Config: config,
	}
	m.processes[key] = proc

	go m.runWorker(proc, config)

	return proc, nil
}

// StopWorker stops a worker process
func (m *ProcessManager) StopWorker(ctx context.Context, workerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := "worker:" + workerID
	proc, ok := m.processes[key]
	if !ok {
		return fmt.Errorf("worker %s not managed", workerID)
	}

	if proc.Status == "stopped" {
		return nil
	}

	proc.mu.Lock()
	proc.Status = "stopping"
	proc.mu.Unlock()

	now := time.Now()
	proc.mu.Lock()
	proc.Status = "stopped"
	proc.StoppedAt = &now
	proc.mu.Unlock()

	log.Info().Str("worker_id", workerID).Msg("Worker stopped")
	return nil
}

// GetProcessStatus returns the status of a process
func (m *ProcessManager) GetProcessStatus(name string) (*ProcessStatus, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	proc, ok := m.processes[name]
	return proc, ok
}

// GetAllProcessStatuses returns all process statuses
func (m *ProcessManager) GetAllProcessStatuses() []*ProcessStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]*ProcessStatus, 0, len(m.processes))
	for _, proc := range m.processes {
		proc.mu.RLock()
		// Create a copy without the mutex
		status := &ProcessStatus{
			Name:      proc.Name,
			Type:      proc.Type,
			PID:       proc.PID,
			Status:    proc.Status,
			StartedAt: proc.StartedAt,
			StoppedAt: proc.StoppedAt,
			Error:     proc.Error,
			Config:    proc.Config,
		}
		proc.mu.RUnlock()
		statuses = append(statuses, status)
	}
	return statuses
}

// runCoordinator runs the coordinator process
func (m *ProcessManager) runCoordinator(proc *ProcessStatus, config map[string]string) {
	now := time.Now()
	proc.mu.Lock()
	proc.Status = "running"
	proc.StartedAt = &now
	proc.mu.Unlock()

	log.Info().Msg("Coordinator process started")

	// In real implementation, this would exec the coordinator binary
	// For now, simulate running
	<-m.ctx.Done()

	now = time.Now()
	proc.mu.Lock()
	proc.Status = "stopped"
	proc.StoppedAt = &now
	proc.mu.Unlock()

	log.Info().Msg("Coordinator process stopped")
}

// runWorker runs the worker process
func (m *ProcessManager) runWorker(proc *ProcessStatus, config map[string]string) {
	now := time.Now()
	proc.mu.Lock()
	proc.Status = "running"
	proc.StartedAt = &now
	proc.mu.Unlock()

	log.Info().Str("worker_id", proc.Name).Msg("Worker process started")

	<-m.ctx.Done()

	now = time.Now()
	proc.mu.Lock()
	proc.Status = "stopped"
	proc.StoppedAt = &now
	proc.mu.Unlock()

	log.Info().Str("worker_id", proc.Name).Msg("Worker process stopped")
}

// GetStatus returns a copy of the process status without the mutex
func (p *ProcessStatus) GetStatus() ProcessStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return ProcessStatus{
		Name:      p.Name,
		Type:      p.Type,
		PID:       p.PID,
		Status:    p.Status,
		StartedAt: p.StartedAt,
		StoppedAt: p.StoppedAt,
		Error:     p.Error,
		Config:    p.Config,
	}
}

// Shutdown shuts down the process manager
func (m *ProcessManager) Shutdown() {
	m.cancel()
}
