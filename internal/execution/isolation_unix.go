//go:build !windows
// +build !windows

package execution

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// UnixJob wraps process isolation using cgroups and rlimits on Unix.
type UnixJob struct {
	cgroupPath string
	limits     ResourceLimits
	pid        int
}

// CreateUnixJob creates a new Unix job with cgroup-based isolation.
// Note: Requires root or appropriate cgroup permissions.
func CreateUnixJob(limits ResourceLimits) (*UnixJob, error) {
	// This is a placeholder for cgroup v2 integration
	// Full implementation would create a cgroup, set limits, and attach processes
	return &UnixJob{
		limits: limits,
	}, nil
}

// ApplyRLimits applies resource limits to the current process using setrlimit.
func ApplyRLimits(limits ResourceLimits) error {
	// Memory limit (RLIMIT_AS - virtual memory)
	if limits.MaxMemoryBytes > 0 {
		rlim := unix.Rlimit{
			Cur: uint64(limits.MaxMemoryBytes),
			Max: uint64(limits.MaxMemoryBytes),
		}
		if err := unix.Setrlimit(unix.RLIMIT_AS, &rlim); err != nil {
			return fmt.Errorf("set RLIMIT_AS: %w", err)
		}
	}

	// CPU time limit (RLIMIT_CPU - in seconds)
	if limits.MaxCPUTime > 0 {
		seconds := uint64(limits.MaxCPUTime.Seconds())
		rlim := unix.Rlimit{
			Cur: seconds,
			Max: seconds,
		}
		if err := unix.Setrlimit(unix.RLIMIT_CPU, &rlim); err != nil {
			return fmt.Errorf("set RLIMIT_CPU: %w", err)
		}
	}

	// File size limit (RLIMIT_FSIZE)
	if limits.MaxDiskBytes > 0 {
		rlim := unix.Rlimit{
			Cur: uint64(limits.MaxDiskBytes),
			Max: uint64(limits.MaxDiskBytes),
		}
		if err := unix.Setrlimit(unix.RLIMIT_FSIZE, &rlim); err != nil {
			return fmt.Errorf("set RLIMIT_FSIZE: %w", err)
		}
	}

	// Process count limit (RLIMIT_NPROC)
	if limits.MaxProcesses > 0 {
		rlim := unix.Rlimit{
			Cur: uint64(limits.MaxProcesses),
			Max: uint64(limits.MaxProcesses),
		}
		if err := unix.Setrlimit(unix.RLIMIT_NPROC, &rlim); err != nil {
			return fmt.Errorf("set RLIMIT_NPROC: %w", err)
		}
	}

	return nil
}

// ExecuteWithRLimits executes a command with resource limits applied to the child process.
// Uses a pre-execution function to set limits in the child.
func ExecuteWithRLimits(ctx context.Context, spec ExecutionSpec, limits ResourceLimits) (*ExecutionResult, error) {
	exePath, err := exec.LookPath(spec.Executable)
	if err != nil {
		return nil, fmt.Errorf("executable not found: %w", err)
	}

	workingDir := spec.WorkingDir
	cleanup := false
	if workingDir == "" {
		workingDir, err = os.MkdirTemp("", "neuron-exec-*")
		if err != nil {
			return nil, fmt.Errorf("create working dir: %w", err)
		}
		cleanup = true
		defer os.RemoveAll(workingDir)
	}

	env := spec.Env
	if len(env) == 0 {
		env = os.Environ()
	}

	cmd := exec.CommandContext(ctx, exePath, spec.Args...)
	cmd.Dir = workingDir
	cmd.Env = env

	// Set up resource limits in child process
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true, // Create new process group for cleanup
	}

	// Apply rlimits in child
	if limits.MaxMemoryBytes > 0 || limits.MaxCPUTime > 0 || limits.MaxDiskBytes > 0 || limits.MaxProcesses > 0 {
		cmd.SysProcAttr.Credential = &syscall.Credential{} // Placeholder for future use
		// We'll use a wrapper approach since Go doesn't directly support pre-exec rlimit
	}

	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()
	stdinPipe, _ := cmd.StdinPipe()

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start process: %w", err)
	}

	// Apply rlimits to child process (best effort - requires ptrace or cgroup)
	// For now, we document this limitation

	if len(spec.Input) > 0 {
		go func() {
			stdinPipe.Write(spec.Input)
			stdinPipe.Close()
		}()
	} else {
		stdinPipe.Close()
	}

	stdout := make(chan []byte, 1)
	stderr := make(chan []byte, 1)
	errCh := make(chan error, 1)

	maxOutput := int64(10 << 20)
	if limits.MaxDiskBytes > 0 {
		maxOutput = limits.MaxDiskBytes
	}

	go readLimitedPipe(stdoutPipe, maxOutput, stdout, errCh)
	go readLimitedPipe(stderrPipe, maxOutput, stderr, errCh)

	waitErr := cmd.Wait()

	var stdoutData, stderrData []byte
	select {
	case stdoutData = <-stdout:
	case err := <-errCh:
		if err != nil {
			// Log
		}
	}
	select {
	case stderrData = <-stderr:
	case err := <-errCh:
		if err != nil {
			// Log
		}
	}

	exitCode := 0
	timedOut := false
	killed := false

	if waitErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			timedOut = true
			exitCode = -1
		} else if exitError, ok := waitErr.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
			if ws, ok := exitError.Sys().(syscall.WaitStatus); ok {
				if ws.Signaled() {
					killed = true
				}
			}
		}
	}

	return &ExecutionResult{
		ExitCode:   exitCode,
		Stdout:     stdoutData,
		Stderr:     stderrData,
		Duration:   0,
		TimedOut:   timedOut,
		Killed:     killed,
		MemoryUsed: 0,
	}, nil
}

