# M23 Security Architecture

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Status**: IN PROGRESS (Foundation Complete)

---

## Overview

NEURON M23 extends the existing M13 security infrastructure to support polyglot runtime execution. This document describes the security measures applied to each runtime, process isolation strategies, and security policies.

---

## Security Principles

1. **Fail Closed**: Security violations never trigger insecure fallback
2. **Least Privilege**: Runtimes receive only necessary resources and permissions
3. **Defense in Depth**: Multiple layers of security controls
4. **Honest Reporting**: Never claim security features that don't exist
5. **Process Isolation**: Runtimes execute in separate processes

---

## Process Isolation

### Isolation Model

Each runtime executes in a separate operating system process:

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                    Worker Agent (Go)                     â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”â”‚
â”‚  â”‚              Executor Registry                       â”‚â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                           â”‚
                           â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚              Process Spawn (exec.CommandContext)         â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
           â”‚               â”‚               â”‚
           â–¼               â–¼               â–¼
    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
    â”‚Go Runtime â”‚   â”‚Python     â”‚   â”‚Rust       â”‚
    â”‚(in-proc)  â”‚   â”‚Runtime    â”‚   â”‚Runtime    â”‚
    â”‚           â”‚   â”‚(subproc)  â”‚   â”‚(subproc)  â”‚
    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Isolation Guarantees

| Guarantee | Implementation |
|-----------|----------------|
| Memory Isolation | Separate OS processes |
| Resource Limits | Timeout enforcement |
| Environment Control | Allowlisted environment variables |
| File Access Control | Controlled working directories |
| Network Isolation | No direct network access from runtimes |

### Important Distinction

**Process isolation is NOT operating system sandboxing.**

- Process isolation prevents direct memory access between processes
- Process isolation does NOT prevent:
  - File system access (unless restricted)
  - Network access (unless restricted)
  - Resource exhaustion (unless limited)
  - Privilege escalation (unless sandboxed)

For true sandboxing, see WebAssembly evaluation (future work).

---

## Runtime-Specific Security

### Go Runtime (In-Process)

**Security Model**: Memory safe, garbage collected

| Measure | Implementation |
|---------|----------------|
| Memory Safety | Go garbage collector |
| Type Safety | Static typing |
| Concurrency Safety | Goroutine channels |
| No Unsafe Code | Avoid `unsafe` package |

**Risk Level**: LOW - Go's memory safety prevents most common vulnerabilities

---

### Python Runtime

**Security Model**: Static runner, no code interpolation

| Measure | Implementation |
|---------|----------------|
| No Code Interpolation | Static runner script, JSON config via stdin |
| Custom Modules Disabled | Disabled by default, explicit opt-in required |
| No Auto-Install | No pip install from workload payloads |
| Controlled Environment | Allowlisted environment variables |
| Timeout Enforcement | Context deadlines |

**Security Restrictions**:
```python
# Custom module execution requires explicit authorization
if framework not in ("auto", "onnxruntime", "pytorch", "tensorflow") and not allow_custom_modules:
    raise SecurityError("Custom module execution disabled by default")
```

**Risk Level**: MEDIUM - Python's dynamic nature requires careful controls

---

### Rust Runtime

**Security Model**: Memory safe, bounded protocol

| Measure | Implementation |
|---------|----------------|
| Memory Safety | Rust ownership system |
| No External Dependencies | Standard library only |
| Bounded Protocol | Max 10 MB request/response |
| Input Validation | All inputs validated |
| No File Access | No file system operations |
| No Network Access | No network operations |
| Controlled Environment | Allowlisted environment variables |

**Protocol Security**:
```rust
const MAX_INPUT_VALUES: usize = 1_000_000; // 1M values max per request

// Validate all inputs before computation
for v in arr {
    match v.as_f64() {
        Some(n) if n.is_finite() => sum += n,
        _ => return error_response(req, "all values must be finite numbers"),
    }
}
```

**Risk Level**: LOW - Rust's memory safety and bounded protocol prevent most attacks

---

### Blender Runtime

**Security Model**: Process isolation, controlled arguments

| Measure | Implementation |
|---------|----------------|
| Process Isolation | Separate process |
| Controlled Arguments | No shell interpolation |
| Timeout Enforcement | Context deadlines |
| Output Validation | Verify output files |

**Risk Level**: MEDIUM - Blender executes Python scripts internally

---

### FFmpeg Runtime

**Security Model**: Process isolation, controlled arguments

| Measure | Implementation |
|---------|----------------|
| Process Isolation | Separate process |
| Controlled Arguments | No shell interpolation |
| Timeout Enforcement | Context deadlines |
| Output Validation | Verify output files |

**Risk Level**: MEDIUM - FFmpeg processes untrusted media files

---

## Environment Variable Control

### Allowlisted Variables

Only these environment variables are passed to runtime processes:

```
PATH
HOME
USER
USERNAME
TEMP
TMP
TMPDIR
LANG
LC_ALL
LC_CTYPE
```

### Excluded Variables

Sensitive variables are NEVER passed:
- `neuron_AUTH_TOKEN`
- `neuron_CREDENTIAL`
- `DATABASE_URL`
- `API_KEY`
- `SECRET`
- Any variable containing "TOKEN", "KEY", "SECRET", "PASSWORD"

---

