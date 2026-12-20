# NEURON Execution Isolation

## Overview

This document describes the execution isolation mechanisms in NEURON for running workloads securely. M13 introduces a structured approach to isolating task execution based on trust levels and workload requirements.

## Execution Models

### 1. In-Process Execution (Trusted Built-ins)

Built-in workload handlers execute directly in the worker's Go process:

| Workload | Handler | Trust Level |
|----------|---------|-------------|
| Monte Carlo Pi | `internal/compute/pi` | System (built-in) |
| Mandelbrot | `internal/compute/mandelbrot` | System (built-in) |
| Batch Text Analysis | `examples/adapters/batch-text-analysis` | Trusted (example) |

**Characteristics:**
- Runs in same OS process as worker agent
- Full access to worker's memory and file descriptors
- No syscall filtering or syscall interception
- No resource limits beyond Go runtime
- Highest performance, lowest overhead

**Security Assumption:** Code is fully trusted (shipped with NEURON or explicitly registered by admin).

### 2. External Process Execution (Future/Controlled)

For untrusted workloads requiring external binaries:

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Worker Agent (Go process)                                   â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”‚
â”‚  â”‚ Execution Manager                                      â”‚  â”‚
â”‚  â”‚  â€¢ Validates executable against allowlist             â”‚  â”‚
â”‚  â”‚  â€¢ Prepares isolated working directory                â”‚  â”‚
â”‚  â”‚  â€¢ Sets up resource limits (cgroups/Job Objects)      â”‚  â”‚
â”‚  â”‚  â€¢ Launches process with sanitized environment        â”‚  â”‚
â”‚  â”‚  â€¢ Monitors resource usage                            â”‚  â”‚
â”‚  â”‚  â€¢ Enforces timeout                                   â”‚  â”‚
â”‚  â”‚  â€¢ Captures stdout/stderr with size limits            â”‚  â”‚
â”‚  â”‚  â€¢ Terminates process tree on completion/cancellation â”‚  â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

## Execution Policy

### Allowed Executables

Executables must be explicitly allowlisted:

```yaml
# Coordinator config
execution:
  allowed_executables:
    - blender
    - python3
    - node
  allowed_executable_dirs:
    - /opt/neuron/bin
    - /usr/local/bin
  max_processes: 4
  default_timeout: 5m
  max_timeout: 30m
  max_output_size: 10MB
```

### Validation Rules

1. **No Shell Interpretation**: Arguments passed directly to `exec.Command`, never through shell
2. **Path Validation**: Executable must be in allowlisted directories OR explicitly named
3. **Argument Sanitization**: Null bytes rejected; metacharacters logged but not blocked
4. **Working Directory**: Per-task temp directory under configured root
5. **Environment**: Minimal allowlisted variables (`PATH`, `HOME`, `TEMP`, `TMP`)

### Resource Limits

| Limit | Mechanism | Enforcement |
|-------|-----------|-------------|
| Memory | cgroups (Linux) / Job Objects (Windows) | Hard limit; process killed on exceed |
| CPU Time | cgroups / Job Objects | Process throttled/killed |
| Process Count | cgroups / Job Objects | Fork bomb prevention |
| Disk | Working dir quota (future) | Best effort |
| Timeout | Context + process kill | Hard kill on expiry |
| Output Size | Pipe buffer limits | Truncation at 10MB |

## Windows Implementation (Job Objects)

### Job Object Configuration

```go
func (j *WindowsJob) configureLimits() error {
    limits := JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
        BasicLimitInformation: JOBOBJECT_BASIC_LIMIT_INFORMATION{
            LimitFlags: JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
        },
    }
    
    if j.limits.MaxMemoryBytes > 0 {
        limits.BasicLimitInformation.LimitFlags |= 
            JOB_OBJECT_LIMIT_PROCESS_MEMORY | JOB_OBJECT_LIMIT_JOB_MEMORY
        limits.ProcessMemoryLimit = uintptr(j.limits.MaxMemoryBytes)
        limits.JobMemoryLimit = uintptr(j.limits.MaxMemoryBytes)
    }
    
    if j.limits.MaxCPUTime > 0 {
        limits.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_PROCESS_TIME
        limits.BasicLimitInformation.PerProcessUserTimeLimit = 
            int64(j.limits.MaxCPUTime.Nanoseconds() / 100)
    }
    
    if j.limits.MaxProcesses > 0 {
        limits.BasicLimitInformation.LimitFlags |= JOB_OBJECT_LIMIT_ACTIVE_PROCESS
        limits.BasicLimitInformation.ActiveProcessLimit = uint32(j.limits.MaxProcesses)
    }
    
    return windows.SetInformationJobObject(...)
}
```

