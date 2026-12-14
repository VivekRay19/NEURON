# M17 Implementation TODO

## Audit & Analysis (In Progress)
- [x] Audit current implementation state
- [x] Review existing compatibility.go, estimator.go, decomposition.go, workload_intelligence.go
- [x] Review adapter compatibility SDK (pkg/adapter/compatibility.go, registry.go)
- [x] Review worker capability matching (internal/coordinator/worker_capability.go)
- [x] Review desktop frontend (WorkloadIntelligence.tsx, appStore.ts, app.go, dto.go)

## Critical Issues to Fix

### 1. Compatibility Validation Fixes (High Priority)
- [ ] Fix adapter trust validation - currently uses `reg.Enabled` as trust, should use actual trust info
- [ ] Fix version compatibility - currently assumes compatible if both have versions, needs proper semver comparison
- [ ] Fix capability validation - currently always returns `Satisfied: true`, needs actual worker capability checking
- [ ] Fix resource compatibility - uses hardcoded defaults, needs actual worker resource data
- [ ] Add proper GPU compatibility checking (currently returns false for everything)
- [ ] Add proper version comparison (semver)
- [ ] Add missing validation categories: os, arch, permission

### 2. Worker Capability Matching (High Priority)
- [ ] Replace hardcoded defaults (8GB RAM, 100GB disk, windows/amd64) with actual worker-reported data
- [ ] Add GPU info reporting from workers
- [ ] Implement actual worker OS/Arch detection from registration
- [ ] Add GPU VRAM reporting from workers
- [ ] Fix memory/disk bytes calculation (currently using MB but treating as bytes)

### 3. Scheduler Integration (High Priority)
- [ ] Integrate compatibility filtering into actual scheduler task assignment
- [ ] Implement CanScheduleWorkload/GetCompatibleWorkers in scheduler
- [ ] Ensure incompatible workers are excluded from task assignment
- [ ] Preserve M9 scheduling (fair-share, priority aging, lease reservations)

### 4. Adapter SDK Compatibility (Medium Priority)
- [ ] Add ValidateWorkloadCompatibility to adapter interface (optional)
- [ ] Add GetSupportedDecompositionStrategies to adapter interface
- [ ] Add GetResourceRequirements to adapter interface
- [ ] Fix registry ValidateWorkloadCompatibility to use actual adapter validation when available
- [ ] Add adapter trust field separate from enabled status

### 4. Estimator Improvements (Medium Priority)
- [ ] Fix local execution time estimation (currently uses placeholder CPU values)
- [ ] Add actual process CPU measurement integration
- [ ] Fix communication overhead calculation (uses estimated memory as data size)
- [ ] Add serialization format awareness
- [ ] Improve uncertainty propagation
- [ ] Add measured/historical estimate sources

### 5. Worker Capability Reporting (High Priority)
- [ ] Fix hardcoded defaults (8GB RAM, 100GB disk, windows/amd64)
- [ ] Add actual worker OS/Arch reporting from registration
- [ ] Add GPU info reporting from worker registration
- [ ] Fix memory/disk byte calculations (currently MB treated as bytes)
- [ ] Add GPU VRAM reporting

### 6. Frontend Implementation (Medium Priority)
- [ ] Complete WorkloadIntelligence.tsx tabs (Compatibility, Decomposition, Benefits, Readiness)
- [ ] Connect actual Wails bindings (remove mockAsyncMethod)
- [ ] Add proper TypeScript types for all DTOs
- [ ] Implement all four tabs: Compatibility, Decomposition, Benefits, Readiness
- [ ] Add loading, error, empty states
- [ ] Remove mock data fallbacks

### 7. Tests (High Priority)
- [ ] Unit tests for compatibility engine
- [ ] Unit tests for decomposition engine
- [ ] Unit tests for estimator
- [ ] Unit tests for adapter registry compatibility
- [ ] Unit tests for worker capability matching
- [ ] Integration tests for full pipeline
- [ ] Regression tests for M1-M16

### 8. Documentation (Medium Priority)
- [ ] docs/M17_WORKLOAD_COMPATIBILITY.md
- [ ] docs/WORKLOAD_BENEFIT_ESTIMATION.md
- [ ] Update README.md, CHANGELOG.md, ROADMAP.md, MILESTONE_PROGRESS.md

### 8. Build & Verification
- [ ] go build ./...
- [ ] go vet ./...
- [ ] go test ./...
- [ ] npm run build (frontend)
- [ ] npx tsc --noEmit
- [ ] wails build -platform windows -clean
- [ ] wails build -platform windows -clean -skipbindings (fallback)