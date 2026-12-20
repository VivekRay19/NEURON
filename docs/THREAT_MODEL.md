# NEURON Threat Model

## Overview

This document identifies the security boundaries and realistic threats for the NEURON Distributed Computing Platform. NEURON operates as a coordinator-worker system where a central coordinator distributes computational tasks to worker nodes over a local network (typically Wi-Fi LAN). Application adapters define workloads that are planned, validated, and executed through the worker pool.

## Security Boundaries

### 1. Coordinator â†” Worker Communication
- **Boundary**: gRPC over TCP (currently plaintext)
- **Threats**: Eavesdropping, tampering, worker impersonation, coordinator spoofing, replay attacks
- **Trust Assumption**: Workers and coordinator run on physically separate machines on a trusted LAN

### 2. Coordinator â†” Dashboard (HTTP/WebSocket)
- **Boundary**: HTTP/JSON and WebSocket over TCP (currently unauthenticated)
- **Threats**: Unauthorized administrative access, CSRF, XSS, information disclosure
- **Trust Assumption**: Dashboard accessed from local browser on coordinator machine or LAN

### 3. Adapter â†” Runtime â†” Scheduler
- **Boundary**: In-process Go calls (adapters registered in coordinator binary)
- **Threats**: Malicious adapter code, privilege escalation, resource exhaustion
- **Trust Assumption**: Adapters are built into the coordinator binary or explicitly registered

### 4. Worker Task Execution
- **Boundary**: Go process executing task handlers (in-process or external)
- **Threats**: Arbitrary code execution, filesystem access, resource exhaustion, process escape
- **Trust Assumption**: Task handlers are trusted built-in code or explicitly registered adapters

### 5. Asset/Dependency Cache
- **Boundary**: Local filesystem cache with content-addressed storage
- **Threats**: Path traversal, symlink attacks, archive bombs, hash collision, cache poisoning
- **Trust Assumption**: Assets originate from trusted adapter manifests

### 6. Process Management (M11)
- **Boundary**: Local process supervisor starting coordinator/worker binaries
- **Threats**: Arbitrary command execution, privilege escalation, process injection
- **Trust Assumption**: Local access only, binaries are trusted

---

## Threat Analysis

### Network Threats

| ID | Attack Scenario | Impact | Existing Protection | New Protection (M13) | Remaining Limitation |
|----|-----------------|--------|---------------------|----------------------|----------------------|
| N1 | Unauthorized worker joins cluster using shared auth token | Worker can lease tasks, submit results, access cluster state | Shared auth token (Bearer) in gRPC metadata | mTLS with certificate-based worker identity; enrollment with one-time pairing codes; token rotation | Requires PKI setup; not mitigated if pairing code is intercepted |
| N2 | Fake coordinator advertised via mDNS | Workers connect to attacker, leak auth token, execute malicious tasks | None (mDNS is unauthenticated) | Coordinator certificate pinned/fingerprinted during enrollment; workers verify coordinator identity | Requires initial trusted enrollment; TOFU model |
| N3 | Authentication token theft (network sniffing, logs, memory) | Attacker impersonates any worker or coordinator | Token in gRPC metadata (plaintext) | TLS encrypts traffic; mTLS binds identity to certificate; short-lived enrollment tokens | Token still exists for API compatibility; migration path needed |
| N4 | Man-in-the-middle on gRPC | Task payload/result tampering, lease hijacking | None | TLS with certificate validation; mTLS prevents impersonation | Requires valid CA or pinned certificates |
| N5 | Replay of stale gRPC requests | Duplicate task execution, lease renewal bypass | Lease IDs, sequence numbers | TLS record layer prevents replay; lease fencing with sequence numbers | Application-level replay still possible if TLS session compromised |
| N6 | Unauthorized dashboard access | Full cluster control, process management, workload submission | None (no auth) | Session-based authentication with roles (Admin/Operator/Viewer); CSRF protection; secure cookies | Local-only by default; LAN access requires HTTPS |
| N7 | Worker impersonation via spoofed WorkerId | Access other worker's tasks, submit results as another | WorkerId in request body; auth token shared | mTLS binds gRPC connection to certificate identity; worker ID must match certificate SAN | Requires certificate provisioning |

