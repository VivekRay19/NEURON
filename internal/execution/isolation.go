package execution

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
)

// ExecutionPolicy defines the policy for executing external processes.
type ExecutionPolicy struct {
	// AllowedExecutables is a list of executable names or paths that are allowed to run.
	// If empty, no external executables are allowed.
	AllowedExecutables []string

	// AllowedExecutableDirs is a list of directories containing allowed executables.
	// Only the executable name is checked against AllowedExecutables.
	AllowedExecutableDirs []string

	// MaxProcesses is the maximum number of concurrent subprocesses.
	MaxProcesses int

	// DefaultTimeout is the default execution timeout.
	DefaultTimeout time.Duration

	// MaxTimeout is the maximum allowed timeout.
	MaxTimeout time.Duration

	// MaxOutputSize is the maximum output size in bytes.
	MaxOutputSize int64

	// DefaultWorkingDir is the default working directory for subprocesses.
	// If empty, a temporary directory is created.
	DefaultWorkingDir string

	// AllowedEnvVars is a list of environment variable names that are passed to subprocesses.
	// If empty, only a minimal safe set is passed.
	AllowedEnvVars []string

	// ResourceLimits are the default resource limits.
	ResourceLimits ResourceLimits
}

// ResourceLimits defines resource limits for subprocess execution.
type ResourceLimits struct {
	// MaxMemoryBytes is the maximum memory in bytes (0 = unlimited).
	MaxMemoryBytes int64

	// MaxCPUTime is the maximum CPU time in seconds (0 = unlimited).
	MaxCPUTime time.Duration

	// MaxProcesses is the maximum number of processes in the job (0 = unlimited).
	MaxProcesses int

	// MaxDiskBytes is the maximum disk usage in bytes for the working directory (0 = unlimited).
	MaxDiskBytes int64
}

// DefaultExecutionPolicy returns a secure default execution policy.
func DefaultExecutionPolicy() *ExecutionPolicy {
	return &ExecutionPolicy{
		MaxProcesses:   4,
		DefaultTimeout: 5 * time.Minute,
		MaxTimeout:     30 * time.Minute,
		MaxOutputSize:  10 << 20, // 10 MB
		AllowedEnvVars: []string{"PATH", "HOME", "USER", "USERPROFILE", "TEMP", "TMP"},
		ResourceLimits: ResourceLimits{},
	}
}

// ExecutionSpec defines how to execute a subprocess.
type ExecutionSpec struct {
	// Executable is the name or path of the executable to run.
	Executable string

	// Args are the command-line arguments.
	Args []string

	// WorkingDir is the working directory.
	// If empty, a temporary directory is created under DefaultWorkingDir.
	WorkingDir string

	// Env is additional environment variables.
	Env []string

	// Timeout is the execution timeout.
	Timeout time.Duration

	// Input is optional input data to pass via stdin.
	Input []byte

	// ResourceLimits overrides the policy's resource limits.
	ResourceLimits *ResourceLimits
}

// ExecutionResult contains the result of a subprocess execution.
type ExecutionResult struct {
	ExitCode   int
	Stdout     []byte
	Stderr     []byte
	Duration   time.Duration
	TimedOut   bool
	Killed     bool
	MemoryUsed int64 // Approximate peak memory in bytes (best effort)
}

// Executor executes subprocesses according to the execution policy.
type Executor struct {
	policy      *ExecutionPolicy
	activeCount int
	activeMu    sync.Mutex
	allowedExes map[string]bool
	allowedDirs []string
}

// NewExecutor creates a new executor with the given policy.
func NewExecutor(policy *ExecutionPolicy) *Executor {
	if policy == nil {
		policy = DefaultExecutionPolicy()
	}

	allowedExes := make(map[string]bool)
	for _, exe := range policy.AllowedExecutables {
		allowedExes[strings.ToLower(exe)] = true
	}

	allowedDirs := make([]string, len(policy.AllowedExecutableDirs))
	copy(allowedDirs, policy.AllowedExecutableDirs)
	for i, dir := range allowedDirs {
		if abs, err := filepath.Abs(dir); err == nil {
			allowedDirs[i] = abs
		}
	}

	return &Executor{
		policy:      policy,
		allowedExes: allowedExes,
		allowedDirs: allowedDirs,
	}
}

