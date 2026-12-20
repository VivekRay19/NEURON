package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrWorkloadNotFound is returned when a workload ID is unknown to the runtime.
var ErrWorkloadNotFound = errors.New("workload not found")

// WorkloadBridge connects the adapter runtime to a task scheduler. The NEURON
// coordinator implements this interface using its existing scheduler, task
// queue, leases, retries, and checkpoints; adapters never create a second queue.
type WorkloadBridge interface {
	// CreatePlannedJob registers a job and enqueues its tasks.
	CreatePlannedJob(ctx context.Context, plan WorkloadPlan) error

	// GetJobProgress returns a scheduler-neutral progress snapshot.
	GetJobProgress(ctx context.Context, jobID string) (JobProgress, bool, error)

	// GetTaskResults returns per-task results for aggregation.
	GetTaskResults(ctx context.Context, jobID string) ([]TaskResult, error)

	// CancelJob cancels a job and its queued tasks.
	CancelJob(ctx context.Context, jobID string) error
}

// ActiveWorkload is a snapshot of a workload managed by the runtime.
type ActiveWorkload struct {
	WorkloadID     string             `json:"workload_id"`
	JobID          string             `json:"job_id,omitempty"`
	AdapterID      string             `json:"adapter_id"`
	AdapterVersion string             `json:"adapter_version,omitempty"`
	WorkloadType   string             `json:"workload_type"`
	Status         WorkloadState      `json:"status"`
	TotalTasks     int                `json:"total_tasks"`
	CompletedTasks int                `json:"completed_tasks"`
	FailedTasks    int                `json:"failed_tasks"`
	LastError      string             `json:"last_error,omitempty"`
	Plan           *WorkloadPlan      `json:"plan,omitempty"`
	Result         *ApplicationResult `json:"result,omitempty"`
	ResolvedAssets map[string]string  `json:"resolved_assets,omitempty"`
	SubmittedAt    time.Time          `json:"submitted_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	CompletedAt    time.Time          `json:"completed_at,omitempty"`

	adapter ApplicationAdapter
}

// Clone returns a copy safe for read-only use by callers.
func (w ActiveWorkload) Clone() ActiveWorkload {
	if w.ResolvedAssets != nil {
		assets := make(map[string]string, len(w.ResolvedAssets))
		for k, v := range w.ResolvedAssets {
			assets[k] = v
		}
		w.ResolvedAssets = assets
	}
	return w
}

// WorkloadRuntime plans workloads through application adapters and monitors
// their execution through a WorkloadBridge. It does not execute tasks itself;
// workers continue to pull tasks from the coordinator scheduler.
type WorkloadRuntime struct {
	bridge   WorkloadBridge
	registry *AdapterRegistry
	assets   *AssetCache

	pollInterval time.Duration

	mu        sync.RWMutex
	pollMu    sync.Mutex
	workloads map[string]*ActiveWorkload
	started   bool
	stopCh    chan struct{}
	doneCh    chan struct{}
}

// NewWorkloadRuntime creates a runtime. Call Start to enable background
// monitoring; SubmitWorkload and PollOnce work without a running monitor.
func NewWorkloadRuntime(bridge WorkloadBridge, registry *AdapterRegistry) *WorkloadRuntime {
	return &WorkloadRuntime{
		bridge:       bridge,
		registry:     registry,
		pollInterval: 500 * time.Millisecond,
		workloads:    make(map[string]*ActiveWorkload),
	}
}

// SetPollInterval changes the background monitoring interval.
func (r *WorkloadRuntime) SetPollInterval(interval time.Duration) {
	if interval <= 0 {
		return
	}
	r.mu.Lock()
	r.pollInterval = interval
	r.mu.Unlock()
}

// SetAssetCache enables verification and content-addressed caching of input
// dependencies at workload submission time.
func (r *WorkloadRuntime) SetAssetCache(cache *AssetCache) {
	r.mu.Lock()
	r.assets = cache
	r.mu.Unlock()
}

// Start begins background workload monitoring. It is safe to call repeatedly.
func (r *WorkloadRuntime) Start() {
	r.mu.Lock()
	if r.started {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.stopCh = make(chan struct{})
	r.doneCh = make(chan struct{})
	stopCh, doneCh := r.stopCh, r.doneCh
	interval := r.pollInterval
	r.mu.Unlock()

	go func() {
		defer close(doneCh)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				r.PollOnce(context.Background())
			}
		}
	}()
}

// Stop stops background monitoring and waits for the monitor goroutine.
func (r *WorkloadRuntime) Stop() {
	r.mu.Lock()
	if !r.started {
		r.mu.Unlock()
		return
	}
	r.started = false
	close(r.stopCh)
	doneCh := r.doneCh
	r.mu.Unlock()
	<-doneCh
}

// SubmitWorkload plans and submits a workload. The adapter is resolved from the
// request's AdapterID or, when empty, from a unique adapter supporting the
// workload type.
func (r *WorkloadRuntime) SubmitWorkload(ctx context.Context, request WorkloadRequest) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if r.bridge == nil {
		return "", errors.New("workload runtime has no scheduler bridge")
	}
	if r.registry == nil {
		return "", errors.New("workload runtime has no adapter registry")
	}
	if err := request.Validate(); err != nil {
		return "", err
	}

	applicationAdapter, manifest, err := r.resolveAdapter(request)
	if err != nil {
		return "", err
	}
	if request.AdapterID == "" {
		request.AdapterID = manifest.ID
	}
	if request.CreatedAt.IsZero() {
		request.CreatedAt = time.Now()
	}

	record := &ActiveWorkload{
		WorkloadID:     request.WorkloadID,
		AdapterID:      manifest.ID,
		AdapterVersion: manifest.Version,
		WorkloadType:   request.WorkloadType,
		Status:         WorkloadStateDiscovered,
		SubmittedAt:    time.Now(),
		UpdatedAt:      time.Now(),
		adapter:        applicationAdapter,
	}

	r.mu.Lock()
	if _, exists := r.workloads[request.WorkloadID]; exists {
		r.mu.Unlock()
		return "", fmt.Errorf("workload %s already exists", request.WorkloadID)
	}
	r.workloads[request.WorkloadID] = record
	r.mu.Unlock()

	r.transition(record, WorkloadStateValidating, "")

	plan, err := r.invokePlan(ctx, applicationAdapter, request)
	if err != nil {
		r.fail(record, fmt.Errorf("adapter planning failed: %w", err))
		return "", fmt.Errorf("adapter planning failed: %w", err)
	}
	if plan.WorkloadID == "" {
		plan.WorkloadID = request.WorkloadID
	}
	if plan.AdapterID == "" {
		plan.AdapterID = manifest.ID
	}
	if plan.WorkloadType == "" {
		plan.WorkloadType = request.WorkloadType
	}
	if plan.WorkloadID != request.WorkloadID {
		err := fmt.Errorf("adapter returned plan for workload %q, expected %q", plan.WorkloadID, request.WorkloadID)
		r.fail(record, err)
		return "", err
	}
	if plan.AdapterID != manifest.ID {
		err := fmt.Errorf("adapter returned plan for adapter %q, expected %q", plan.AdapterID, manifest.ID)
		r.fail(record, err)
		return "", err
	}
	if plan.WorkloadType != request.WorkloadType {
		err := fmt.Errorf("adapter returned plan for workload type %q, expected %q", plan.WorkloadType, request.WorkloadType)
		r.fail(record, err)
		return "", err
	}
	if err := plan.Validate(); err != nil {
		r.fail(record, fmt.Errorf("invalid workload plan: %w", err))
		return "", fmt.Errorf("invalid workload plan: %w", err)
	}
	if err := r.invokeValidate(ctx, applicationAdapter, plan); err != nil {
		r.fail(record, fmt.Errorf("adapter rejected plan: %w", err))
		return "", fmt.Errorf("adapter rejected plan: %w", err)
	}

	// Propagate owner ID to job config
	if request.OwnerID != "" {
		plan.JobConfig.OwnerID = request.OwnerID
	}

	// Merge host-provided input assets into plan's InputDependencies
	if err := r.mergeHostInputAssets(&plan, request); err != nil {
		r.fail(record, fmt.Errorf("failed to merge host input assets: %w", err))
		return "", fmt.Errorf("failed to merge host input assets: %w", err)
	}

	resolved, err := r.resolveInputs(ctx, plan)
	if err != nil {
		r.fail(record, err)
		return "", err
	}

	r.mu.Lock()
	record.Plan = &plan
	record.TotalTasks = len(plan.Tasks)
	record.ResolvedAssets = resolved
	record.JobID = plan.WorkloadID
	r.mu.Unlock()

	if err := r.bridge.CreatePlannedJob(ctx, plan); err != nil {
		r.fail(record, fmt.Errorf("failed to submit workload to scheduler: %w", err))
		return "", fmt.Errorf("failed to submit workload to scheduler: %w", err)
	}

	r.transition(record, WorkloadStateQueued, "")
	return plan.WorkloadID, nil
}

// GetWorkloadStatus returns a snapshot of a workload.
func (r *WorkloadRuntime) GetWorkloadStatus(workloadID string) (ActiveWorkload, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	record, ok := r.workloads[workloadID]
	if !ok {
		return ActiveWorkload{}, false
	}
	return record.Clone(), true
}

// GetResult returns the aggregated application result for a completed workload.
func (r *WorkloadRuntime) GetResult(workloadID string) (ApplicationResult, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	record, ok := r.workloads[workloadID]
	if !ok || record.Result == nil {
		return ApplicationResult{}, false
	}
	return *record.Result, true
}

// ListWorkloads returns workload snapshots, newest first.
func (r *WorkloadRuntime) ListWorkloads() []ActiveWorkload {
	r.mu.RLock()
	workloads := make([]ActiveWorkload, 0, len(r.workloads))
	for _, record := range r.workloads {
		workloads = append(workloads, record.Clone())
	}
	r.mu.RUnlock()

	sort.Slice(workloads, func(i, j int) bool {
		return workloads[i].SubmittedAt.After(workloads[j].SubmittedAt)
	})
	return workloads
}

// CancelWorkload cancels an active workload through the scheduler bridge.
func (r *WorkloadRuntime) CancelWorkload(ctx context.Context, workloadID string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if r.bridge == nil {
		return errors.New("workload runtime has no scheduler bridge")
	}
	r.mu.RLock()
	record, ok := r.workloads[workloadID]
	var jobID string
	var terminal bool
	if ok {
		jobID = record.JobID
		terminal = record.Status.IsTerminal()
	}
	r.mu.RUnlock()
	if !ok {
		return ErrWorkloadNotFound
	}
	if terminal {
		return nil
	}
	if jobID == "" {
		return errors.New("workload has not been submitted to the scheduler yet")
	}
	if err := r.bridge.CancelJob(ctx, jobID); err != nil {
		return err
	}
	r.transition(record, WorkloadStateCancelled, "")
	return nil
}

// PollOnce refreshes status for all active workloads once. It is called by the
// background monitor and is exposed for deterministic tests.
func (r *WorkloadRuntime) PollOnce(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	if r.bridge == nil {
		return
	}

	// Serialize polls so adapters are never asked to aggregate twice.
	r.pollMu.Lock()
	defer r.pollMu.Unlock()

	r.mu.RLock()
	ids := make([]string, 0, len(r.workloads))
	for id, record := range r.workloads {
		if !record.Status.IsTerminal() {
			ids = append(ids, id)
		}
	}
	r.mu.RUnlock()

	for _, id := range ids {
		r.pollWorkload(ctx, id)
	}
}

func (r *WorkloadRuntime) pollWorkload(ctx context.Context, workloadID string) {
	r.mu.RLock()
	record, ok := r.workloads[workloadID]
	if !ok {
		r.mu.RUnlock()
		return
	}
	jobID := record.JobID
	status := record.Status
	r.mu.RUnlock()

	if jobID == "" || status.IsTerminal() || status == WorkloadStateAggregating {
		return
	}

	progress, found, err := r.bridge.GetJobProgress(ctx, jobID)
	if err != nil {
		r.setError(record, fmt.Errorf("failed to read job progress: %w", err))
		return
	}
	if !found {
		return
	}

	r.mu.Lock()
	record.TotalTasks = progress.TotalTasks
	record.CompletedTasks = progress.CompletedTasks
	record.FailedTasks = progress.FailedTasks
	record.UpdatedAt = time.Now()
	r.mu.Unlock()

	switch strings.ToUpper(progress.Status) {
	case "COMPLETED":
		r.aggregate(ctx, record, progress)
	case "FAILED":
		message := progress.LastError
		if message == "" {
			message = "job failed"
		}
		r.transition(record, WorkloadStateFailed, message)
	case "CANCELLED":
		r.transition(record, WorkloadStateCancelled, "")
	case "RUNNING":
		r.transition(record, WorkloadStateRunning, "")
	default:
		// QUEUED, PENDING, or an unknown non-terminal state.
		if record.Status == WorkloadStateDiscovered || record.Status == WorkloadStateValidating || record.Status == WorkloadStatePlanned {
			r.transition(record, WorkloadStateQueued, "")
		}
	}
}

func (r *WorkloadRuntime) aggregate(ctx context.Context, record *ActiveWorkload, progress JobProgress) {
	r.transition(record, WorkloadStateAggregating, "")

	results, err := r.bridge.GetTaskResults(ctx, record.JobID)
	if err != nil {
		r.fail(record, fmt.Errorf("failed to load task results: %w", err))
		return
	}

	r.mu.RLock()
	plan := record.Plan
	applicationAdapter := record.adapter
	r.mu.RUnlock()
	if plan == nil || applicationAdapter == nil {
		r.fail(record, errors.New("workload has no plan or adapter for aggregation"))
		return
	}

	applicationResult, err := r.invokeAggregate(ctx, applicationAdapter, *plan, results)
	if err != nil {
		r.fail(record, fmt.Errorf("adapter aggregation failed: %w", err))
		return
	}
	if applicationResult.WorkloadID == "" {
		applicationResult.WorkloadID = record.WorkloadID
	}
	if applicationResult.Status == "" {
		applicationResult.Status = ApplicationResultStatusCompleted
	}
	if applicationResult.CompletedAt.IsZero() {
		applicationResult.CompletedAt = time.Now()
	}
	fillStatistics(&applicationResult, results, record.SubmittedAt)

	status := WorkloadStateCompleted
	switch applicationResult.Status {
	case ApplicationResultStatusCompleted:
		status = WorkloadStateCompleted
	case ApplicationResultStatusPartial:
		status = WorkloadStatePartial
	case ApplicationResultStatusFailed:
		status = WorkloadStateFailed
	case ApplicationResultStatusCancelled:
		status = WorkloadStateCancelled
	default:
		r.fail(record, fmt.Errorf("adapter returned unknown application result status %q", applicationResult.Status))
		return
	}

	r.mu.Lock()
	record.Result = &applicationResult
	record.CompletedTasks = progress.CompletedTasks
	record.FailedTasks = progress.FailedTasks
	record.UpdatedAt = time.Now()
	r.mu.Unlock()

	r.transition(record, status, applicationResult.Error)
}

func (r *WorkloadRuntime) resolveAdapter(request WorkloadRequest) (ApplicationAdapter, AdapterManifest, error) {
	if request.AdapterID != "" {
		applicationAdapter, manifest, ok := r.registry.Get(request.AdapterID)
		if !ok {
			return nil, AdapterManifest{}, fmt.Errorf("adapter %s is not registered or is disabled", request.AdapterID)
		}
		return applicationAdapter, manifest, nil
	}

	applicationAdapter, manifest, err := r.registry.GetByWorkloadType(request.WorkloadType)
	if err != nil {
		return nil, AdapterManifest{}, err
	}
	return applicationAdapter, manifest, nil
}

func (r *WorkloadRuntime) resolveInputs(ctx context.Context, plan WorkloadPlan) (map[string]string, error) {
	r.mu.RLock()
	cache := r.assets
	r.mu.RUnlock()
	if cache == nil || len(plan.InputDependencies) == 0 {
		return nil, nil
	}

	resolved := make(map[string]string, len(plan.InputDependencies))
	for _, dep := range plan.InputDependencies {
		path, err := cache.Resolve(ctx, dep)
		if err != nil {
			if dep.Required {
				return nil, fmt.Errorf("required input dependency %q could not be resolved: %w", dep.Name, err)
			}
			continue
		}
		name := dep.Name
		if name == "" {
			name = dep.Path
		}
		if name == "" {
			name = dep.SHA256
		}
		resolved[name] = path
	}
	return resolved, nil
}

// mergeHostInputAssets merges host-provided input assets from the request config
// into the plan's InputDependencies. Host assets are expected in request.Config["_input_assets"]
// as a slice of maps with asset_id, sha256, size_bytes, content_type, original_name, name.
func (r *WorkloadRuntime) mergeHostInputAssets(plan *WorkloadPlan, request WorkloadRequest) error {
	inputAssetsRaw, ok := request.Config["_input_assets"]
	if !ok {
		fmt.Println("DEBUG: No _input_assets in request config")
		return nil
	}

	inputAssetsList, ok := inputAssetsRaw.([]any)
	if !ok {
		return fmt.Errorf("_input_assets must be a list")
	}

	fmt.Printf("DEBUG: Merging host input assets into plan, num_input_assets=%d\n", len(inputAssetsList))

	// Convert existing InputDependencies to a map by SHA256 for deduplication
	existingBySHA256 := make(map[string]InputDependency)
	for _, dep := range plan.InputDependencies {
		existingBySHA256[dep.SHA256] = dep
	}

	for _, assetRaw := range inputAssetsList {
		assetMap, ok := assetRaw.(map[string]any)
		if !ok {
			continue
		}

		sha256 := getStringFromMap(assetMap, "sha256")
		if sha256 == "" {
			fmt.Println("DEBUG: Skipping asset without SHA256")
			continue // Skip assets without SHA256
		}

		assetID := getStringFromMap(assetMap, "asset_id")
		fmt.Printf("DEBUG: Processing host input asset asset_id=%s sha256=%s\n", assetID, sha256)

		// If adapter already has this SHA256, keep the adapter's version (it may have more context)
		if _, exists := existingBySHA256[sha256]; exists {
			fmt.Printf("DEBUG: Asset already exists in plan, skipping sha256=%s\n", sha256)
			continue
		}

		name := getStringFromMap(assetMap, "name")
		if name == "" {
			name = getStringFromMap(assetMap, "original_name")
		}
		if name == "" {
			name = sha256[:16]
		}

		sizeBytes := getInt64FromMap(assetMap, "size_bytes")
		contentType := getStringFromMap(assetMap, "content_type")

		// Set Path to content-addressed path so AssetCache can resolve it
		// The AssetCache root is the same as the AssetStore root
		dep := InputDependency{
			Name:        name,
			SHA256:      sha256,
			AssetID:     assetID,
			SizeBytes:   sizeBytes,
			ContentType: contentType,
			Required:    true, // Host-provided assets are required
			Path:        filepath.Join(sha256[:2], sha256),
		}
		plan.InputDependencies = append(plan.InputDependencies, dep)
		existingBySHA256[sha256] = dep
		fmt.Printf("DEBUG: Added host input asset to plan asset_id=%s sha256=%s\n", assetID, sha256)
	}

	fmt.Printf("DEBUG: Finished merging host input assets, total_input_dependencies=%d\n", len(plan.InputDependencies))
	return nil
}

func getStringFromMap(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt64FromMap(m map[string]any, key string) int64 {
	switch v := m[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case json.Number:
		i, _ := v.Int64()
		return i
	}
	return 0
}

// transition updates a workload state and notifies the adapter outside the lock.
func (r *WorkloadRuntime) transition(record *ActiveWorkload, next WorkloadState, lastError string) {
	r.mu.Lock()
	if record.Status.IsTerminal() || record.Status == next {
		if lastError != "" && record.LastError == "" {
			record.LastError = lastError
		}
		r.mu.Unlock()
		return
	}
	previous := record.Status
	record.Status = next
	if lastError != "" {
		record.LastError = lastError
	}
	record.UpdatedAt = time.Now()
	if next.IsTerminal() {
		record.CompletedAt = record.UpdatedAt
	}
	applicationAdapter := record.adapter
	workloadID := record.WorkloadID
	r.mu.Unlock()

	if applicationAdapter != nil {
		_ = invokeStateChange(applicationAdapter, workloadID, previous, next)
	}
}

func (r *WorkloadRuntime) fail(record *ActiveWorkload, err error) {
	if err == nil {
		err = errors.New("unknown error")
	}
	r.transition(record, WorkloadStateFailed, err.Error())
}

func (r *WorkloadRuntime) setError(record *ActiveWorkload, err error) {
	if err == nil {
		return
	}
	r.mu.Lock()
	record.LastError = err.Error()
	record.UpdatedAt = time.Now()
	r.mu.Unlock()
}

func (r *WorkloadRuntime) invokePlan(ctx context.Context, applicationAdapter ApplicationAdapter, request WorkloadRequest) (plan WorkloadPlan, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("adapter panicked during Plan: %v", recovered)
		}
	}()
	return applicationAdapter.Plan(ctx, request)
}

func (r *WorkloadRuntime) invokeValidate(ctx context.Context, applicationAdapter ApplicationAdapter, plan WorkloadPlan) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("adapter panicked during Validate: %v", recovered)
		}
	}()
	return applicationAdapter.Validate(ctx, plan)
}

func (r *WorkloadRuntime) invokeAggregate(ctx context.Context, applicationAdapter ApplicationAdapter, plan WorkloadPlan, results []TaskResult) (result ApplicationResult, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("adapter panicked during AggregateResults: %v", recovered)
		}
	}()
	return applicationAdapter.AggregateResults(ctx, plan, results)
}

func invokeStateChange(applicationAdapter ApplicationAdapter, workloadID string, previous, next WorkloadState) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("adapter panicked during OnWorkloadStateChange: %v", recovered)
		}
	}()
	return applicationAdapter.OnWorkloadStateChange(context.Background(), workloadID, previous, next)
}

func fillStatistics(result *ApplicationResult, results []TaskResult, submittedAt time.Time) {
	stats := &result.Statistics
	if stats.TotalTasks == 0 {
		stats.TotalTasks = len(results)
	}

	// Adapters may provide their own counts; only derive them when absent.
	deriveCounts := stats.CompletedTasks == 0 && stats.FailedTasks == 0
	deriveRetries := stats.RetriedTasks == 0
	for _, task := range results {
		if deriveCounts {
			switch task.Status {
			case TaskResultStatusCompleted:
				stats.CompletedTasks++
			case TaskResultStatusFailed, TaskResultStatusCancelled:
				stats.FailedTasks++
			}
		}
		if deriveRetries && task.Attempt > 1 {
			stats.RetriedTasks++
		}
		stats.TotalComputeTime += time.Duration(task.ExecutionTimeMs) * time.Millisecond
	}
	if stats.TotalDuration == 0 && !submittedAt.IsZero() && !result.CompletedAt.IsZero() {
		stats.TotalDuration = result.CompletedAt.Sub(submittedAt)
	}
}

// GetByWorkloadType returns the single enabled adapter supporting a workload type.
func (r *AdapterRegistry) GetByWorkloadType(workloadType string) (ApplicationAdapter, AdapterManifest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matches []*RegisteredAdapter
	for _, reg := range r.adapters {
		if !reg.Enabled {
			continue
		}
		for _, supported := range reg.Manifest.SupportedWorkloadTypes {
			if supported == workloadType {
				matches = append(matches, reg)
				break
			}
		}
	}
	switch len(matches) {
	case 0:
		return nil, AdapterManifest{}, fmt.Errorf("no enabled adapter supports workload type %q", workloadType)
	case 1:
		return matches[0].Adapter, matches[0].Manifest, nil
	default:
		return nil, AdapterManifest{}, fmt.Errorf("multiple adapters support workload type %q; specify adapter_id", workloadType)
	}
}

// IsTerminal reports whether a workload state can no longer change.
func (s WorkloadState) IsTerminal() bool {
	switch s {
	case WorkloadStateCompleted, WorkloadStateFailed, WorkloadStateCancelled, WorkloadStatePartial:
		return true
	default:
		return false
	}
}