### Application and Adapter Threats

| ID | Attack Scenario | Impact | Existing Protection | New Protection (M13) | Remaining Limitation |
|----|-----------------|--------|---------------------|----------------------|----------------------|
| A1 | Malicious adapter registered in coordinator | Full Go code execution in coordinator process | Adapters built into binary or explicitly registered | Adapter trust model: explicit enable/disable; permission profiles; capability validation | In-process adapters have full coordinator privileges; no sandbox |
| A2 | Malformed adapter manifest | Validation bypass, confusing metadata | Manifest validation (required fields, reverse-DNS ID) | Strict manifest schema; capability/permission declaration; version compatibility check | Cannot prevent logic bugs in adapter implementation |
| A3 | Malformed workload plan | Invalid tasks, resource exhaustion, dependency cycles | Plan validation (unique task IDs, acyclic DAG, resource validation) | Hard resource requirement enforcement; dependency execution gating; payload size limits | DAG validation exists but not execution-gated in M12 |
| A4 | Arbitrary command execution via adapter | Full host compromise if adapter launches processes | No external process execution in M12 | Execution policy: allowlisted executables; validated paths; no shell; resource limits; working directory isolation | Windows Job Objects provide process controls but not full sandbox |
| A5 | Malicious task payload | Exploit handler bugs, resource exhaustion | Handler-specific parsing | Payload size limits; schema validation per task type; timeout enforcement | Depends on handler implementation quality |
| A6 | Unauthorized file access via adapter | Read/write arbitrary host files | Asset cache uses safeJoin with base directory | Path canonicalization; enforced cache boundaries; no absolute paths in payloads; archive extraction hardening | In-process adapters can still access process filesystem |
| A7 | Oversized workload input | DoS via memory/disk exhaustion | Max asset size (512 MiB default) | Configurable per-adapter and global limits; streaming validation; request body limits | Large legitimate workloads may need higher limits |
| A8 | Dependency substitution (TOCTOU) | Wrong asset used after validation | SHA-256 verification at resolve time | Content-addressed cache; immutable cached files; verification before task eligibility | Race window between verification and worker access (mitigated by cache immutability) |
| A9 | Malicious archive extraction (ZIP slip) | Arbitrary file write outside cache | None in M12 | Archive extraction with path validation; size limits; no symlinks; safe extraction library | ZIP not yet used in M12; preparation for future |
| A10 | Unauthorized result modification | Corrupted aggregation, silent data corruption | Lease fencing, sequence numbers | mTLS binds submission to worker identity; result integrity via TLS | Aggregation runs in coordinator (trusted) |

### Host and Worker Threats

| ID | Attack Scenario | Impact | Existing Protection | New Protection (M13) | Remaining Limitation |
|----|-----------------|--------|---------------------|----------------------|----------------------|
| H1 | Compromised worker (malicious binary or hijacked process) | Submit fake results, leak task data, attack coordinator | Lease validation, auth token | mTLS identity; per-worker permissions; lease fencing; audit logging | Cannot fully prevent malicious worker behavior; detection via audit |
| H2 | Malicious coordinator (compromised binary) | Control all workers, steal data, execute arbitrary code | None (coordinator is trusted root) | Coordinator binary integrity verification; reproducible builds; audit log tamper-evidence | Fundamental trust anchor; requires secure deployment |
| H3 | Worker accesses another worker's files | Data leakage, interference | Task isolation in coordinator queue | No cross-worker filesystem access; per-task working directories; asset cache isolation | In-process execution shares process memory |
| H4 | Workload consumes excessive CPU/memory | DoS, starve other tasks | Worker reports utilization; max concurrent tasks | Hard resource limits via cgroups/Job Objects; task timeouts; OOM kill policy | Windows Job Objects provide limits but not hard guarantees |
| H5 | Process escaping execution boundaries | Host compromise from task subprocess | No external subprocesses in M12 | Job Objects / cgroups; restricted environment; no shell; validated executable paths | Windows Job Objects are not a full security sandbox |
| H6 | Stolen worker credentials (certificate/key) | Persistent impersonation | Auth token rotation not implemented | Certificate rotation; short-lived enrollment tokens; revocation; CRL/OCSP | Requires PKI infrastructure; revocation latency |
| H7 | Compromised adapter attempts privileged operations | Escalation to coordinator privileges | Adapter runs in-process | Permission model: least privilege; capability checks at enforcement points | In-process = full trust; true isolation requires separate process |