### Key Properties

- **KILL_ON_JOB_CLOSE**: All processes in job terminated when job handle closed
- **PROCESS_MEMORY**: Per-process virtual memory limit
- **JOB_MEMORY**: Total commit charge for all processes in job
- **PROCESS_TIME**: Total user-mode CPU time per process
- **ACTIVE_PROCESS**: Maximum concurrent processes in job
- **BREAKAWAY_OK**: Child processes can escape job (disabled by default)

### Limitations

**Job Objects are NOT a full security sandbox.** They provide:
- âœ… Process tree containment
- âœ… Resource quotas (memory, CPU, process count)
- âœ… Automatic cleanup on job close
- âŒ No filesystem isolation
- âŒ No network isolation
- âŒ No syscall filtering
- âŒ Vulnerable to kernel exploits
- âŒ GUI processes can still interact with desktop (unless UI restrictions set)

**Do not rely on Job Objects for untrusted code execution.** They are a resource management tool, not a security boundary.

## Unix Implementation (cgroups v2)

### Planned Architecture

```go
type CgroupV2Manager struct {
    cgroupRoot string
}

func (m *CgroupV2Manager) CreateCgroup(name string, limits ResourceLimits) (string, error) {
    // 1. Create cgroup directory
    // 2. Write memory.max, cpu.max, pids.max, io.max
    // 3. Return cgroup path
}

func (m *CgroupV2Manager) AttachProcess(cgroupPath string, pid int) error {
    // Write PID to cgroup.procs
}
```

### Resource Controllers

| Resource | cgroup File | Units |
|----------|-------------|-------|
| Memory | `memory.max` | bytes |
| CPU | `cpu.max` | microseconds/period |
| Processes | `pids.max` | count |
| I/O | `io.max` | bytes/sec |

### Requirements

- cgroups v2 unified hierarchy
- Root or delegated cgroup permissions
- Systemd-run or similar for non-root delegation

## Task Execution Flow

```
1. Worker receives LeaseTask response
   â†“
2. Validate task type supported
   â†“
3. Resolve handler (in-process or external)
   â†“
4. Create execution context with timeout
   â†“
5. If external:
     a. Validate executable against policy
     b. Create isolated working directory
     c. Apply resource limits (Job Object/cgroup)
     c. Launch process with sanitized env
   â†“
6. Stream stdout/stderr with size limits
   â†“
7. Wait for completion or timeout
   â†“
8. On timeout: kill process tree
   â†“
9. Collect exit code, stdout, stderr
   â†“
10. SubmitResult to coordinator
```

## Security Boundaries

### Current (M13)

| Component | Isolation | Notes |
|-----------|-----------|-------|
| Built-in handlers | None (in-process) | Trusted code only |
| Worker process | OS process | Standard OS isolation |
| Coordinator | OS process | Standard OS isolation |
| Database | SQLite file | File permissions |
| Asset cache | Directory | OS file permissions |
| Network | TLS/mTLS | Encrypted, authenticated |

### Future (M14+)

| Feature | Isolation | Target |
|---------|-----------|--------|
| Out-of-process adapters | gRPC + separate process | Untrusted adapters |
| Container execution | Container runtime (Docker/containerd) | Untrusted workloads |
| VM execution | Lightweight VM (Firecracker/Cloud Hypervisor) | High-risk workloads |
| WASM runtime | Wasmtime/Wasmer | Portable sandboxed execution |

## Configuration Reference

### Coordinator Flags

```bash
# Execution policy
--exec-allowed-executables="blender,python3,node"
--exec-allowed-dirs="/opt/neuron/bin,/usr/local/bin"
--exec-max-processes=4
--exec-default-timeout=5m
--exec-max-timeout=30m
--exec-max-output=10MB

# Resource defaults
--exec-default-memory=512MB
--exec-default-cpu=1.0
--exec-default-disk=1GB
```

### Worker Flags

```bash
# Inherits from coordinator config via gRPC
# Local overrides (requires admin permission):
--exec-allowed-executables=""
--exec-allowed-dirs=""
```

### Environment Variables

```bash
# Secure defaults - never set these in production
neuron_EXEC_INSECURE_ALLOW_ALL=false  # DEV ONLY
neuron_EXEC_DISABLE_LIMITS=false      # DEV ONLY
```

## Threat Model for Execution