// Execute runs a subprocess according to the policy.
// The context can be used to cancel the execution.
func (e *Executor) Execute(ctx context.Context, spec ExecutionSpec) (*ExecutionResult, error) {
	// Validate executable
	exePath, err := e.resolveExecutable(spec.Executable)
	if err != nil {
		return nil, fmt.Errorf("executable validation failed: %w", err)
	}

	// Validate arguments (no shell metacharacters)
	if err := e.validateArgs(spec.Args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	// Check concurrent process limit
	e.activeMu.Lock()
	if e.policy.MaxProcesses > 0 && e.activeCount >= e.policy.MaxProcesses {
		e.activeMu.Unlock()
		return nil, errors.New("maximum concurrent processes reached")
	}
	e.activeCount++
	e.activeMu.Unlock()

	defer func() {
		e.activeMu.Lock()
		e.activeCount--
		e.activeMu.Unlock()
	}()

	// Determine timeout
	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = e.policy.DefaultTimeout
	}
	if e.policy.MaxTimeout > 0 && timeout > e.policy.MaxTimeout {
		timeout = e.policy.MaxTimeout
	}

	// Create context with timeout
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Prepare working directory
	workingDir := spec.WorkingDir
	if workingDir == "" {
		workingDir, err = e.createWorkingDir()
		if err != nil {
			return nil, fmt.Errorf("create working dir: %w", err)
		}
		defer os.RemoveAll(workingDir)
	} else {
		// Validate working directory is within allowed paths
		if err := e.validateWorkingDir(workingDir); err != nil {
			return nil, fmt.Errorf("working dir validation failed: %w", err)
		}
	}

	// Prepare environment
	env := e.prepareEnvironment(spec.Env)

	// Create command
	cmd := exec.CommandContext(execCtx, exePath, spec.Args...)
	cmd.Dir = workingDir
	cmd.Env = env

	// Set up resource limits based on platform
	if spec.ResourceLimits != nil {
		e.applyResourceLimits(cmd, *spec.ResourceLimits)
	} else {
		e.applyResourceLimits(cmd, e.policy.ResourceLimits)
	}

	// Set up pipes
	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()
	stdinPipe, _ := cmd.StdinPipe()

	startTime := time.Now()

	// Start process
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start process: %w", err)
	}

	// Write input if provided
	if len(spec.Input) > 0 {
		go func() {
			stdinPipe.Write(spec.Input)
			stdinPipe.Close()
		}()
	} else {
		stdinPipe.Close()
	}

	// Read output with size limits
	stdout := make(chan []byte, 1)
	stderr := make(chan []byte, 1)
	errCh := make(chan error, 1)

	go e.readLimited(stdoutPipe, e.policy.MaxOutputSize, stdout, errCh)
	go e.readLimited(stderrPipe, e.policy.MaxOutputSize, stderr, errCh)

	// Wait for completion
	waitErr := cmd.Wait()

	duration := time.Since(startTime)

	// Get output
	var stdoutData, stderrData []byte
	select {
	case stdoutData = <-stdout:
	case err := <-errCh:
		if err != nil {
			log.Warn().Err(err).Msg("Error reading stdout")
		}
	}
	select {
	case stderrData = <-stderr:
	case err := <-errCh:
		if err != nil {
			log.Warn().Err(err).Msg("Error reading stderr")
		}
	}

	// Determine exit code
	exitCode := 0
	timedOut := false
	killed := false

	if waitErr != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			timedOut = true
			exitCode = -1
		} else if exitError, ok := waitErr.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
			if ws, ok := exitError.Sys().(syscall.WaitStatus); ok {
				if ws.Signaled() {
					killed = true
				}
			}
		} else {
			return nil, fmt.Errorf("process wait failed: %w", waitErr)
		}
	}

	// Check if process was killed by resource limits
	if killed && e.policy.ResourceLimits.MaxMemoryBytes > 0 {
		// Likely OOM killed
		log.Warn().
			Str("executable", exePath).
			Int("exit_code", exitCode).
			Msg("Process may have been killed by resource limits")
	}

	return &ExecutionResult{
		ExitCode:   exitCode,
		Stdout:     stdoutData,
		Stderr:     stderrData,
		Duration:   duration,
		TimedOut:   timedOut,
		Killed:     killed,
		MemoryUsed: 0, // Would require platform-specific tracking
	}, nil
}

