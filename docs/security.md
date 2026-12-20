# NEURON Security Architecture

## Overview

This document describes the security architecture implemented in M13 for the NEURON Distributed Computing Platform. The security model addresses authentication, authorization, transport security, execution isolation, and audit logging across all system components.

## Transport Security (TLS/mTLS)

### Coordinator-Worker Communication

All remote gRPC communication between workers and the coordinator uses mutual TLS (mTLS):

- **Coordinator**: Presents a server certificate signed by the cluster CA
- **Workers**: Present client certificates signed by the same CA
- **Certificate Validation**: Both sides verify certificate chains, expiration, and hostname/SAN matching
- **Identity Binding**: Worker identity is cryptographically bound to its certificate; a worker cannot spoof another worker's ID

### Configuration

```bash
# Coordinator flags
--tls-enabled=true
--tls-cert-file=/path/to/coordinator.crt
--tls-key-file=/path/to/coordinator.key
--tls-client-ca-file=/path/to/ca.crt
--tls-cert-dir=/path/to/certs
--require-mtls=true
--insecure-dev-mode=false  # Never enable in production
```

### Worker Configuration

```bash
# Worker flags
--tls-cert-file=/path/to/worker.crt
--tls-key-file=/path/to/worker.key
--tls-ca-file=/path/to/ca.crt
--insecure-skip-verify=false  # DEV ONLY
```

### Certificate Enrollment

Workers join the cluster through a secure enrollment process:

1. Administrator generates a one-time pairing code via dashboard or CLI
2. Worker connects to coordinator and presents pairing code
3. Administrator approves enrollment in dashboard
4. Coordinator issues a signed client certificate to the worker
5. Worker uses certificate for all subsequent connections

Pairing codes are:
- Cryptographically random (128-bit entropy)
- Single-use
- Time-limited (default 10 minutes)
- Bound to a specific cluster ID

### Certificate Rotation & Revocation

- Certificates expire after 1 year (configurable)
- Administrators can revoke worker certificates immediately via dashboard
- Revoked certificates are rejected on next connection attempt
- Automatic rotation: workers request new certificates before expiry

## Dashboard Authentication & Authorization

### User Authentication

- **Password Hashing**: bcrypt with cost factor 12
- **Session Management**: Secure, HttpOnly, SameSite=Lax cookies
- **Session TTL**: 24 hours (configurable)
- **CSRF Protection**: Double-submit cookie pattern for state-changing operations
- **Rate Limiting**: 5 failed attempts â†’ 15-minute lockout
- **No Hardcoded Credentials**: Initial admin created during setup

### Role-Based Access Control

| Role | Capabilities |
|------|-------------|
| **Admin** | Full cluster control: worker management, adapter trust, security config, process management, audit log access |
| **Operator** | Workload submission/cancellation, worker monitoring, job history, resource monitoring |
| **Viewer** | Read-only: cluster status, worker list, job history, permitted results |

### Protected Endpoints

| Endpoint | Methods | Required Role |
|----------|---------|---------------|
| `/api/auth/login` | POST | Public |
| `/api/auth/logout` | POST | Authenticated |
| `/api/workloads` | GET/POST | Operator+ |
| `/api/workloads/{id}` | GET | Operator+ |
| `/api/workloads/{id}/cancel` | POST | Operator+ |
| `/api/adapters` | GET | Public |
| `/api/adapters/{id}` | GET | Public |
| `/api/adapters/{id}/discover` | POST | Public |
| `/api/adapters/workloads` | POST | Operator+ |
| `/api/process/*` | POST | Admin |
| `/api/setup/*` | POST | Admin |

## Adapter Trust & Permissions

### Trust Model

Adapters are explicitly trusted by administrators before they can submit workloads:

1. Adapter registers with coordinator (built-in or dynamic)
2. Administrator reviews manifest and capabilities
3. Administrator sets trust level: `untrusted` â†’ `trusted` â†’ `system`
4. Administrator grants specific permissions

### Permission Model

| Permission | Description |
|------------|-------------|
| `submit_workloads` | Submit workload requests |
| `read_app_metadata` | Read application metadata during discovery |
| `read_input_assets` | Access approved input assets |
| `write_output_artifacts` | Write approved output artifacts |
| `remote_execution` | Request remote worker execution |
| `request_cpu` | Request CPU resources |
| `request_memory` | Request memory resources |
| `request_gpu` | Request GPU resources |
| `execute_external_process` | Launch approved external processes |
| `network_access` | Access network resources |

### Enforcement

Permissions are checked at workload submission time and during task execution:
- Workload planner validates requested permissions against adapter grants
- Task executor verifies resource requests don't exceed adapter grants
- External process execution requires explicit `execute_external_process` permission

## Execution Isolation

### In-Process Handlers (Trusted)

Built-in handlers (Pi, Mandelbrot, batch-text-analysis) run in-process within the worker:
- Full Go runtime privileges
- No sandboxing
- Trusted code only

### External Process Execution (Future/Controlled)

For untrusted workloads requiring external processes:

- **Allowlisted Executables**: Only pre-approved binaries
- **Validated Paths**: No shell expansion, absolute paths only
- **Working Directory Isolation**: Per-task temporary directories
- **Environment Sanitization**: Minimal allowlisted variables
- **Resource Limits**: CPU, memory, disk, process count via cgroups/Job Objects
- **Timeout Enforcement**: Hard timeout with process tree kill
- **Output Limits**: Stdout/stderr capped at 10MB

### Windows Job Objects

