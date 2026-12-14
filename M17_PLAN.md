# M17 Implementation Plan: Workload Compatibility & Offloading Intelligence

## Overview
Build a Workload Compatibility & Offloading Intelligence Engine that evaluates discovered applications and supported workloads to determine offloading readiness.

## Phase 1: Core Compatibility Types & Engine (Week 1)

### 1.1 Workload Compatibility Types
**File:** `internal/discovery/compatibility.go` (new)

Types to add:
- `WorkloadMetadata` - workload identification and requirements
- `WorkloadCompatibility` - evaluation result with reasons
- `CompatibilityOutcome` - enum of outcomes
- `RequirementValidation` - individual requirement check results
- `DecompositionStrategy` - workload splitting metadata
- `ResourceRequirements` - extended from adapter types

### 1.2 Compatibility Evaluation Engine
**File:** `internal/discovery/compatibility_engine.go` (new)

Methods:
- `EvaluateCompatibility(app, adapter) CompatibilityResult`
- `ValidateRequirements(adapter, workload) RequirementValidation`
- `CheckVersionCompatibility(appVersion, adapterVersion) bool`
- `CheckResourceCompatibility(app, worker) ResourceCompatibility`

### 1.3 Integration with Existing Discovery
**File:** `internal/discovery/app_discovery.go` (modify)

Add compatibility evaluation to `AppDiscoveryService`:
- `EvaluateWorkloadCompatibility(app) CompatibilityResult`
- Integration with existing `WorkloadIntelligence`

## Phase 2: Workload Decomposition Intelligence (Week 2)

### 2.1 Decomposition Strategies
**File:** `internal/discovery/decomposition.go` (new)

Strategies:
- `BatchProcessing` - independent batch tasks
- `DataParallel` - data-parallel tasks  
- `TileBasedRendering` - tile-based rendering (Blender, etc.)
- `FrameBasedRendering` - frame-based (video)
- `MonteCarlo` - Monte Carlo simulations

### 2.2 Decomposition Engine
**File:** `internal/discovery/decomposition.go` (extend)

Methods:
- `GetDecompositionStrategies(workloadType) []DecompositionStrategy`
- `CanDecompose(workload) bool`
- `GetDecompositionPlan(workload) DecompositionPlan`

## Phase 3: Performance Benefit Estimator (Week 2-3)

### 3.1 Enhanced Estimator
**File:** `internal/discovery/estimator.go` (new or extend workload_intelligence.go)

Features:
- Uncertainty-aware estimates with confidence intervals
- Amdahl's law with overhead modeling
- Communication overhead modeling
- Uncertainty propagation
- Data source tracking (measured vs estimated)

### 3.2 Estimator Integration
Integrate with `WorkloadIntelligence`:
- `EstimateOffloadBenefits(app, compatibility) OffloadBenefitEstimate`
- `EstimateUncertainty(estimate) Uncertainty`

## Phase 4: Adapter SDK Integration (Week 3)

### 4.1 Adapter Compatibility Validation
**File:** `pkg/adapter/compatibility.go` (new) or extend existing

Add to adapter SDK:
- `ValidateWorkloadCompatibility(workload) CompatibilityResult`
- `GetSupportedDecompositionStrategies() []DecompositionStrategy`
- `GetResourceRequirements() ResourceRequirements`
- `ValidateRequirements(workload) RequirementValidation`

### 4.2 Registry Integration
**File:** `pkg/adapter/registry.go` (extend)

Add compatibility queries:
- `FindCompatibleAdapters(workloadType) []*RegisteredAdapter`
- `GetAdapterCapabilities(adapterID) AdapterCapabilities`

## Phase 5: Cluster Capability Integration (Week 3-4)

### 5.1 Worker Capability Matching
**File:** `internal/coordinator/worker_capability.go` (new) or extend coordinator

Methods:
- `GetWorkerCapabilities(workerID) WorkerCapabilities`
- `FilterCompatibleWorkers(requirements) []WorkerID`
- `GetClusterCapacity() ClusterCapacity`

### 5.2 Scheduler Integration
Extend scheduler to consider workload compatibility:
- `CanScheduleWorkload(workload) bool`
- `GetCompatibleWorkers(workload) []WorkerID`

## Phase 6: Desktop Integration (Week 4)

### 6.1 Wails Bindings
**File:** `internal/desktop/dto.go` (extend)

Add DTOs:
- `WorkloadCompatibilityDTO`
- `CompatibilityResultDTO`
- `DecompositionPlanDTO`
- `BenefitEstimateDTO`

### 6.2 Wails Bindings
**File:** `internal/desktop/app.go` (extend)

Add methods:
- `GetWorkloadCompatibility(appID) CompatibilityResultDTO`
- `GetDecompositionPlan(appID) DecompositionPlanDTO`
- `GetOffloadBenefitEstimate(appID) BenefitEstimateDTO`

### 6.3 Frontend Workload Intelligence Page
**File:** `desktop/frontend/src/pages/WorkloadIntelligence.tsx` (new)

Features:
- Application compatibility table
- Compatibility detail view
- Decomposition plan view
- Benefit estimator with confidence
- Execution readiness status

## Phase 7: Documentation (Week 4)

- `docs/M17_WORKLOAD_COMPATIBILITY.md`
- `docs/WORKLOAD_BENEFIT_ESTIMATION.md`
- Update `README.md`, `docs/ROADMAP.md`, `docs/MILESTONE_PROGRESS.md`, `CHANGELOG.md`

## Testing Strategy

### Unit Tests
- Compatibility engine
- Decomposition strategies
- Estimator with known values
- Adapter capability matching

### Integration Tests
- Discovery → Compatibility → Estimator pipeline
- Adapter compatibility matching
- Desktop API responses

### Regression Tests
- Existing M1-M16 tests must pass

---

## Implementation Order

1. `internal/discovery/compatibility.go` - Core types
2. `internal/discovery/compatibility_engine.go` - Evaluation engine
3. `internal/discovery/decomposition.go` - Decomposition strategies
4. `internal/discovery/estimator.go` - Enhanced estimator
5. `pkg/adapter/compatibility.go` - Adapter SDK integration
6. `internal/discovery/app_discovery.go` - Integration
6. `internal/desktop/dto.go` - New DTOs
7. `internal/desktop/app.go` - New Wails bindings
8. `desktop/frontend/src/pages/WorkloadIntelligence.tsx` - Frontend page
8. `desktop/frontend/src/App.tsx` - Route registration
9. Documentation

---

## Risk Mitigation

| Risk | Mitigation |
|------|------------|
| Wails binding generator hangs | Test with minimal DTO first, use `-skipbindings` if needed |
| Complex DTOs cause binding issues | Keep DTOs flat, avoid nested `map[string]any` |
| Breaking existing M16 functionality | Run full test suite after each phase |
| Wails build hangs | Use `-skipbindings` for initial verification |

---

## Success Criteria

- [ ] All Go tests pass
- [ ] Go vet passes
- [ ] Frontend TypeScript compiles
- [ ] Frontend production build succeeds
- [ ] Wails build with `-skipbindings` works
- [ ] Wails build with bindings works (or documented limitation)
- [ ] All existing tests pass
- [ ] New unit/integration tests added and pass
- [ ] Documentation complete