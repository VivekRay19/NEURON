# M19 Asset Pipeline Audit

**Date**: December 2026  
**Repository**: https://github.com/VivekRay19/NEURON.git  
**Latest Commit**: d517c4c5498079b97aed9bec285a27b4ef265a4e

---

## Executive Summary

The M19 asset transfer implementation has significant integration gaps that prevent genuine distributed execution. The core architecture exists but critical components are misconfigured or incomplete.

---

## Confirmed Defects

### 1. Worker Uses gRPC Address for HTTP Asset Requests (CRITICAL)
**Location**: `internal/worker/asset_transfer.go` lines 125, 304
- **Issue**: `WorkerAssetManager` uses `coordinatorAddr` (gRPC address like `localhost:50051`) to construct HTTP URLs
- **Example**: `fmt.Sprintf("%s/api/assets/download/%s", strings.TrimSuffix(m.coordinatorAddr, "/"), artifact.Sha256)` produces `localhost:50051/api/assets/download/...`
- **Impact**: Remote workers cannot reach asset service; no HTTP scheme; wrong port

### 2. Worker Upload Uses Raw HTTP Body Instead of Multipart (CRITICAL)
**Location**: `internal/worker/asset_transfer.go` lines 303-343
- **Issue**: `uploadAsset` sends raw file body with metadata in headers
- **Server expects**: `multipart/form-data` with fields (task_id, lease_id, name, sha256, content_type, size, file)
- **Code comment admits**: "For simplicity, we'll use a simple POST with the file as body. In production, use multipart/form-data"
- **Impact**: Upload fails silently or with 400 errors; no lease validation on upload

### 3. TLS Configuration Ignored (CRITICAL)
**Location**: `internal/worker/asset_transfer.go` lines 49-50
- **Issue**: `// TODO: Configure TLS if needed` followed by `_ = tlsConfig`
- **Impact**: No HTTPS support; certificate verification disabled; insecure for LAN deployments

### 4. Authentication Mismatch (CRITICAL)
**Location**: `internal/dashboard/http.go` lines 1093-1107, `internal/worker/asset_transfer.go` line 314
- **Issue**: Worker sends `Authorization: Bearer <token>` but dashboard handler:
  - First checks for session cookie (browser auth)
  - Falls back to Bearer token but uses it as worker ID directly
  - Falls back to "unknown" worker ID
- **Impact**: Worker identity not properly established; lease validation uses wrong worker ID; "unknown" worker cannot own leases

### 5. Host Input Asset Registration Missing (HIGH)
**Location**: No implementation
- **Issue**: No API for host to register input files before workload submission
- **Current**: Adapter planning uses local paths; worker tries to download from coordinator but files never uploaded
- **Impact**: Remote workers cannot access input files; Blender scenes, FFmpeg media, Python scripts not transferred

### 6. Portable Asset References Not Connected (HIGH)
**Location**: `internal/desktop/service.go` SubmitWorkload, adapter planning
- **Issue**: Workload submission doesn't register host input assets; PortableTaskSpec.Input.Artifacts not populated with stable references
- **Impact**: Task creation doesn't include asset references; workers have nothing to download

### 7. Asset Database Deduplication Flaw (MEDIUM)
**Location**: `internal/coordinator/asset_store.go` line 453
- **Issue**: `INSERT OR REPLACE` with SHA256 as primary key overwrites job/task associations when identical content reused
- **Impact**: Asset ownership lost when same file used by multiple jobs

### 8. Output Artifact Ownership Validation Weak (MEDIUM)
**Location**: `internal/coordinator/scheduler.go` SubmitResult
- **Issue**: Verifies asset exists but doesn't fully validate worker/lease ownership chain
- **Impact**: Stale workers could attach artifacts to newer task attempts

### 9. Coordinator HTTP Binding Limited to Loopback (MEDIUM)
**Location**: `internal/process/manager.go` line 185
- **Issue**: HTTP listener defaults to `127.0.0.1:8080`
- **Impact**: Remote workers cannot reach asset service on LAN

### 10. Large File Transfer Not Implemented (MEDIUM)
**Location**: `internal/dashboard/http.go` line 1056 (100MB memory limit), `internal/worker/asset_transfer.go`
- **Issue**: `ParseMultipartForm(100 << 20)` buffers in memory; no streaming for large media files
- **Impact**: Blender scenes, video files, model files may exceed memory limits

---

## Root Causes Summary

| Defect | Root Cause |
|--------|------------|
| gRPC vs HTTP address | Single coordinator address config; no separate HTTP endpoint config |
| Raw upload vs multipart | Placeholder implementation; comment says "In production, use multipart/form-data" |
| TLS ignored | Placeholder `_ = tlsConfig`; no HTTP transport configuration |
| Auth mismatch | Dashboard uses session/CSRF; worker uses Bearer token; no dedicated M2M auth |
| Host input registration | No API exists; adapter planning uses local paths only |
| Portable refs not connected | SubmitWorkload doesn't register assets; PortableTaskSpec not populated |
| DB deduplication | `INSERT OR REPLACE` on content-addressed key loses ownership metadata |
| HTTP loopback binding | Process manager hardcodes `127.0.0.1:8080` |