On Windows, Job Objects provide:
- Process tree management (kill all children on parent exit)
- Memory limits (process and job-wide)
- CPU time limits
- Active process count limits
- UI restrictions (no desktop interaction)

**Limitation**: Job Objects are not a full security sandbox. They provide resource and process control but cannot prevent all escape vectors. True sandboxing requires additional OS-level isolation (containers, VMs).

## Filesystem & Asset Security

### Asset Cache

- **Content-Addressed Storage**: Files stored as `cache_root/<first2>/<sha256>`
- **Integrity Verification**: SHA-256 verified on every access
- **Path Traversal Protection**: `safeJoin` canonicalizes and validates all paths
- **Size Limits**: Default 512MB per asset (configurable)
- **Immutable Cache**: Files never modified after write; atomic rename

### Dependency Staging

Before a task becomes eligible for execution:
1. All input dependencies validated (URL/path + SHA-256)
2. Assets downloaded/verified and placed in content-addressed cache
3. Task marked eligible only after ALL dependencies resolved
4. Workers receive cache paths, not user-supplied paths

### Archive Extraction (Future)

If ZIP/tar support is added:
- Path traversal checks on every entry
- Size limits (compressed + uncompressed)
- File count limits
- No symlinks/hardlinks
- No absolute paths
- Extraction to isolated temporary directory

## Resource Enforcement

### Hard Requirements

Scheduler rejects tasks when workers don't meet hard requirements:
- Minimum CPU cores
- Minimum memory (bytes)
- Required GPU count
- OS/architecture match
- Required capabilities/tags

### Limits

| Resource | Default Limit | Enforcement |
|----------|---------------|-------------|
| Task payload | 32 MB | gRPC max message size |
| Input asset | 512 MB | Asset cache validation |
| Checkpoint | 1 MB | Coordinator validation |
| Task result | 32 MB | gRPC max message size |
| Task timeout | 5 min | Lease duration + context |
| Max output | 10 MB | Executor pipe limits |

## Audit Logging

### Events Logged

| Event | Actor | Details |
|-------|-------|---------|
| Login success/failure | Admin | IP, user agent, reason |
| Session create/revoke | Admin | Session ID, target user |
| Worker enrollment | Worker | Pairing code, cluster ID |
| Worker auth failure | Worker | IP, reason (bad cert, revoked, etc.) |
| Worker cert rotation | Admin | Old/new serial numbers |
| Worker revocation | Admin | Worker ID, reason |
| Adapter registration | Admin | Adapter ID, version |
| Adapter trust change | Admin | Adapter ID, old/new trust level |
| Permission grant/revoke | Admin | Adapter ID, permission |
| Workload submit/cancel | Operator | Workload ID, adapter ID |
| Process start/stop | Admin | Process name, config |
| TLS auth failure | Worker | IP, cert subject, reason |
| FS access denied | Worker | Path, operation |
| Execution policy violation | Worker | Adapter ID, violation |
| Resource limit hit | Worker | Resource, limit, requested |

### Log Format

JSON Lines format with fields:
```json
{
  "event_id": "evt-1797072572671-1a2b3c4d",
  "timestamp": "2026-12-12T10:30:45.123Z",
  "actor": "admin",
  "actor_type": "admin",
  "action": "worker_revoke",
  "target": "worker:worker-1",
  "success": true,
  "reason": "Decommissioned",
  "source_ip": "192.168.1.100"
}
```

### Protection

- Append-only file (never overwritten)
- Stored on separate volume when possible
- Admin-only read access
- Tamper-evident: hash chain (future)

## Security Dashboard

The dashboard includes a **Security** section with:

### Cluster Security
- TLS status (enabled/disabled, certificate expiry)
- Cluster identity fingerprint
- Enrollment status
- Insecure mode warning

### Workers
- Worker ID, authentication status
- Certificate expiry, revocation status
- Last authenticated timestamp

### Adapters
- Adapter ID, version, trust level
- Granted permissions
- Supported execution capabilities

### Sessions
- Active admin sessions
- Last activity, IP, user agent
- Session revocation controls

### Audit Log
- Filterable event stream
- Failed authentication highlights
- Export capability (JSON/CSV)

## Known Limitations

| Area | Limitation | Mitigation |
|------|------------|------------|
| In-process adapters | No sandbox; full Go privileges | Only trusted, reviewed adapters |
| Windows Job Objects | Not a full sandbox | Documented; future container/VM support |
| mDNS spoofing | Initial discovery unauthenticated | Certificate pinning on enrollment |
| Certificate management | Manual CA operations | Future automated PKI |
| Audit log integrity | Local file only | External log shipping (future) |
| No hardware attestation | Worker identity = cert possession | Future TPM/SEV integration |
| Asset cache | No GC/quota | Monitor disk; manual cleanup |
| Dependency staging | No worker-side verification | Coordinator verifies before eligibility |

## Threat Model Summary

See [THREAT_MODEL.md](THREAT_MODEL.md) for detailed threat analysis covering:
- Network threats (MITM, spoofing, replay)
- Adapter threats (malicious code, privilege escalation)
- Host/worker threats (compromise, resource exhaustion)
- Storage threats (secret exposure, path traversal)

## Compliance Considerations

- **No sensitive data in logs**: Passwords, tokens, keys never logged
- **Encryption at rest**: TLS for network; SQLite encryption not yet implemented
- **Key management**: Certificates/keys stored with OS protection (DPAPI on Windows)
- **Access control**: RBAC with least privilege defaults
- **Audit trail**: Comprehensive security event logging