## Input Validation

### Payload Validation

All task payloads are validated before execution:

```go
// Validate JSON payload
var payload map[string]any
if err := json.Unmarshal(req.Payload, &payload); err != nil {
    return error("invalid payload")
}

// Validate required fields
if payload["model_file"] == "" {
    return error("model_file is required")
}
```

### Path Validation

Input paths are validated to prevent traversal:

```go
// Resolve to absolute path
absPath, err := filepath.Abs(path)
if err != nil {
    return error("invalid path")
}

// Verify within allowed directory
if !strings.HasPrefix(absPath, allowedDir) {
    return error("path outside allowed directory")
}
```

---

## Output Validation

### Artifact Verification

All output artifacts are verified:

```go
// Verify output file exists
if _, err := os.Stat(outputFile); err != nil {
    return error("output file not created")
}

// Verify SHA256 checksum
checksum, err := calculateSHA256(outputFile)
if checksum != expectedChecksum {
    return error("checksum mismatch")
}
```

### Result Validation

Task results are validated before acceptance:

```go
// Validate result JSON
var result map[string]any
if err := json.Unmarshal(resultBytes, &result); err != nil {
    return error("invalid result")
}

// Validate required fields
if result["status"] != "success" {
    return error("task did not succeed")
}
```

---

## Security Event Logging

### Logged Events

| Event | Severity | Information Logged |
|-------|----------|-------------------|
| Security violation | CRITICAL | User, action, reason |
| Authentication failure | WARNING | User, source IP |
| Authorization failure | WARNING | User, resource, action |
| Asset integrity failure | ERROR | Asset ID, expected/actual hash |
| Timeout violation | WARNING | Task ID, timeout value |
| Cancellation request | INFO | Task ID, requester |

### Log Format

```json
{
  "timestamp": "2026-12-20T12:00:00Z",
  "severity": "WARNING",
  "event": "authorization_failure",
  "user": "worker-1",
  "action": "execute_task",
  "resource": "task-123",
  "reason": "insufficient permissions"
}
```

---

## TLS/mTLS Security

### Current Status

**IMPORTANT**: TLS support is CONFIGURED but NOT ENABLED by default.

| Configuration | Default | Description |
|---------------|---------|-------------|
| TLS Enabled | false | Transport layer security |
| mTLS Required | false | Mutual TLS authentication |
| Certificate Validation | true | Verify server/client certificates |

### Enabling TLS

TLS must be explicitly enabled via configuration:

```yaml
security:
  tls:
    enabled: true
    cert_file: /path/to/cert.pem
    key_file: /path/to/key.pem
    ca_file: /path/to/ca.pem
```

### TLS Not Enabled by Default

**Do not assume TLS is active.** Check configuration before claiming TLS protection.

---

## Security Violations

### Fail-Closed Policy

Security violations NEVER trigger insecure fallback:

```go
if err.IsSecurityViolation() {
    // Never retry, never fallback, never bypass
    return RecoveryLevelSafeFailure
}
```

### Violation Types

| Violation | Response |
|-----------|----------|
| Unauthorized access | Fail closed, no retry |
| Forbidden operation | Fail closed, no retry |
| Permission denied | Fail closed, no retry |
| TLS verification failure | Fail closed, no retry |
| Asset ownership violation | Fail closed, no retry |
| SHA256 mismatch | Fail closed, no retry |
| Trust policy violation | Fail closed, no retry |

---

## Security Testing Requirements

### Unit Tests

- [x] Error classification for security violations
- [x] Recovery level for security violations
- [x] Fail-closed behavior verification

### Integration Tests (Future)

- [ ] Authentication failure handling
- [ ] Authorization failure handling
- [ ] TLS verification failure handling
- [ ] Asset integrity failure handling

### Not Tested (M23 Foundation)

- [ ] Multi-machine security validation
- [ ] Penetration testing
- [ ] Security audit

---

## Known Security Limitations

### Process Isolation Limitations

1. **File System Access**: Runtimes can access file system unless restricted
2. **Resource Exhaustion**: No CPU/memory limits enforced (future work)
3. **Privilege Escalation**: No sandboxing (future work)

### Python Runtime Limitations

1. **Custom Modules**: Can be enabled with explicit authorization
2. **Pickle Deserialization**: Rejected for PyTorch, but other frameworks may allow
3. **Dependency Installation**: Must be pre-provisioned

### General Limitations

1. **No Hardware Sandboxing**: GPU access not isolated
2. **No Network Isolation**: Runtimes may have network access
3. **No Resource Limits**: CPU/memory limits not enforced

---

## Future Security Enhancements

### Planned for Future Milestones

1. **WebAssembly Sandbox**: True sandboxing for untrusted code
2. **Resource Limits**: CPU/memory/disk limits per task
3. **Network Isolation**: Firewall rules for runtime processes
4. **Hardware Isolation**: GPU memory isolation
5. **Security Audit**: Third-party security assessment
6. **Penetration Testing**: Regular security testing

---

## References

- M23 Polyglot Architecture: `M23_POLYGLOT_ARCHITECTURE.md`
- M23 Recovery Design: `M23_RECOVERY_DESIGN.md`
- M23 Execution Contract: `M23_EXECUTION_CONTRACT.md`
- M13 Security Documentation: `docs/security.md`