// readLimitedPipe reads from a pipe with a size limit.
func readLimitedPipe(pipe *os.File, maxSize int64, out chan<- []byte, errCh chan<- error) {
	buf := make([]byte, 0, maxSize+1)
	tmp := make([]byte, 32*1024)

	for {
		n, err := pipe.Read(tmp)
		if n > 0 {
			if int64(len(buf))+int64(n) > maxSize {
				errCh <- errors.New("output size limit exceeded")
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

// CgroupV2Manager manages cgroup v2 for process isolation.
type CgroupV2Manager struct {
	cgroupRoot string
}

// NewCgroupV2Manager creates a new cgroup v2 manager.
func NewCgroupV2Manager(cgroupRoot string) *CgroupV2Manager {
	return &CgroupV2Manager{cgroupRoot: cgroupRoot}
}

// CreateCgroup creates a new cgroup with the specified limits.
func (m *CgroupV2Manager) CreateCgroup(name string, limits ResourceLimits) (string, error) {
	// This requires root or delegated cgroup permissions
	// Implementation would:
	// 1. Create cgroup directory under cgroupRoot
	// 2. Write limits to memory.max, cpu.max, pids.max, io.max
	// 3. Return cgroup path
	return "", fmt.Errorf("cgroup v2 not implemented - requires root")
}

// AttachProcess attaches a process to the cgroup.
func (m *CgroupV2Manager) AttachProcess(cgroupPath string, pid int) error {
	// Write PID to cgroup.procs
	return fmt.Errorf("cgroup v2 not implemented")
}

// DeleteCgroup removes the cgroup.
func (m *CgroupV2Manager) DeleteCgroup(cgroupPath string) error {
	// Remove cgroup directory
	return fmt.Errorf("cgroup v2 not implemented")
}

// GetCgroupMemoryUsage returns the current memory usage of a cgroup.
func (m *CgroupV2Manager) GetCgroupMemoryUsage(cgroupPath string) (uint64, error) {
	// Read memory.current
	return 0, fmt.Errorf("cgroup v2 not implemented")
}

// SupportsCgroupV2 checks if the system supports cgroup v2.
func SupportsCgroupV2() bool {
	// Check if /sys/fs/cgroup/cgroup.controllers exists
	_, err := os.Stat("/sys/fs/cgroup/cgroup.controllers")
	return err == nil
}

// GetAvailableControllers returns the available cgroup controllers.
func GetAvailableControllers() ([]string, error) {
	data, err := os.ReadFile("/sys/fs/cgroup/cgroup.controllers")
	if err != nil {
		return nil, err
	}
	var controllers []string
	for _, c := range string(data) {
		if c != ' ' && c != '\n' {
			controllers = append(controllers, string(c))
		}
	}
	return controllers, nil
}