### Storage Threats

| ID | Attack Scenario | Impact | Existing Protection | New Protection (M13) | Remaining Limitation |
|----|-----------------|--------|---------------------|----------------------|----------------------|
| S1 | Authentication secrets exposed in SQLite | Offline token theft, credential reuse | Auth token in config/env, not DB | Secrets not stored in DB; certificate/key files with OS protection (DPAPI); password hashes only | DPAPI Windows-only; file perms on Linux |
| S2 | Database corruption | Data loss, inconsistent state | WAL mode, foreign keys, single connection | Integrity checks on startup; backup/restore; atomic migrations | SQLite not designed for concurrent writers |
| S3 | Unsafe artifact paths in job_artifacts | Path traversal on artifact retrieval | Primary key (job_id, name) | Path validation on artifact store/retrieve; canonical names | Artifacts stored as BLOBs, not filesystem paths |
| S4 | Symlink/junction path traversal in asset cache | Escape cache directory | safeJoin prevents traversal in base dir | Cache uses content-addressed paths (no user input); symlink checks on write; no symlinks in cache | Windows junctions require explicit check |
| S5 | Malformed checkpoint data | Handler crash, state corruption | Size limit (1MB), sequence validation | Checkpoint schema validation; size limits; version checking | In-process handler trust |
| S6 | Unauthorized access to cached assets | Data leakage between workloads | Cache keyed by SHA-256 (content address) | Per-workload asset resolution; workers only receive staged asset paths; no direct cache access | Shared cache = shared access if same digest |

---

## Trust Model

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                      TRUSTED COMPUTING BASE                      â”‚
â”œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¤
â”‚  Coordinator Process (Go binary)                                â”‚
â”‚  â”œâ”€â”€ gRPC Server (TLS/mTLS)                                     â”‚
â”‚  â”œâ”€â”€ HTTP Server (AuthZ, sessions)                              â”‚
â”‚  â”œâ”€â”€ Scheduler / Task Queue / Lease Manager                     â”‚
â”‚  â”œâ”€â”€ Aggregator / Activity Log                                  â”‚
â”‚  â”œâ”€â”€ Adapter Registry (explicitly registered adapters)          â”‚
â”‚  â”œâ”€â”€ Workload Runtime (in-process)                              â”‚
â”‚  â”œâ”€â”€ Asset Cache (content-addressed, validated)                 â”‚
â”‚  â”œâ”€â”€ Process Manager (local supervisor, loopback-only)          â”‚
â”‚  â””â”€â”€ SQLite Database (WAL, single writer)                       â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
          â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
          â–¼                   â–¼                   â–¼
    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
    â”‚ Worker A â”‚        â”‚ Worker B â”‚        â”‚ Worker C â”‚
    â”‚ (mTLS)   â”‚        â”‚ (mTLS)   â”‚        â”‚ (mTLS)   â”‚
    â”‚ Task     â”‚        â”‚ Task     â”‚        â”‚ Task     â”‚
    â”‚ Runner   â”‚        â”‚ Runner   â”‚        â”‚ Runner   â”‚
    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
          â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
          â–¼                   â–¼                   â–¼
    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
    â”‚ Adapter  â”‚        â”‚ Adapter  â”‚        â”‚ Adapter  â”‚
    â”‚ (trusted)â”‚        â”‚ (trusted)â”‚        â”‚ (trusted)â”‚
    â”‚ in-proc  â”‚        â”‚ in-proc  â”‚        â”‚ in-proc  â”‚
    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Trust Assumptions