// resolveExecutable finds and validates the executable path.
func (e *Executor) resolveExecutable(executable string) (string, error) {
	if executable == "" {
		return "", errors.New("executable is required")
	}

	// Check if it's an absolute path
	if filepath.IsAbs(executable) {
		// Verify it exists and is executable
		info, err := os.Stat(executable)
		if err != nil {
			return "", fmt.Errorf("executable not found: %w", err)
		}
		if info.IsDir() {
			return "", errors.New("executable is a directory")
		}
		// Check if in allowed directories
		if !e.isPathAllowed(executable) {
			return "", fmt.Errorf("executable path not allowed: %s", executable)
		}
		return executable, nil
	}

	// Check if executable name is explicitly allowed
	exeLower := strings.ToLower(executable)
	if !e.allowedExes[exeLower] {
		return "", fmt.Errorf("executable not in allowed list: %s", executable)
	}

	// Look up in PATH
	path, err := exec.LookPath(executable)
	if err != nil {
		return "", fmt.Errorf("executable not found in PATH: %w", err)
	}

	// Verify the found path is allowed
	if !e.isPathAllowed(path) {
		return "", fmt.Errorf("resolved executable path not allowed: %s", path)
	}

	return path, nil
}

// isPathAllowed checks if a path is within allowed directories.
func (e *Executor) isPathAllowed(path string) bool {
	if len(e.allowedDirs) == 0 {
		// If no allowed dirs configured, allow any (for explicit allowedExes)
		return true
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	for _, allowedDir := range e.allowedDirs {
		rel, err := filepath.Rel(allowedDir, absPath)
		if err != nil {
			continue
		}
		if !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
			return true
		}
	}
	return false
}

// validateArgs checks for dangerous argument patterns.
func (e *Executor) validateArgs(args []string) error {
	for _, arg := range args {
		// Check for shell metacharacters that could indicate injection attempts
		if strings.ContainsAny(arg, "`$|&;<>()") {
			// Allow some common patterns but log warning
			log.Warn().
				Str("arg", arg).
				Msg("Argument contains shell metacharacters")
		}
		// Check for null bytes
		if strings.Contains(arg, "\x00") {
			return fmt.Errorf("argument contains null byte")
		}
	}
	return nil
}

// validateWorkingDir ensures the working directory is safe.
func (e *Executor) validateWorkingDir(dir string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	// If we have a default working dir, enforce it
	if e.policy.DefaultWorkingDir != "" {
		defaultAbs, _ := filepath.Abs(e.policy.DefaultWorkingDir)
		rel, err := filepath.Rel(defaultAbs, absDir)
		if err != nil || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
			return fmt.Errorf("working directory outside allowed root: %s", dir)
		}
	}

	// Check for reserved names on Windows
	if runtime.GOOS == "windows" {
		base := filepath.Base(absDir)
		reserved := []string{"CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9"}
		for _, r := range reserved {
			if strings.EqualFold(base, r) {
				return fmt.Errorf("reserved device name as directory: %s", base)
			}
		}
	}

	return nil
}

// createWorkingDir creates a temporary working directory.
func (e *Executor) createWorkingDir() (string, error) {
	base := e.policy.DefaultWorkingDir
	if base == "" {
		base = os.TempDir()
	}
	return os.MkdirTemp(base, "neuron-exec-*")
}

// prepareEnvironment builds the environment for the subprocess.
func (e *Executor) prepareEnvironment(additional []string) []string {
	allowed := make(map[string]bool)
	for _, v := range e.policy.AllowedEnvVars {
		allowed[strings.ToUpper(v)] = true
	}

	env := []string{}
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 && allowed[strings.ToUpper(parts[0])] {
			env = append(env, e)
		}
	}

	// Add additional env vars (validated)
	for _, envVar := range additional {
		parts := strings.SplitN(envVar, "=", 2)
		if len(parts) == 2 {
			// Only allow if in allowed list or if we're permissive
			if allowed[strings.ToUpper(parts[0])] || len(e.policy.AllowedEnvVars) == 0 {
				env = append(env, envVar)
			}
		}
	}

	return env
}

// applyResourceLimits applies resource limits to the command.
// Platform-specific implementation.
func (e *Executor) applyResourceLimits(cmd *exec.Cmd, limits ResourceLimits) {
	if runtime.GOOS == "windows" {
		e.applyWindowsLimits(cmd, limits)
	} else {
		e.applyUnixLimits(cmd, limits)
	}
}

