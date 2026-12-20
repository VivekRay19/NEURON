package process

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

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
	cmd       *exec.Cmd
	cancel    context.CancelFunc
}

// ProcessSpec defines how to start a process
type ProcessSpec struct {
	Type            ProcessType
	Name            string
	Executable      string
	Args            []string
	WorkingDir      string
	Env             []string
	LogFile         string
	ReadyCheck      func(*ProcessStatus) error
	ReadyTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// ProcessManager manages coordinator and worker processes
type ProcessManager struct {
	mu        sync.RWMutex
	processes map[string]*ProcessStatus
	ctx       context.Context
	cancel    context.CancelFunc
	binDir    string
	wg        sync.WaitGroup
}

// NewProcessManager creates a new process manager
func NewProcessManager() *ProcessManager {
	ctx, cancel := context.WithCancel(context.Background())
	pm := &ProcessManager{
		processes: make(map[string]*ProcessStatus),
		ctx:       ctx,
		cancel:    cancel,
		binDir:    findBinDir(),
	}
	pm.wg.Add(1)
	go pm.monitorProcesses()
	return pm
}

// findBinDir locates the NEURON binary directory
func findBinDir() string {
	// Check common locations
	candidates := []string{
		"bin",       // Development: ./bin
		"../bin",    // From cmd/coordinator: ../bin
		"../../bin", // From internal/...: ../../bin
		filepath.Join(os.Getenv("HOME"), "neuron", "bin"),
		filepath.Join(os.Getenv("USERPROFILE"), "neuron", "bin"),
		filepath.Join(os.Getenv("HOME"), "nexus", "bin"),
		filepath.Join(os.Getenv("USERPROFILE"), "nexus", "bin"),
		"C:\\neuron\\bin", // Windows default
		"C:\\nexus\\bin",  // Windows default (backward compatible)
		"/usr/local/bin", // Linux default
		"/opt/neuron/bin", // Linux alternative
		"/opt/nexus/bin", // Linux alternative (backward compatible)
	}

	for _, candidate := range candidates {
		abs, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		// Check if coordinator binary exists
		execName := "neuron-coordinator"
		if runtime.GOOS == "windows" {
			execName += ".exe"
		}
		if _, err := os.Stat(filepath.Join(abs, execName)); err == nil {
			return abs
		}
	}
	// Default to current directory bin
	return "bin"
}

// GetBinDir returns the binary directory
func (m *ProcessManager) GetBinDir() string {
	return m.binDir
}

// SetBinDir sets the binary directory
func (m *ProcessManager) SetBinDir(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.binDir = dir
}

// getExecutablePath returns the full path to an executable
func (m *ProcessManager) getExecutablePath(name string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	execName := name
	if runtime.GOOS == "windows" {
		if !strings.HasSuffix(execName, ".exe") {
			execName += ".exe"
		}
	}
	return filepath.Join(m.binDir, execName)
}

// ProcessState returns a copy of the process status without the mutex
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

// StartCoordinator starts the coordinator process
func (m *ProcessManager) StartCoordinator(ctx context.Context, config map[string]string) (*ProcessStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already running
	if proc, ok := m.processes["coordinator"]; ok && proc.Status == "running" {
		return proc.GetStatusPtr(), fmt.Errorf("coordinator already running (PID: %d)", proc.PID)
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
	m.wg.Add(1)
	go m.runProcess(proc, m.getCoordinatorSpec(config))

	return proc.GetStatusPtr(), nil
}

// getCoordinatorSpec returns the process spec for coordinator
func (m *ProcessManager) getCoordinatorSpec(config map[string]string) ProcessSpec {
	grpcAddr := "0.0.0.0:50051"
	httpAddr := "0.0.0.0:8080"
	dbPath := "data/neuron.db"
	authToken := ""
	heartbeatInterval := 5
	leaseDuration := 20
	maxRetries := 3
	workerSuspectSec := 10
	workerOfflineSec := 15
	assetServiceURL := ""

	if config != nil {
		if v, ok := config["grpc_listen"]; ok {
			grpcAddr = v
		}
		if v, ok := config["http_listen"]; ok {
			httpAddr = v
		}
		if v, ok := config["asset_service_url"]; ok {
			assetServiceURL = v
		}
		if v, ok := config["database_path"]; ok {
			dbPath = v
		}
		if v, ok := config["auth_token"]; ok {
			authToken = v
		}
		if v, ok := config["heartbeat_interval"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &heartbeatInterval); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["lease_duration"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &leaseDuration); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["max_retries"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &maxRetries); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["worker_suspect_sec"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &workerSuspectSec); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["worker_offline_sec"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &workerOfflineSec); err == nil && parsed == 1 {
				// parsed
			}
		}
	}

	args := []string{
		"--grpc-listen", grpcAddr,
		"--http-listen", httpAddr,
		"--database-path", dbPath,
		"--auth-token", authToken,
		"--heartbeat-interval", fmt.Sprintf("%d", heartbeatInterval),
		"--lease-duration", fmt.Sprintf("%d", leaseDuration),
		"--max-retries", fmt.Sprintf("%d", maxRetries),
		"--worker-suspect-sec", fmt.Sprintf("%d", workerSuspectSec),
		"--worker-offline-sec", fmt.Sprintf("%d", workerOfflineSec),
	}

	if assetServiceURL != "" {
		args = append(args, "--asset-service-url", assetServiceURL)
	}

	return ProcessSpec{
		Type:       ProcessTypeCoordinator,
		Name:       "coordinator",
		Executable: m.getExecutablePath("neuron-coordinator"),
		Args:       args,
		WorkingDir: ".",
		Env:        nil,
		ReadyCheck: func(proc *ProcessStatus) error {
			// Check if coordinator is ready by attempting to connect to gRPC port
			return checkPortReady("127.0.0.1", 50051, 2*time.Second)
		},
		ReadyTimeout:    10 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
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

	// Signal the process to stop
	if proc.cancel != nil {
		proc.cancel()
	}

	// Wait for process to stop with timeout
	done := make(chan struct{})
	go func() {
		if proc.cmd != nil && proc.cmd.Process != nil {
			proc.cmd.Wait()
		}
		close(done)
	}()

	select {
	case <-done:
		now := time.Now()
		proc.mu.Lock()
		proc.Status = "stopped"
		proc.StoppedAt = &now
		proc.mu.Unlock()
		log.Info().Msg("Coordinator stopped gracefully")
		return nil
	case <-time.After(10 * time.Second):
		// Force kill
		if proc.cmd != nil && proc.cmd.Process != nil {
			proc.cmd.Process.Kill()
		}
		now := time.Now()
		proc.mu.Lock()
		proc.Status = "stopped"
		proc.StoppedAt = &now
		proc.Error = "Force killed after timeout"
		proc.mu.Unlock()
		log.Warn().Msg("Coordinator force killed after timeout")
		return nil
	}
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
		return proc.GetStatusPtr(), fmt.Errorf("worker %s already running (PID: %d)", workerID, proc.PID)
	}

	proc := &ProcessStatus{
		Name:   workerID,
		Type:   ProcessTypeWorker,
		Status: "starting",
		Config: config,
	}
	m.processes[key] = proc

	m.wg.Add(1)
	go m.runProcess(proc, m.getWorkerSpec(config))

	return proc.GetStatusPtr(), nil
}

// getWorkerSpec returns the process spec for worker
func (m *ProcessManager) getWorkerSpec(config map[string]string) ProcessSpec {
	workerID := config["worker_id"]
	if workerID == "" {
		workerID = "worker-1"
	}
	coordinatorAddr := config["coordinator"]
	if coordinatorAddr == "" {
		coordinatorAddr = "localhost:50051"
	}
	authToken := config["auth_token"]
	if authToken == "" {
		authToken = os.Getenv("NEURON_AUTH_TOKEN")
	}
	if authToken == "" {
		authToken = os.Getenv("NEXUS_AUTH_TOKEN")
	}
	maxConcurrentTasks := 2
	heartbeatInterval := 5
	reconnectInitialDelay := 1
	reconnectMaxDelay := 30
	reconnectMultiplier := 2.0
	taskTypes := "monte_carlo_pi,mandelbrot"

	if config != nil {
		if v, ok := config["worker_id"]; ok {
			workerID = v
		}
		if v, ok := config["coordinator"]; ok {
			coordinatorAddr = v
		}
		if v, ok := config["auth_token"]; ok {
			authToken = v
		}
		if v, ok := config["slots"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &maxConcurrentTasks); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["heartbeat_interval"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &heartbeatInterval); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["reconnect_initial_delay"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &reconnectInitialDelay); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["reconnect_max_delay"]; ok {
			if parsed, err := fmt.Sscanf(v, "%d", &reconnectMaxDelay); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["reconnect_multiplier"]; ok {
			if parsed, err := fmt.Sscanf(v, "%f", &reconnectMultiplier); err == nil && parsed == 1 {
				// parsed
			}
		}
		if v, ok := config["task_type"]; ok {
			taskTypes = v
		}
	}

	args := []string{
		"--id", workerID,
		"--coordinator", coordinatorAddr,
		"--auth-token", authToken,
		"--slots", fmt.Sprintf("%d", maxConcurrentTasks),
		"--heartbeat-interval", fmt.Sprintf("%d", heartbeatInterval),
		"--reconnect-initial-delay", fmt.Sprintf("%d", reconnectInitialDelay),
		"--reconnect-max-delay", fmt.Sprintf("%d", reconnectMaxDelay),
		"--reconnect-multiplier", fmt.Sprintf("%f", reconnectMultiplier),
		"--task-type", taskTypes,
	}

	return ProcessSpec{
		Type:       ProcessTypeWorker,
		Name:       workerID,
		Executable: m.getExecutablePath("neuron-worker"),
		Args:       args,
		WorkingDir: ".",
		Env:        nil,
		ReadyCheck: func(proc *ProcessStatus) error {
			// Worker is ready when it's registered with coordinator
			// We'll just wait a bit for startup
			time.Sleep(2 * time.Second)
			return nil
		},
		ReadyTimeout:    15 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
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

	// Signal the process to stop
	if proc.cancel != nil {
		proc.cancel()
	}

	// Wait for process to stop with timeout
	done := make(chan struct{})
	go func() {
		if proc.cmd != nil && proc.cmd.Process != nil {
			proc.cmd.Wait()
		}
		close(done)
	}()

	select {
	case <-done:
		now := time.Now()
		proc.mu.Lock()
		proc.Status = "stopped"
		proc.StoppedAt = &now
		proc.mu.Unlock()
		log.Info().Str("worker_id", workerID).Msg("Worker stopped gracefully")
		return nil
	case <-time.After(10 * time.Second):
		// Force kill
		if proc.cmd != nil && proc.cmd.Process != nil {
			proc.cmd.Process.Kill()
		}
		now := time.Now()
		proc.mu.Lock()
		proc.Status = "stopped"
		proc.StoppedAt = &now
		proc.Error = "Force killed after timeout"
		proc.mu.Unlock()
		log.Warn().Str("worker_id", workerID).Msg("Worker force killed after timeout")
		return nil
	}
}

// GetProcessStatus returns the status of a process
func (m *ProcessManager) GetProcessStatus(name string) (*ProcessStatus, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	proc, ok := m.processes[name]
	if !ok {
		return nil, false
	}
	return proc.GetStatusPtr(), true
}

// GetStatusPtr returns a pointer to a copy of the status
func (p *ProcessStatus) GetStatusPtr() *ProcessStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return &ProcessStatus{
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

// GetAllProcessStatuses returns all process statuses
func (m *ProcessManager) GetAllProcessStatuses() []*ProcessStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]*ProcessStatus, 0, len(m.processes))
	for _, proc := range m.processes {
		statuses = append(statuses, proc.GetStatusPtr())
	}
	return statuses
}

// runProcess runs a process and monitors it
func (m *ProcessManager) runProcess(proc *ProcessStatus, spec ProcessSpec) {
	defer m.wg.Done()

	proc.mu.Lock()
	proc.Status = "starting"
	proc.mu.Unlock()

	// Create context for this process
	ctx, cancel := context.WithCancel(m.ctx)
	proc.cancel = cancel

	// Resolve executable path
	execPath := spec.Executable
	if !filepath.IsAbs(execPath) {
		execPath = filepath.Join(m.binDir, filepath.Base(execPath))
	}

	// Check if executable exists
	if _, err := os.Stat(execPath); os.IsNotExist(err) {
		proc.mu.Lock()
		proc.Status = "error"
		proc.Error = fmt.Sprintf("executable not found: %s", execPath)
		proc.mu.Unlock()
		log.Error().Str("executable", execPath).Msg("Executable not found")
		return
	}

	// Create command
	cmd := exec.CommandContext(ctx, execPath, spec.Args...)
	cmd.Dir = spec.WorkingDir
	if len(spec.Env) > 0 {
		cmd.Env = append(os.Environ(), spec.Env...)
	} else {
		cmd.Env = os.Environ()
	}

	// Set up log file if specified
	if spec.LogFile != "" {
		logFile, err := os.OpenFile(spec.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			cmd.Stdout = logFile
			cmd.Stderr = logFile
			defer logFile.Close()
		}
	}

	proc.cmd = cmd

	// Start the process
	if err := cmd.Start(); err != nil {
		proc.mu.Lock()
		proc.Status = "error"
		proc.Error = fmt.Sprintf("failed to start process: %v", err)
		proc.mu.Unlock()
		log.Error().Err(err).Str("executable", execPath).Msg("Failed to start process")
		return
	}

	proc.mu.Lock()
	proc.PID = cmd.Process.Pid
	proc.Status = "starting"
	now := time.Now()
	proc.StartedAt = &now
	proc.mu.Unlock()

	log.Info().
		Str("name", proc.Name).
		Str("type", string(proc.Type)).
		Int("pid", proc.PID).
		Msg("Process started")

	// Wait for readiness check
	readyDone := make(chan error, 1)
	go func() {
		if spec.ReadyCheck != nil {
			readyDone <- spec.ReadyCheck(nil)
		} else {
			readyDone <- nil
		}
	}()

	select {
	case err := <-readyDone:
		if err != nil {
			proc.mu.Lock()
			proc.Status = "error"
			proc.Error = fmt.Sprintf("readiness check failed: %v", err)
			proc.mu.Unlock()
			log.Error().Err(err).Str("name", proc.Name).Msg("Process readiness check failed")
			// Try to stop the process
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
			return
		}
	case <-time.After(spec.ReadyTimeout):
		proc.mu.Lock()
		proc.Status = "error"
		proc.Error = "readiness check timeout"
		proc.mu.Unlock()
		log.Error().Str("name", proc.Name).Msg("Process readiness timeout")
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return
	}

	// Mark as running
	now = time.Now()
	proc.mu.Lock()
	proc.Status = "running"
	proc.StartedAt = &now
	proc.mu.Unlock()

	log.Info().
		Str("name", proc.Name).
		Int("pid", proc.PID).
		Msg("Process is ready and running")

	// Wait for process to complete
	err := cmd.Wait()

	// Process has exited
	now = time.Now()
	proc.mu.Lock()
	proc.StoppedAt = &now
	if err != nil {
		if ctx.Err() == context.Canceled {
			proc.Status = "stopped"
			proc.Error = ""
		} else {
			proc.Status = "error"
			proc.Error = err.Error()
		}
	} else {
		proc.Status = "stopped"
		proc.Error = ""
	}
	proc.mu.Unlock()

	log.Info().
		Str("name", proc.Name).
		Int("pid", proc.PID).
		Str("status", proc.Status).
		Msg("Process stopped")
}

// monitorProcesses monitors all managed processes
func (m *ProcessManager) monitorProcesses() {
	defer m.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.mu.RLock()
			for _, proc := range m.processes {
				proc.mu.RLock()
				if proc.Status == "running" && proc.cmd != nil && proc.cmd.Process != nil {
					// Check if process is still alive
					// On Windows, we can't easily check without Wait, so we rely on the wait in runProcess
				}
				proc.mu.RUnlock()
			}
			m.mu.RUnlock()
		}
	}
}

