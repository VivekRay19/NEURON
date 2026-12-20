# M19 Asset Transfer Implementation Plan

**Date**: December 2026  
**Repository**: https://github.com/VivekRay19/NEURON.git  
**Current Commit**: 4328b2a459402c3038adeed406d120d5d151eca6

---

## Current Architecture Analysis

### Existing Asset Infrastructure

#### 1. AssetCache (`pkg/adapter/assets.go`)
- Content-addressed cache: files stored as `<root>/<first 2 hex chars>/<sha256>`
- Supports local paths (relative to baseDir) and remote URLs (http/https/file)
- SHA256 verification before and after caching
- Size validation
- Path traversal protection via `safeJoin`
- Download with size limits and redirect protection

#### 2. Input/Output Types (`pkg/adapter/workload.go`)
- `InputDependency`: Name, URL/Path, SHA256, SizeBytes, Required, ContentType
- `OutputArtifact`: Name, Format, SHA256, EstimatedSizeBytes, Required
- `PortableTaskSpec.InputContract.Artifacts`: `[]InputArtifact` with Name, SHA256, SizeBytes, ContentType, Required
- `PortableTaskSpec.OutputContract.Artifacts`: `[]OutputArtifact` with Name, Format, SHA256, EstimatedSizeBytes, Required
- Protobuf conversions exist for all types

#### 3. Execution Interface (`internal/execution/executor.go`)
- `ExecutionRequest.InputArtifacts`: `map[string]string` - logical name -> local path
- `TaskExecutionResult.OutputArtifacts`: `map[string]string` - logical name -> local path
- Executors (Blender, FFmpeg, Python) populate OutputArtifacts with local file paths

#### 4. Protobuf Definitions (`api/neuron/v1/workload.proto`)
- `InputArtifact`: name, sha256, size_bytes, content_type, required
- `OutputArtifact`: name, format, sha256, estimated_size_bytes, required
- `SubmitResultRequest`: worker_id, task_id, lease_id, result, execution_time_ms
- **Missing**: output_artifacts field in SubmitResultRequest

#### 5. Coordinator Storage
- SQLite database with `jobs`, `tasks`, `task_attempts` tables
- Task result stored as `result_json` in tasks table
- Job result aggregated in `result_json` in jobs table

---

## Missing Functionality (Gaps)

### Gap 1: Worker Input Asset Retrieval
- Adapters declare `InputDependencies` in WorkloadPlan
- Worker receives task but doesn't download/resolve assets
- `ExecutionRequest.InputArtifacts` is empty when executor runs
- Need: Asset download â†’ cache verification â†’ populate InputArtifacts

### Gap 2: Output Artifact Upload
- Executors produce output files and populate `TaskExecutionResult.OutputArtifacts`
- Worker submits result via `SubmitResultRequest` which only has `result` bytes
- No mechanism to upload output artifact files to coordinator
- Need: Upload output files â†’ verify checksums â†’ register assets

### Gap 3: Protobuf Extension
- `SubmitResultRequest` needs `repeated OutputArtifactReference output_artifacts`
- `OutputArtifactReference` needs: asset_id, name, sha256, size_bytes, content_type, storage_reference

### Gap 4: Coordinator Artifact Registration
- No asset storage service on coordinator side
- No verification of uploaded artifacts
- No association of artifacts with tasks/jobs

### Gap 5: Parent Job Output Aggregation
- Adapters aggregate results but don't link output artifacts to parent job
- Desktop cannot access final outputs

---

## Implementation Plan

### Phase 1: Protobuf Extension (Commit 1)
1. Add `OutputArtifactReference` message to `workload.proto`
2. Add `repeated OutputArtifactReference output_artifacts = 6` to `SubmitResultRequest` in `cluster.proto`
3. Regenerate Go and TypeScript bindings
4. Add backward compatibility handling

### Phase 2: Coordinator Asset Service (Commit 2)
1. Create `internal/coordinator/asset_store.go` - asset storage service
   - Store assets in filesystem (content-addressed like AssetCache)
   - Database table for asset metadata (asset_id, sha256, size, content_type, job_id, task_id, created_at)
   - HTTP endpoint for worker uploads (or gRPC streaming)