// applyWindowsLimits applies resource limits using Windows Job Objects.
func (e *Executor) applyWindowsLimits(cmd *exec.Cmd, limits ResourceLimits) {
	// Windows Job Object setup would go here
	// For now, we document the capability
	if limits.MaxMemoryBytes > 0 || limits.MaxProcesses > 0 {
		log.Debug().
			Int64("max_memory", limits.MaxMemoryBytes).
			Int("max_processes", limits.MaxProcesses).
			Msg("Windows Job Object limits requested (not fully implemented)")
	}
}

// applyUnixLimits applies resource limits using setrlimit/cgroups.
func (e *Executor) applyUnixLimits(cmd *exec.Cmd, limits ResourceLimits) {
	// Unix rlimit/cgroups setup would go here
	if limits.MaxMemoryBytes > 0 || limits.MaxCPUTime > 0 {
		log.Debug().
			Int64("max_memory", limits.MaxMemoryBytes).
			Dur("max_cpu_time", limits.MaxCPUTime).
			Msg("Unix resource limits requested (not fully implemented)")
	}
}

// readLimited reads from a pipe with a size limit.
func (e *Executor) readLimited(pipe io.Reader, maxSize int64, out chan<- []byte, errCh chan<- error) {
	var buf []byte
	if maxSize > 0 {
		buf = make([]byte, 0, maxSize+1)
	} else {
		buf = make([]byte, 0, 1<<20) // 1MB default
	}

	tmp := make([]byte, 32*1024)
	for {
		n, err := pipe.Read(tmp)
		if n > 0 {
			if maxSize > 0 && int64(len(buf))+int64(n) > maxSize {
				errCh <- fmt.Errorf("output size limit exceeded (%d bytes)", maxSize)
				buf = buf[:maxSize]
				out <- buf
				return
			}
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			if err.Error() != "EOF" {
				errCh <- err
			}
			out <- buf
			return
		}
	}
}

// ExecutionPolicyFromConfig creates an ExecutionPolicy from configuration.
func ExecutionPolicyFromConfig(config map[string]string) *ExecutionPolicy {
	policy := DefaultExecutionPolicy()

	if v, ok := config["max_processes"]; ok {
		fmt.Sscanf(v, "%d", &policy.MaxProcesses)
	}
	if v, ok := config["default_timeout"]; ok {
		if d, err := time.ParseDuration(v); err == nil {
			policy.DefaultTimeout = d
		}
	}
	if v, ok := config["max_timeout"]; ok {
		if d, err := time.ParseDuration(v); err == nil {
			policy.MaxTimeout = d
		}
	}
	if v, ok := config["max_output_size"]; ok {
		fmt.Sscanf(v, "%d", &policy.MaxOutputSize)
	}
	if v, ok := config["allowed_executables"]; ok {
		policy.AllowedExecutables = strings.Split(v, ",")
		for i := range policy.AllowedExecutables {
			policy.AllowedExecutables[i] = strings.TrimSpace(policy.AllowedExecutables[i])
		}
	}
	if v, ok := config["allowed_executable_dirs"]; ok {
		policy.AllowedExecutableDirs = strings.Split(v, ",")
		for i := range policy.AllowedExecutableDirs {
			policy.AllowedExecutableDirs[i] = strings.TrimSpace(policy.AllowedExecutableDirs[i])
		}
	}
	if v, ok := config["allowed_env_vars"]; ok {
		policy.AllowedEnvVars = strings.Split(v, ",")
		for i := range policy.AllowedEnvVars {
			policy.AllowedEnvVars[i] = strings.TrimSpace(policy.AllowedEnvVars[i])
		}
	}
	if v, ok := config["max_memory_bytes"]; ok {
		fmt.Sscanf(v, "%d", &policy.ResourceLimits.MaxMemoryBytes)
	}
	if v, ok := config["max_cpu_time"]; ok {
		if d, err := time.ParseDuration(v); err == nil {
			policy.ResourceLimits.MaxCPUTime = d
		}
	}
	if v, ok := config["max_processes_limit"]; ok {
		fmt.Sscanf(v, "%d", &policy.ResourceLimits.MaxProcesses)
	}

	return policy
}