// RestartCoordinator restarts the coordinator process
func (m *ProcessManager) RestartCoordinator(ctx context.Context) (*ProcessStatus, error) {
	if err := m.StopCoordinator(ctx); err != nil {
		return nil, err
	}
	return m.StartCoordinator(ctx, map[string]string{})
}

// RestartWorker restarts a worker process
func (m *ProcessManager) RestartWorker(ctx context.Context, workerID string) (*ProcessStatus, error) {
	key := "worker:" + workerID

	m.mu.RLock()
	proc, ok := m.processes[key]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("worker %s not found", workerID)
	}

	config := proc.Config
	if err := m.StopWorker(ctx, workerID); err != nil {
		return nil, err
	}
	return m.StartWorker(ctx, config)
}

// Shutdown shuts down the process manager and all managed processes
func (m *ProcessManager) Shutdown() {
	log.Info().Msg("Shutting down process manager...")

	// Stop all processes
	m.mu.Lock()
	for _, proc := range m.processes {
		if proc.Status == "running" {
			proc.mu.Lock()
			proc.Status = "stopping"
			proc.mu.Unlock()
			if proc.cancel != nil {
				proc.cancel()
			}
		}
	}
	m.mu.Unlock()

	// Cancel context to signal all processes to stop
	m.cancel()

	// Wait for all processes to stop
	m.wg.Wait()

	log.Info().Msg("Process manager shutdown complete")
}

// checkPortReady checks if a TCP port is ready to accept connections
func checkPortReady(host string, port int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := (&net.Dialer{Timeout: 500 * time.Millisecond}).Dial("tcp", net.JoinHostPort(host, fmt.Sprintf("%d", port)))
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("port %d not ready after %v", port, timeout)
}

// GetForegroundProcess returns the PID of the foreground window's process
// Windows-specific implementation using GetForegroundWindow + GetWindowThreadProcessId
func GetForegroundProcess() (int, error) {
	if runtime.GOOS != "windows" {
		return 0, fmt.Errorf("foreground process detection only supported on Windows")
	}

	// Load user32.dll
	user32 := windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getWindowThreadProcessId := user32.NewProc("GetWindowThreadProcessId")

	hwnd, _, _ := getForegroundWindow.Call()
	if hwnd == 0 {
		return 0, fmt.Errorf("no foreground window")
	}

	var processID uint32
	_, _, _ = getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	if processID == 0 {
		return 0, fmt.Errorf("could not get process ID from foreground window")
	}

	return int(processID), nil
}