| Threat | Current Mitigation | Future Mitigation |
|--------|-------------------|-------------------|
| Malicious in-process handler | Code review, trusted registry | Signed adapters, capability-based security |
| Malicious external binary | Allowlist, no shell, resource limits | Container/VM isolation, syscall filtering |
| Fork bomb | Job Object/cgroup process limits | Same |
| Memory exhaustion | Job Object/cgroup memory limits | Same + container memory limits |
| CPU starvation | Job Object/cgroup CPU limits | Same + container CPU shares |
| Filesystem escape | SafeJoin, content-addressed cache | Container filesystem namespace |
| Network abuse | No network by default | Container network namespace |
| Privilege escalation | No setuid, no capabilities | Container user namespace |

## Testing Execution Isolation

### Unit Tests

```go
func TestExecutorAllowedExecutable(t *testing.T) {
    policy := execution.ExecutionPolicyFromConfig(map[string]string{
        "allowed_executables": "echo,cat",
    })
    exe := execution.NewExecutor(policy)
    
    // Allowed
    result, err := exe.Execute(ctx, execution.ExecutionSpec{
        Executable: "echo",
        Args: []string{"hello"},
    })
    assert.NoError(t, err)
    
    // Not allowed
    _, err = exe.Execute(ctx, execution.ExecutionSpec{
        Executable: "rm",
        Args: []string{"-rf", "/"},
    })
    assert.Error(t, err)
}
```

### Integration Tests

```go
func TestExternalProcessResourceLimits(t *testing.T) {
    // Test memory limit enforcement
    // Test CPU limit enforcement
    // Test timeout enforcement
    // Test process tree cleanup
}
```

### Adversarial Tests

```go
func TestPathTraversalBlocked(t *testing.T) {
    // ../etc/passwd
    // /absolute/path
    // C:\Windows\System32
}

func TestShellInjectionBlocked(t *testing.T) {
    // echo hello; rm -rf /
    // $(cat /etc/passwd)
    // `id`
}

func TestArchiveExtractionSafe(t *testing.T) {
    // Zip slip
    // Symlink traversal
    // Absolute paths in archive
}
```

## Monitoring & Observability

### Metrics

| Metric | Description |
|--------|-------------|
| `neuron_execution_duration_seconds` | Task execution time |
| `neuron_execution_memory_bytes` | Peak memory usage |
| `neuron_execution_cpu_seconds` | CPU time consumed |
| `neuron_execution_total` | Total executions |
| `neuron_execution_failed` | Failed executions |
| `neuron_execution_timeout` | Timeout kills |
| `neuron_execution_oom` | OOM kills |

### Audit Events

- External process launched (executable, args, limits)
- Resource limit exceeded (memory, CPU, processes)
- Timeout kill
- OOM kill
- Process tree cleanup

## Best Practices

### For Administrators

1. **Minimize allowlisted executables** - Only what's needed
2. **Use dedicated directories** - `/opt/neuron/bin` not `/usr/bin`
3. **Set conservative defaults** - Lower limits, increase as needed
4. **Monitor resource usage** - Alert on OOM/timeout spikes
5. **Audit executable changes** - Track allowlist modifications

### For Adapter Developers

1. **Prefer in-process handlers** - When code is trusted
2. **Request minimal resources** - CPU/memory only what's needed
3. **Handle timeouts gracefully** - Check context cancellation
4. **Limit output size** - Stream large results, don't buffer
5. **Validate inputs** - Never trust task payload blindly

## Troubleshooting

### Common Issues

| Symptom | Cause | Resolution |
|---------|-------|------------|
| "executable not in allowed list" | Binary not allowlisted | Add to allowlist or use allowed dir |
| "process killed: memory limit" | Exceeded memory limit | Increase limit or optimize code |
| "process killed: CPU time limit" | Exceeded CPU quota | Increase limit or optimize |
| "timeout waiting for process" | Hard timeout reached | Increase timeout or optimize |
| "output size limit exceeded" | Stdout/stderr > 10MB | Reduce logging or increase limit |

### Debugging

```bash
# Enable debug logging
neuron_LOG_LEVEL=debug

# Check job object/cgroup stats
# Windows: Use Process Explorer
# Linux: cat /sys/fs/cgroup/neuron/.../memory.current
```

## Compliance Notes

- **No arbitrary code execution** - All executables must be pre-approved
- **No shell access** - Workers never invoke shell
- **Resource accounting** - All usage tracked and auditable
- **Isolation by default** - External processes always limited
- **Fail closed** - Limits enforced even on error paths
