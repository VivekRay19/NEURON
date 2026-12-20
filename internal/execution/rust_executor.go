package execution

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ProtocolVersion is the version of the NEURON local runtime protocol.
// This must match the protocol version implemented by the Rust runtime.
const ProtocolVersion = 1

// maxRustResponseBytes bounds the maximum size of a single response line
// from the Rust runtime. Prevents unbounded memory allocation.
const maxRustResponseBytes = 10 * 1024 * 1024 // 10 MB

// maxRustRequestBytes bounds the maximum size of a single request line.
const maxRustRequestBytes = 10 * 1024 * 1024 // 10 MB

// rustRequest is a request sent to the Rust runtime via stdin.
// Field names must match the Rust runtime's serde attributes exactly:
// protocol_version, request_id, task_id, operation, payload.
type rustRequest struct {
	ProtocolVersion int            `json:"protocol_version"`
	RequestID       string         `json:"request_id"`
	TaskID          string         `json:"task_id"`
	Operation       string         `json:"operation"`
	Payload         map[string]any `json:"payload"`
}

// rustResponse is a response received from the Rust runtime via stdout.
// Field names must match the Rust runtime's serde attributes exactly:
// protocol_version, request_id, task_id, status, result, error.
type rustResponse struct {
	ProtocolVersion int            `json:"protocol_version"`
	RequestID       string         `json:"request_id"`
	TaskID          string         `json:"task_id"`
	Status          string         `json:"status"`
	Result          map[string]any `json:"result,omitempty"`
	Error           string         `json:"error"`
}

// RustExecutor implements TaskExecutor for Rust runtime tasks.
// It communicates with the Rust runtime executable via a bounded JSON-lines
// protocol over stdin/stdout.
type RustExecutor struct {
	mu          sync.RWMutex
	running     map[string]context.CancelFunc
	executable  string
	healthCheck func() bool
}

// NewRustExecutor creates a new Rust executor.
func NewRustExecutor() *RustExecutor {
	return &RustExecutor{
		running:     make(map[string]context.CancelFunc),
		executable:  "",
		healthCheck: nil,
	}
}

// NewRustExecutorWithBinary creates a Rust executor with an explicit binary path.
func NewRustExecutorWithBinary(binaryPath string) *RustExecutor {
	return &RustExecutor{
		running:     make(map[string]context.CancelFunc),
		executable:  binaryPath,
		healthCheck: nil,
	}
}

// RuntimeID returns the unique identifier for this executor's runtime.
func (e *RustExecutor) RuntimeID() string {
	return "rust"
}

// RuntimeVersion returns the version of this executor's runtime.
func (e *RustExecutor) RuntimeVersion() string {
	return "0.1.0"
}

// Cancel signals the executor to cancel any ongoing execution for the given task.
func (e *RustExecutor) Cancel(taskID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, ok := e.running[taskID]; ok {
		cancel()
		return nil
	}
	return fmt.Errorf("task %s not running", taskID)
}

// SupportedTaskTypes returns the task types this executor can handle.
func (e *RustExecutor) SupportedTaskTypes() []string {
	return []string{
		"rust_vector_sum",
		"rust_vector_dot",
		"rust_vector_scale",
	}
}

// FindRustExecutable attempts to find the Rust runtime executable.
// It checks environment variable, common locations, and PATH.
func FindRustExecutable() (string, error) {
	// Check environment variable override
	envPath := os.Getenv("NEURON_RUST_RUNTIME")
	if envPath == "" {
		// Backward-compatible fallback
		envPath = os.Getenv("NEXUS_RUST_RUNTIME")
	}
	if envPath != "" {
		if _, err := os.Stat(envPath); err == nil {
			return envPath, nil
		}
	}

	// Determine executable name based on OS
	exeName := "neuron-rust-runtime"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}

	// Check common locations
	var paths []string
	switch runtime.GOOS {
	case "windows":
		paths = []string{
			filepath.Join("runtimes", "rust", "target", "release", exeName),
			filepath.Join("runtimes", "rust", "target", "debug", exeName),
			filepath.Join("bin", exeName),
		}
	case "darwin":
		paths = []string{
			filepath.Join("runtimes", "rust", "target", "release", exeName),
			filepath.Join("runtimes", "rust", "target", "debug", exeName),
			filepath.Join("bin", exeName),
			"/usr/local/bin/" + exeName,
			"/opt/homebrew/bin/" + exeName,
		}
	default: // linux and others
		paths = []string{
			filepath.Join("runtimes", "rust", "target", "release", exeName),
			filepath.Join("runtimes", "rust", "target", "debug", exeName),
			filepath.Join("bin", exeName),
			"/usr/local/bin/" + exeName,
			"/usr/bin/" + exeName,
		}
	}

	for _, p := range paths {
		absPath, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if _, err := os.Stat(absPath); err == nil {
			return absPath, nil
		}
	}

	// Check PATH
	if path, err := exec.LookPath(exeName); err == nil {
		return path, nil
	}

	return "", fmt.Errorf("Rust runtime executable not found")
}