2. Extend `SubmitResult` handler to:
   - Validate lease
   - For each output artifact reference: verify upload exists, verify checksum, register asset
   - Associate artifacts with task and parent job
   - Only mark task complete after all required artifacts accepted

### Phase 3: Worker Asset Download (Commit 3)
1. Create `internal/worker/asset_downloader.go`
   - Use existing `pkg/adapter.AssetCache` for caching
   - Download from coordinator asset service (HTTP/gRPC)
   - Verify SHA256 and size
   - Populate `ExecutionRequest.InputArtifacts`
2. Integrate into `agent.go` `executeTask` before executor call

### Phase 4: Worker Output Upload (Commit 4)
1. Create `internal/worker/asset_uploader.go`
   - Upload output files to coordinator asset service
   - Calculate SHA256
   - Build `OutputArtifactReference` for each
2. Integrate into `agent.go` after executor completes, before `SubmitResult`

### Phase 5: Parent Job Aggregation & Desktop Access (Commit 5)
1. Extend aggregator to collect output artifact references
2. Store artifact references in job result
3. Add desktop API: `GetJobOutputs`, `GetTaskOutputs`, `DownloadAsset`
4. Update frontend to display/download outputs

### Phase 6: Real Execution Tests (Commit 6)
1. Add integration tests with real Blender/FFmpeg/Python
2. Test cross-worker asset transfer
3. Test fault scenarios (missing assets, corrupted downloads, upload failures)

---

## Transfer Protocol Design

### Asset Storage (Coordinator)
```
<asset_root>/
  <sha256[:2]>/
    <sha256>          # actual file content
  metadata.db         # or SQLite table: asset_id, sha256, size, content_type, job_id, task_id, created_at
```

### Worker Upload Flow
```
1. Executor completes â†’ TaskExecutionResult.OutputArtifacts = {"output_file": "/tmp/render_0001.png"}
2. Worker: for each output artifact:
   a. Read file, compute SHA256
   b. POST /api/assets/upload?task_id=...&name=output_file&sha256=...&size=...
   c. Coordinator: verify lease, store file, register metadata, return asset_id
3. Worker: build OutputArtifactReference list with asset_ids
4. Worker: SubmitResult with output_artifacts field populated
5. Coordinator: verify all required artifacts uploaded and match references
6. Coordinator: mark task complete, trigger job aggregation
```

### Worker Download Flow
```
1. Worker receives task with PortableTaskSpec.Input.Artifacts
2. For each input artifact:
   a. Check local AssetCache
   b. If missing: GET /api/assets/download?asset_id=... (or by sha256)
   c. Verify SHA256 and size
   d. Store in AssetCache
3. Build ExecutionRequest.InputArtifacts map
4. Execute task
```

---

## Backward Compatibility

- New protobuf fields use new field numbers
- Older workers without output_artifacts field: coordinator accepts result without artifacts (logs warning)
- Older coordinators: ignore unknown fields in SubmitResultRequest
- Asset upload endpoint versioned or separate from main gRPC

---

## Security Considerations

- Worker authentication via existing lease validation
- Path traversal protection in asset storage
- Size limits on uploads (configurable)
- SHA256 verification prevents corruption/tampering
- Worker can only upload for tasks it has valid lease for
- Asset cleanup: orphaned uploads (lease expired) cleaned up periodically

---

## Documentation Updates

After implementation, update:
- `README.md` - M19 complete with asset transfer
- `docs/ROADMAP.md` - M19 complete, M24 planned
- `docs/MILESTONE_PROGRESS.md` - M19 all checkmarks
- `docs/M19_HYBRID_RUNTIME_ARCHITECTURE.md` - Add asset transfer section
- `docs/M19_REMAINING_ISSUES_AUDIT.md` - Mark all issues resolved
- `docs/M19_FINAL_REMEDIATION_AUDIT.md` - Mark all defects fixed
- Create `docs/M19_INTEGRATION_AND_BENCHMARK_REPORT.md` with test results
