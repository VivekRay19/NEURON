//go:build windows
// +build windows

package execution

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// Job Object limits
	JOB_OBJECT_LIMIT_PROCESS_MEMORY      = 0x00000100
	JOB_OBJECT_LIMIT_JOB_MEMORY          = 0x00000200
	JOB_OBJECT_LIMIT_PROCESS_TIME        = 0x00000400
	JOB_OBJECT_LIMIT_ACTIVE_PROCESS      = 0x00000008
	JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE   = 0x00002000
	JOB_OBJECT_LIMIT_BREAKAWAY_OK        = 0x00000800
	JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK = 0x00001000

	// Job Object info classes
	JobObjectExtendedLimitInformation = 9
	JobObjectBasicLimitInformation    = 2
	JobObjectBasicUIRestrictions      = 4
)

// JOBOBJECT_BASIC_LIMIT_INFORMATION mirrors the Windows structure.
type JOBOBJECT_BASIC_LIMIT_INFORMATION struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

// JOBOBJECT_EXTENDED_LIMIT_INFORMATION mirrors the Windows structure.
type JOBOBJECT_EXTENDED_LIMIT_INFORMATION struct {
	BasicLimitInformation JOBOBJECT_BASIC_LIMIT_INFORMATION
	IoInfo                IO_COUNTERS
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// IO_COUNTERS mirrors the Windows structure.
type IO_COUNTERS struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

// WindowsJob wraps a Windows Job Object for process isolation.
type WindowsJob struct {
	handle windows.Handle
	limits ResourceLimits
}

// CreateWindowsJob creates a new Windows Job Object with the specified limits.
func CreateWindowsJob(limits ResourceLimits) (*WindowsJob, error) {
	// Create the job object
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create job object: %w", err)
	}

	job := &WindowsJob{
		handle: handle,
		limits: limits,
	}

	// Configure limits
	if err := job.configureLimits(); err != nil {
		windows.CloseHandle(handle)
		return nil, err
	}

	return job, nil
}

// configureLimits sets the resource limits on the job object.
func (j *WindowsJob) configureLimits() error {
	var limits JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	var err error

	// Basic limits
	limits.BasicLimitInformation.LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	// Memory limits
	if j.limits.MaxMemoryBytes > 0 {
		limits.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_PROCESS_MEMORY | JOB_OBJECT_LIMIT_JOB_MEMORY
		limits.ProcessMemoryLimit = uintptr(j.limits.MaxMemoryBytes)
		limits.JobMemoryLimit = uintptr(j.limits.MaxMemoryBytes)
	}

	// CPU time limit (per process)
	if j.limits.MaxCPUTime > 0 {
		limits.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_PROCESS_TIME
		// Convert to 100-nanosecond intervals (FILETIME format)
		limits.BasicLimitInformation.PerProcessUserTimeLimit = int64(j.limits.MaxCPUTime.Nanoseconds() / 100)
	}

	// Process count limit
	if j.limits.MaxProcesses > 0 {
		limits.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_ACTIVE_PROCESS
		limits.BasicLimitInformation.ActiveProcessLimit = uint32(j.limits.MaxProcesses)
	}

	// Set the limits
	_, err = windows.SetInformationJobObject(
		j.handle,
		JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)),
		uint32(unsafe.Sizeof(limits)),
	)
	return err
}

// AssignProcess assigns a process to the job object.
func (j *WindowsJob) AssignProcess(pid int) error {
	procHandle, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open process %d: %w", pid, err)
	}
	defer windows.CloseHandle(procHandle)

	return windows.AssignProcessToJobObject(j.handle, procHandle)
}

// AssignCurrentProcess assigns the current process to the job object.
func (j *WindowsJob) AssignCurrentProcess() error {
	return windows.AssignProcessToJobObject(j.handle, windows.CurrentProcess())
}

// Close closes the job object, terminating all associated processes.
func (j *WindowsJob) Close() error {
	if j.handle != 0 {
		err := windows.CloseHandle(j.handle)
		j.handle = 0
		return err
	}
	return nil
}