// HealthCheck verifies the Rust runtime is available and functional.
func (e *RustExecutor) HealthCheck(ctx context.Context) error {
	executable, err := e.resolveExecutable()
	if err != nil {
		return fmt.Errorf("runtime unavailable: %w", err)
	}

	// Run health check command
	cmdCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, executable, "--health")
	cmd.Env = getControlledRustEnv()

	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	// Parse health check response
	var health struct {
		Runtime  string `json:"runtime"`
		Version  string `json:"version"`
		Protocol int    `json:"protocol"`
	}
	if err := json.Unmarshal(output, &health); err != nil {
		return fmt.Errorf("invalid health check response: %w", err)
	}

	if health.Runtime != "rust" {
		return fmt.Errorf("unexpected runtime: %s", health.Runtime)
	}
	if health.Protocol != ProtocolVersion {
		return fmt.Errorf("protocol version mismatch: runtime=%d, expected=%d", health.Protocol, ProtocolVersion)
	}

	return nil
}

// Execute runs a Rust runtime task and returns the result.
func (e *RustExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error) {
	startTime := time.Now()

	// Check if task type is supported
	supported := false
	for _, t := range e.SupportedTaskTypes() {
		if t == req.TaskType {
			supported = true
			break
		}
	}
	if !supported {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusUnsupported,
			Error:           fmt.Sprintf("unsupported task type: %s", req.TaskType),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Check if context is already cancelled before doing any work
	if ctx.Err() != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusCancelled,
			Error:           "task cancelled",
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Resolve executable
	executable, err := e.resolveExecutable()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("runtime unavailable: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Parse payload
	var payload map[string]any
	if len(req.Payload) > 0 {
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusFailed,
				Error:           fmt.Sprintf("failed to parse payload: %v", err),
				ExecutionTimeMs: time.Since(startTime).Milliseconds(),
			}, nil
		}
	}
	if payload == nil {
		payload = make(map[string]any)
	}

	// Build request
	rustReq := rustRequest{
		ProtocolVersion: ProtocolVersion,
		RequestID:       req.TaskID,
		TaskID:          req.TaskID,
		Operation:       req.TaskType,
		Payload:         payload,
	}

	// Check if task is already running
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

	// Create cancellable context
	taskCtx, cancel := context.WithCancel(ctx)
	e.running[req.TaskID] = cancel
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.running, req.TaskID)
		e.mu.Unlock()
		cancel()
	}()

	// Apply timeout if specified
	if req.Timeout > 0 {
		var timeoutCancel context.CancelFunc
		taskCtx, timeoutCancel = context.WithTimeout(taskCtx, time.Duration(req.Timeout)*time.Millisecond)
		defer timeoutCancel()
	}

	// Start the Rust runtime process
	cmd := exec.CommandContext(taskCtx, executable)
	cmd.Env = getControlledRustEnv()

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create stdin pipe: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create stdout pipe: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to create stderr pipe: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	if err := cmd.Start(); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to start runtime: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	// Write request to stdin
	requestJSON, err := json.Marshal(rustReq)
	if err != nil {
		cmd.Process.Kill()
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to marshal request: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	if len(requestJSON) > maxRustRequestBytes {
		cmd.Process.Kill()
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("request too large: %d bytes (max %d)", len(requestJSON), maxRustRequestBytes),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}

	requestJSON = append(requestJSON, '\n')
	if _, err := stdin.Write(requestJSON); err != nil {
		cmd.Process.Kill()
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to write request: %v", err),
			ExecutionTimeMs: time.Since(startTime).Milliseconds(),
		}, nil
	}
	stdin.Close()

	// Concurrently drain stdout and stderr to prevent pipe deadlocks.
	// stdoutResp carries the captured response line; stderrResp carries diagnostic output.
	type pipeResult struct {
		data []byte
		err  error
	}
	stdoutCh := make(chan pipeResult, 1)
	stderrCh := make(chan pipeResult, 1)
	doneCh := make(chan struct{}, 1)

	// Read stdout with a bounded reader and timeout (enforces maxRustResponseBytes).
	// Prevents indefinite blocking if the process writes without a newline.
	go func() {
		defer func() { doneCh <- struct{}{} }()
		reader := bufio.NewReader(io.LimitReader(stdout, maxRustResponseBytes))
		data, err := reader.ReadBytes('\n')
		stdoutCh <- pipeResult{data: data, err: err}
	}()

	// Read stderr with a bounded reader (enforces 64 KB diagnostic limit).
	go func() {
		defer func() { doneCh <- struct{}{} }()
		data, err := io.ReadAll(io.LimitReader(stderr, 64*1024))
		stderrCh <- pipeResult{data: data, err: err}
	}()

	// Wait for either process completion, cancellation, or pipe results.
	processDone := make(chan error, 1)
	go func() {
		processDone <- cmd.Wait()
	}()

	var responseLine []byte
	var stderrBytes []byte
	var waitErr error
	readComplete := false

	for !readComplete {
		select {
		case <-taskCtx.Done():
			// Cancellation or timeout: terminate the process and drain pipes.
			cmd.Process.Kill()
			<-processDone // Ensure process is reaped

			// Wait for pipe reader goroutines to finish with a timeout.
			doneTimeout := time.After(5 * time.Second)
			for i := 0; i < 2; i++ {
				select {
				case <-doneCh:
					// Goroutine finished
				case <-doneTimeout:
					// Goroutine still blocked; force close pipes to unblock.
					stdout.Close()
					stderr.Close()
				}
			}

			// Drain any remaining pipe output.
			select {
			case r := <-stdoutCh:
				if responseLine == nil {
					responseLine = r.data
				}
			default:
			}
			select {
			case r := <-stderrCh:
				stderrBytes = r.data
			default:
			}

			if taskCtx.Err() == context.DeadlineExceeded {
				return &TaskExecutionResult{
					TaskID:          req.TaskID,
					Status:          ExecutionStatusTimeout,
					Error:           "execution timed out",
					ExecutionTimeMs: time.Since(startTime).Milliseconds(),
				}, nil
			}
			return &TaskExecutionResult{
				TaskID:          req.TaskID,
				Status:          ExecutionStatusCancelled,
				Error:           "task cancelled",
				ExecutionTimeMs: time.Since(startTime).Milliseconds(),
			}, nil

		case waitErr = <-processDone:
			// Process has exited. Collect pipe results.
			select {
			case r := <-stdoutCh:
				responseLine = r.data
			case <-time.After(5 * time.Second):
				// Pipe reader blocked; force close to unblock.
				stdout.Close()
			}
			select {
			case r := <-stderrCh:
				stderrBytes = r.data
			case <-time.After(5 * time.Second):
				stderr.Close()
			}
			readComplete = true

		case r := <-stdoutCh:
			responseLine = r.data
			// Don't mark complete yet - wait for process exit too.

		case r := <-stderrCh:
			stderrBytes = r.data
			// Don't mark complete yet - wait for process exit too.
		}
	}

	executionTimeMs := time.Since(startTime).Milliseconds()

	// Check response size limit: if ReadBytes hit the LimitReader boundary
	// without finding a newline, the response was truncated (oversized).
	if len(responseLine) >= maxRustResponseBytes {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("response too large: exceeds %d byte limit", maxRustResponseBytes),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Parse response
	var rustResp rustResponse
	if err := json.Unmarshal(responseLine, &rustResp); err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to parse response: %v\nstderr: %s", err, string(stderrBytes)),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Validate protocol version
	if rustResp.ProtocolVersion != ProtocolVersion {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("protocol version mismatch: response=%d, expected=%d", rustResp.ProtocolVersion, ProtocolVersion),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Validate request ID matches
	if rustResp.RequestID != req.TaskID {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("request ID mismatch: response=%s, expected=%s", rustResp.RequestID, req.TaskID),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Validate task ID matches
	if rustResp.TaskID != req.TaskID {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("task ID mismatch: response=%s, expected=%s", rustResp.TaskID, req.TaskID),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Check response status
	if rustResp.Status != "success" {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("runtime error: %s", rustResp.Error),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Check process exit code
	if waitErr != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("runtime exited with error: %v\nstderr: %s", waitErr, string(stderrBytes)),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	// Marshal result
	resultBytes, err := json.Marshal(rustResp.Result)
	if err != nil {
		return &TaskExecutionResult{
			TaskID:          req.TaskID,
			Status:          ExecutionStatusFailed,
			Error:           fmt.Sprintf("failed to marshal result: %v", err),
			ExecutionTimeMs: executionTimeMs,
		}, nil
	}

	return &TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          ExecutionStatusSuccess,
		Result:          resultBytes,
		ExecutionTimeMs: executionTimeMs,
	}, nil
}

// resolveExecutable returns the path to the Rust runtime executable.
func (e *RustExecutor) resolveExecutable() (string, error) {
	if e.executable != "" {
		if _, err := os.Stat(e.executable); err == nil {
			return e.executable, nil
		}
	}
	return FindRustExecutable()
}

// getControlledRustEnv returns a restricted environment for Rust execution.
// Only allowlisted environment variables are passed through.
func getControlledRustEnv() []string {
	allowlist := map[string]bool{
		"PATH":     true,
		"HOME":     true,
		"USER":     true,
		"USERNAME": true,
		"TEMP":     true,
		"TMP":      true,
		"TMPDIR":   true,
		"LANG":     true,
		"LC_ALL":   true,
		"LC_CTYPE": true,
	}

	env := []string{}
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 && allowlist[parts[0]] {
			env = append(env, e)
		}
	}

	// Ensure PATH is always present
	hasPath := false
	for _, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			hasPath = true
			break
		}
	}
	if !hasPath {
		if path := os.Getenv("PATH"); path != "" {
			env = append(env, "PATH="+path)
		}
	}

	return env
}