1. **Coordinator binary is authentic** â€” deployed via secure channel, integrity verified
2. **Adapter code is trusted** â€” built into coordinator or explicitly registered by admin
3. **Worker enrollment is authorized** â€” user physically approves new workers
4. **LAN is physically secured** â€” Wi-Fi with WPA2/3, no rogue APs
5. **Administrator machine is secure** â€” dashboard accessed from trusted device
6. **Time is roughly synchronized** â€” for certificate validity, lease expiration

### Not Protected Against
- Compromised coordinator binary (root of trust)
- Malicious in-process adapter (full Go privileges)
- Physical access to coordinator machine
- Insider threats with admin credentials
- Side-channel attacks (timing, cache)
- Quantum-resistant cryptography (uses standard TLS 1.2/1.3)

---

## M13 Mitigation Summary

| Area | Key Controls |
|------|--------------|
| **Transport** | TLS 1.2+ for all remote gRPC/HTTP; mTLS for workerâ†”coordinator; certificate pinning/enrollment |
| **Worker Identity** | X.509 certificates bound to worker registration; enrollment with one-time codes; revocation |
| **Dashboard Auth** | Session cookies (HttpOnly, Secure, SameSite); bcrypt password hashing; CSRF tokens; role-based access |
| **API Authorization** | Middleware on all routes; Admin/Operator/Viewer roles; WebSocket auth |
| **Adapter Trust** | Explicit enable/disable; permission profiles; capability validation at enforcement points |
| **Execution Isolation** | Windows Job Objects / Linux cgroups; allowlisted executables; no shell; resource limits; timeouts |
| **Filesystem** | Content-addressed cache; safe path joining; archive extraction hardening; size limits |
| **Resource Enforcement** | Hard requirements for CPU/memory/GPU; scheduler rejects ineligible workers; task limits |
| **Persistence** | Workload state in SQLite; reconciliation on restart; no duplicate aggregation |
| **Secrets** | No secrets in DB; DPAPI/keyring for local keys; env vars for tokens; audit log exclusion |
| **Audit Logging** | Structured security events; tamper-evident append-only; role-separated access |

---

## Residual Risk Acceptance

The following risks are acknowledged and accepted for M13:

1. **In-process adapter trust** â€” Adapters run in the coordinator process with full Go privileges. True isolation requires out-of-process execution (future milestone).
2. **Windows Job Object limitations** â€” Provides process tree control and resource limits but is not a security sandbox. Malicious code can still escape via kernel exploits.
3. **mDNS spoofing** â€” Mitigated by certificate verification during enrollment, but initial discovery is unauthenticated.
4. **Certificate management complexity** â€” Local CA or self-signed with TOFU requires manual steps. Automated certificate management is future work.
5. **No hardware attestation** â€” Worker identity based on certificate possession, not TPM/secure enclave.
6. **Audit log integrity** â€” Append-only file in same trust domain as coordinator. External log shipping for tamper evidence is future work.

---

## References

- [NIST SP 800-53](https://csrc.nist.gov/publications/detail/sp/800-53/rev-5/final) â€” Security controls
- [OWASP Top 10](https://owasp.org/www-project-top-ten/) â€” Web application risks
- [STRIDE](https://docs.microsoft.com/en-us/azure/security/develop/threat-modeling-tool-threats) â€” Threat modeling methodology
- [Go TLS Best Practices](https://go.dev/doc/security) â€” crypto/tls configuration