---

## Implementation Decisions

### 1. Separate Coordinator Endpoints
- Add `HTTPListenAddr` and `AssetServiceURL` to coordinator config
- Worker config gets `AssetServiceURL` (separate from gRPC `CoordinatorAddr`)
- Advertise asset service URL in worker registration/heartbeat

### 2. Multipart Upload Protocol
- Worker: Implement proper `multipart/form-data` with all required fields
- Server: Keep existing multipart handler (already correct)
- Fields: task_id, lease_id, name, sha256, content_type, size, file

### 3. TLS Implementation
- Configure `http.Transport` with `tls.Config` from worker config
- Support custom CA, client certs, hostname verification
- Reuse existing `LoadTLSConfig()` logic

### 4. Machine-to-Machine Authentication
- Dedicated asset API endpoints with worker token auth (no session/CSRF)
- Validate worker identity via token â†’ worker registry
- Bind authenticated worker ID to lease validation
- Keep dashboard session auth for browser endpoints

### 5. Host Input Asset Registration
- New API: `POST /api/assets/ingest` (authenticated, no lease required)
- Registers file in AssetStore, returns stable asset reference
- SubmitWorkload ingests host files before planning
- PortableTaskSpec populated with asset references

### 6. Portable Asset References
- Host ingestion â†’ asset ID/SHA256 â†’ PortableTaskSpec.Input.Artifacts
- Worker downloads by SHA256, verifies, populates ExecutionRequest.InputArtifacts
- Executors receive resolved local paths

### 7. Asset Database Schema Fix
- Separate blob storage (SHA256 key) from logical asset records (asset_id key)
- Asset records reference blob by SHA256
- Multiple asset records can point to same blob (deduplication without ownership loss)

### 8. LAN Binding
- Coordinator config: `HTTPListenAddr` (default `0.0.0.0:8080` for LAN)
- `AdvertisedAssetURL` for worker discovery (e.g., `http://192.168.1.100:8080`)
- Document firewall requirements

### 9. Large File Streaming
- Worker: Stream upload via `multipart.Writer` with `io.Pipe`
- Server: Stream to disk via `multipart.Reader` (no full memory buffering)
- Configurable max size per endpoint

---

## Test Plan

### Unit Tests
- AssetStore CRUD with deduplication
- WorkerAssetManager download/upload with mock server
- Multipart form construction/parsing
- TLS transport configuration
- M2M authentication middleware

### Integration Tests
- Host ingest â†’ workload submit â†’ worker download â†’ execute â†’ upload â†’ verify
- Blender: real scene file transfer and render
- FFmpeg: real media file transfer and transcode
- Python: real script/dataset transfer and execution
- Multi-worker: different capabilities, cross-machine

### Fault Injection
- Invalid TLS cert
- Wrong lease ID
- Expired lease
- Stale worker
- Corrupted download
- Oversized upload
- Interrupted transfer
- Missing input asset

---

## Files to Modify

### New Files
- `internal/worker/asset_multipart.go` - Multipart upload implementation
- `internal/coordinator/asset_ingest.go` - Host input ingestion API
- `internal/coordinator/asset_auth.go` - M2M authentication middleware

### Modified Files
- `internal/worker/config.go` - Add AssetServiceURL, HTTP endpoint config
- `internal/worker/asset_transfer.go` - Fix HTTP URL, multipart upload, TLS, auth
- `internal/worker/agent.go` - Pass AssetServiceURL to asset manager
- `internal/coordinator/config.go` - Add HTTPListenAddr, AdvertisedAssetURL
- `internal/coordinator/server.go` - Initialize asset ingest handler, M2M auth
- `internal/coordinator/asset_store.go` - Fix deduplication schema
- `internal/coordinator/scheduler.go` - Strengthen output artifact validation
- `internal/dashboard/http.go` - Add M2M auth endpoints, fix LAN binding
- `internal/process/manager.go` - Configurable HTTP listen address
- `internal/desktop/config.go` - Add AssetServiceURL to desktop config
- `internal/desktop/service.go` - Host asset ingestion in SubmitWorkload
- `cmd/worker/main.go` - Parse AssetServiceURL flag
- `cmd/coordinator/main.go` - Parse HTTP listen address flag

---

## Documentation Updates
- `docs/M19_ASSET_PIPELINE_AUDIT.md` (this file)
- `docs/M19_ASSET_TRANSFER_IMPLEMENTATION.md` - Update with final architecture
- `docs/M19_INTEGRATION_AND_BENCHMARK_REPORT.md` - Test results
- `README.md`, `CHANGELOG.md`, `docs/ROADMAP.md`, `docs/MILESTONE_PROGRESS.md` - M24 visibility