// ExecuteWithJobObject executes a command within a Windows Job Object.
func ExecuteWithJobObject(ctx context.Context, spec ExecutionSpec, limits ResourceLimits) (*ExecutionResult, error) {
	// Create job object
	job, err := CreateWindowsJob(limits)
	if err != nil {
		return nil, fmt.Errorf("create job object: %w", err)
	}
	defer job.Close()

	// Resolve executable
	exePath, err := exec.LookPath(spec.Executable)
	if err != nil {
		return nil, fmt.Errorf("executable not found: %w", err)
	}

	// Prepare working directory
	workingDir := spec.WorkingDir
	if workingDir == "" {
		workingDir, err = os.MkdirTemp("", "neuron-exec-*")
		if err != nil {
			return nil, fmt.Errorf("create working dir: %w", err)
		}
		defer os.RemoveAll(workingDir)
	}

	// Prepare environment
	env := spec.Env
	if len(env) == 0 {
		env = os.Environ()
	}

	// Create command
	cmd := exec.CommandContext(ctx, exePath, spec.Args...)
	cmd.Dir = workingDir
	cmd.Env = env

	// Set up pipes
	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()
	stdinPipe, _ := cmd.StdinPipe()

	// Start process
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start process: %w", err)
	}

	// Assign process to job object
	if err := job.AssignProcess(cmd.Process.Pid); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return nil, fmt.Errorf("assign process to job: %w", err)
	}

	// Write input
	if len(spec.Input) > 0 {
		go func() {
			stdinPipe.Write(spec.Input)
			stdinPipe.Close()
		}()
	} else {
		stdinPipe.Close()
	}

	// Read output
	stdout := make(chan []byte, 1)
	stderr := make(chan []byte, 1)
	errCh := make(chan error, 1)

	maxOutput := int64(10 << 20) // 10 MB default
	if spec.ResourceLimits != nil && spec.ResourceLimits.MaxDiskBytes > 0 {
		maxOutput = spec.ResourceLimits.MaxDiskBytes
	}

	go readLimitedPipe(stdoutPipe, maxOutput, stdout, errCh)
	go readLimitedPipe(stderrPipe, maxOutput, stderr, errCh)

	// Wait for completion
	waitErr := cmd.Wait()

	var stdoutData, stderrData []byte
	select {
	case stdoutData = <-stdout:
	case err := <-errCh:
		if err != nil {
			// Log but continue
		}
	}
	select {
	case stderrData = <-stderr:
	case err := <-errCh:
		if err != nil {
			// Log but continue
		}
	}

	// Determine result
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
		Duration:   0, // Not tracked here
		TimedOut:   timedOut,
		Killed:     killed,
		MemoryUsed: 0,
	}, nil
}

func readLimitedPipe(pipe io.Reader, maxSize int64, out chan<- []byte, errCh chan<- error) {
	buf := make([]byte, 0, maxSize+1)
	tmp := make([]byte, 32*1024)

	for {
		n, err := pipe.Read(tmp)
		if n > 0 {
			if int64(len(buf))+int64(n) > maxSize {
				errCh <- fmt.Errorf("output size limit exceeded")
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

// GetJobMemoryUsage returns the peak memory usage of the job.
func (j *WindowsJob) GetJobMemoryUsage() (uint64, error) {
	var info JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	err := windows.QueryInformationJobObject(
		j.handle,
		JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
		nil,
	)
	if err != nil {
		return 0, err
	}
	return uint64(info.PeakJobMemoryUsed), nil
}

// IsProcessInJob checks if the current process is already in a job.
// This is a simplified implementation that tries to create a job and assign the current process.
// If it fails with ACCESS_DENIED, the process is likely already in a job.
func IsProcessInJob() (bool, error) {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(handle)

	err = windows.AssignProcessToJobObject(handle, windows.CurrentProcess())
	if err != nil {
		// ERROR_ACCESS_DENIED (5) means process is already in a job
		if errno, ok := err.(syscall.Errno); ok && errno == 5 {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// PreventBreakaway configures the job to allow/deny child processes from breaking away.
func (j *WindowsJob) PreventBreakaway(prevent bool) error {
	var info JOBOBJECT_BASIC_LIMIT_INFORMATION
	// First get current limits
	err := windows.QueryInformationJobObject(
		j.handle,
		JobObjectBasicLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
		nil,
	)
	if err != nil {
		return err
	}

	if prevent {
		info.LimitFlags &^= JOB_OBJECT_LIMIT_BREAKAWAY_OK
		info.LimitFlags &^= JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK
	} else {
		info.LimitFlags |= JOB_OBJECT_LIMIT_BREAKAWAY_OK | JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK
	}

	_, err = windows.SetInformationJobObject(
		j.handle,
		JobObjectBasicLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	return err
}

// SetUIRestrictions sets UI restrictions on the job (prevents GUI interaction).
func (j *WindowsJob) SetUIRestrictions(restrictions uint32) error {
	_, err := windows.SetInformationJobObject(
		j.handle,
		JobObjectBasicUIRestrictions,
		uintptr(unsafe.Pointer(&restrictions)),
		uint32(4), // Size of DWORD
	)
	return err
}
