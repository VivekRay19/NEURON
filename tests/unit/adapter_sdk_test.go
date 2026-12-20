package coordinator_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

func testManifest(id, workloadType string) adapter.AdapterManifest {
	return adapter.AdapterManifest{
		ID:                     id,
		Name:                   "Test Adapter",
		Version:                "1.0.0",
		APIVersion:             adapter.AdapterAPIVersion,
		SupportedWorkloadTypes: []string{workloadType},
		SupportsDiscovery:      true,
		SupportsAggregation:    true,
	}
}

func validPlan(workloadID, adapterID string) adapter.WorkloadPlan {
	return adapter.WorkloadPlan{
		WorkloadID:   workloadID,
		AdapterID:    adapterID,
		WorkloadType: "test-workload",
		Tasks: []adapter.TaskDefinition{
			{TaskID: workloadID + "-task-1", TaskType: "test-task", Payload: []byte(`{"n":1}`)},
			{TaskID: workloadID + "-task-2", TaskType: "test-task", Payload: []byte(`{"n":2}`)},
		},
	}
}

func TestAdapterManifestValidation(t *testing.T) {
	valid := testManifest("com.example.valid", "test-workload")
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid manifest, got %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*adapter.AdapterManifest)
	}{
		{"missing id", func(m *adapter.AdapterManifest) { m.ID = "" }},
		{"missing name", func(m *adapter.AdapterManifest) { m.Name = "" }},
		{"missing version", func(m *adapter.AdapterManifest) { m.Version = "" }},
		{"bad api version", func(m *adapter.AdapterManifest) { m.APIVersion = 0 }},
		{"future api version", func(m *adapter.AdapterManifest) { m.APIVersion = adapter.AdapterAPIVersion + 1 }},
		{"not reverse dns", func(m *adapter.AdapterManifest) { m.ID = "not-reverse-dns" }},
		{"spaces in id", func(m *adapter.AdapterManifest) { m.ID = "com.example bad" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			manifest := testManifest("com.example.valid", "test-workload")
			tc.mutate(&manifest)
			if err := manifest.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestAdapterRegistryLifecycle(t *testing.T) {
	registry := adapter.NewAdapterRegistry()
	first := &stubAdapter{manifest: testManifest("com.example.one", "type-one")}
	if err := registry.Register(first); err != nil {
		t.Fatalf("register: %v", err)
	}

	if got, _, ok := registry.Get("com.example.one"); !ok || got == nil {
		t.Fatal("expected registered adapter")
	}

	// A different version must be rejected.
	conflict := &stubAdapter{manifest: testManifest("com.example.one", "type-one")}
	conflict.manifest.Version = "2.0.0"
	if err := registry.Register(conflict); err == nil {
		t.Fatal("expected duplicate version error")
	}

	// The same version can replace the implementation.
	replacement := &stubAdapter{manifest: testManifest("com.example.one", "type-one")}
	if err := registry.Register(replacement); err != nil {
		t.Fatalf("replace same version: %v", err)
	}

	second := &stubAdapter{manifest: testManifest("com.example.two", "type-two")}
	if err := registry.Register(second); err != nil {
		t.Fatalf("register second: %v", err)
	}

	if _, _, err := registry.GetByWorkloadType("type-two"); err != nil {
		t.Fatalf("resolve workload type: %v", err)
	}

	ambiguous := &stubAdapter{manifest: testManifest("com.example.three", "type-two")}
	if err := registry.Register(ambiguous); err != nil {
		t.Fatalf("register ambiguous: %v", err)
	}
	if _, _, err := registry.GetByWorkloadType("type-two"); err == nil {
		t.Fatal("expected ambiguous workload type error")
	}
	if _, _, err := registry.GetByWorkloadType("missing"); err == nil {
		t.Fatal("expected missing workload type error")
	}

	if err := registry.Disable("com.example.one"); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if registry.IsEnabled("com.example.one") {
		t.Fatal("expected disabled adapter")
	}
	if _, _, ok := registry.Get("com.example.one"); ok {
		t.Fatal("disabled adapter must not be returned by Get")
	}
	if got := len(registry.List()); got != 2 {
		t.Fatalf("expected 2 enabled adapters, got %d", got)
	}
	if got := len(registry.ListAll()); got != 3 {
		t.Fatalf("expected 3 total adapters, got %d", got)
	}
	stats := registry.Stats()
	if stats.TotalAdapters != 3 || stats.EnabledAdapters != 2 || stats.DisabledAdapters != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if stats.Capabilities[adapter.CapabilityDiscovery] != 3 {
		t.Fatalf("expected discovery capability count 3, got %d", stats.Capabilities[adapter.CapabilityDiscovery])
	}

	if err := registry.Enable("com.example.one"); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if !registry.IsEnabled("com.example.one") {
		t.Fatal("expected enabled adapter")
	}
	if err := registry.Unregister("com.example.one"); err != nil {
		t.Fatalf("unregister: %v", err)
	}
	if _, ok := registry.GetRegistration("com.example.one"); ok {
		t.Fatal("expected adapter to be unregistered")
	}
}

func TestWorkloadPlanValidation(t *testing.T) {
	plan := validPlan("workload-1", "com.example.valid")
	if err := plan.Validate(); err != nil {
		t.Fatalf("expected valid plan, got %v", err)
	}

	t.Run("duplicate task", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks[1].TaskID = p.Tasks[0].TaskID
		if err := p.Validate(); err == nil {
			t.Fatal("expected duplicate task error")
		}
	})
	t.Run("unknown dependency", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks[1].Dependencies = []string{"missing-task"}
		if err := p.Validate(); err == nil {
			t.Fatal("expected unknown dependency error")
		}
	})
	t.Run("dependency cycle", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks[0].Dependencies = []string{p.Tasks[1].TaskID}
		p.Tasks[1].Dependencies = []string{p.Tasks[0].TaskID}
		if err := p.Validate(); err == nil {
			t.Fatal("expected dependency cycle error")
		}
	})
	t.Run("self dependency", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks[0].Dependencies = []string{p.Tasks[0].TaskID}
		if err := p.Validate(); err == nil {
			t.Fatal("expected self dependency error")
		}
	})
	t.Run("negative resources", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks[0].ResourceNeeds.MemoryBytes = -1
		if err := p.Validate(); err == nil {
			t.Fatal("expected resource validation error")
		}
	})
	t.Run("bad input hash", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.InputDependencies = []adapter.InputDependency{{Path: "data.txt", SHA256: "not-a-hash"}}
		if err := p.Validate(); err == nil {
			t.Fatal("expected SHA-256 validation error")
		}
	})
	t.Run("empty tasks", func(t *testing.T) {
		p := validPlan("workload-1", "com.example.valid")
		p.Tasks = nil
		if err := p.Validate(); err == nil {
			t.Fatal("expected empty task error")
		}
	})
}

func TestAssetCacheResolveAndTraversal(t *testing.T) {
	baseDir := t.TempDir()
	content := []byte("asset content for hashing")
	if err := os.WriteFile(filepath.Join(baseDir, "data.txt"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])

	cache, err := adapter.NewAssetCache(filepath.Join(t.TempDir(), "cache"), adapter.WithAssetBaseDir(baseDir))
	if err != nil {
		t.Fatal(err)
	}

	dep := adapter.InputDependency{Name: "data", Path: "data.txt", SHA256: digest, SizeBytes: int64(len(content))}
	cached, err := cache.Resolve(context.Background(), dep)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if filepath.Base(cached) != digest {
		t.Fatalf("expected content-addressed path, got %s", cached)
	}
	cachedBytes, err := os.ReadFile(cached)
	if err != nil {
		t.Fatal(err)
	}
	if string(cachedBytes) != string(content) {
		t.Fatal("cached content mismatch")
	}

	// A second resolve hits the cache.
	if _, err := cache.Resolve(context.Background(), dep); err != nil {
		t.Fatalf("resolve cached: %v", err)
	}

	traversal := adapter.InputDependency{
		Path:   filepath.Join("..", "secret.txt"),
		SHA256: digest,
	}
	if _, err := cache.Resolve(context.Background(), traversal); err == nil {
		t.Fatal("expected traversal rejection")
	}

	absolute := adapter.InputDependency{Path: filepath.Join(baseDir, "data.txt"), SHA256: digest}
	if _, err := cache.Resolve(context.Background(), absolute); err == nil {
		t.Fatal("expected absolute path rejection")
	}

	tampered := append([]byte(nil), content...)
	tampered[0] = 'X'
	if err := os.WriteFile(filepath.Join(baseDir, "data.txt"), tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	freshCache, err := adapter.NewAssetCache(filepath.Join(t.TempDir(), "cache2"), adapter.WithAssetBaseDir(baseDir))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := freshCache.Resolve(context.Background(), dep); err == nil {
		t.Fatal("expected digest mismatch")
	}
}

func TestAssetCacheHTTPDownload(t *testing.T) {
	content := []byte("remote asset bytes")
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(content)
	}))
	defer server.Close()

	cache, err := adapter.NewAssetCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dep := adapter.InputDependency{
		URL:       server.URL + "/asset",
		SHA256:    digest,
		SizeBytes: int64(len(content)),
	}
	cached, err := cache.Resolve(context.Background(), dep)
	if err != nil {
		t.Fatalf("resolve remote: %v", err)
	}
	if _, err := os.Stat(cached); err != nil {
		t.Fatalf("cached remote asset missing: %v", err)
	}

	tooLarge, err := adapter.NewAssetCache(t.TempDir(), adapter.WithMaxAssetSize(4))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tooLarge.Resolve(context.Background(), dep); err == nil {
		t.Fatal("expected maximum asset size error")
	}
}

func TestWorkloadRuntimeSubmitAndAggregate(t *testing.T) {
	manifest := testManifest("com.example.runtime", "test-workload")
	applicationAdapter := &stubAdapter{
		manifest: manifest,
		plan: func(request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
			return validPlan(request.WorkloadID, manifest.ID), nil
		},
		aggregate: func(plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
			return adapter.ApplicationResult{
				Status:           adapter.ApplicationResultStatusCompleted,
				AggregatedOutput: json.RawMessage(`{"total":3}`),
			}, nil
		},
	}

	registry := adapter.NewAdapterRegistry()
	if err := registry.Register(applicationAdapter); err != nil {
		t.Fatal(err)
	}

	bridge := &stubBridge{
		progress: adapter.JobProgress{Status: "QUEUED", TotalTasks: 2},
		results: []adapter.TaskResult{
			{TaskID: "workload-1-task-1", Status: adapter.TaskResultStatusCompleted, Result: json.RawMessage(`{"n":1}`), Attempt: 1},
			{TaskID: "workload-1-task-2", Status: adapter.TaskResultStatusCompleted, Result: json.RawMessage(`{"n":2}`), Attempt: 1},
		},
	}

	runtime := adapter.NewWorkloadRuntime(bridge, registry)
	request := adapter.WorkloadRequest{
		WorkloadID:   "workload-1",
		WorkloadType: "test-workload",
		Priority:     5,
		ShareWeight:  2,
		Config:       map[string]any{"anything": true},
	}
	workloadID, err := runtime.SubmitWorkload(context.Background(), request)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if workloadID != "workload-1" {
		t.Fatalf("unexpected workload ID %q", workloadID)
	}
	if bridge.createdPlan.WorkloadID != "workload-1" {
		t.Fatalf("plan not submitted to bridge: %+v", bridge.createdPlan)
	}
	if len(bridge.createdPlan.Tasks) != 2 {
		t.Fatalf("expected 2 planned tasks, got %d", len(bridge.createdPlan.Tasks))
	}

	status, ok := runtime.GetWorkloadStatus("workload-1")
	if !ok || status.Status != adapter.WorkloadStateQueued {
		t.Fatalf("unexpected initial status: %+v (ok=%v)", status, ok)
	}

	bridge.setProgress(adapter.JobProgress{
		Status:         "COMPLETED",
		TotalTasks:     2,
		CompletedTasks: 2,
	})
	runtime.PollOnce(context.Background())

	finalStatus, ok := runtime.GetWorkloadStatus("workload-1")
	if !ok || finalStatus.Status != adapter.WorkloadStateCompleted {
		t.Fatalf("unexpected final status: %+v", finalStatus)
	}
	result, ok := runtime.GetResult("workload-1")
	if !ok {
		t.Fatal("expected application result")
	}
	if result.Status != adapter.ApplicationResultStatusCompleted {
		t.Fatalf("unexpected result status: %s", result.Status)
	}
	if string(result.AggregatedOutput) != `{"total":3}` {
		t.Fatalf("unexpected aggregated output: %s", result.AggregatedOutput)
	}
	if result.Statistics.TotalTasks != 2 || result.Statistics.CompletedTasks != 2 {
		t.Fatalf("unexpected statistics: %+v", result.Statistics)
	}
	if len(runtime.ListWorkloads()) != 1 {
		t.Fatalf("expected one workload, got %d", len(runtime.ListWorkloads()))
	}
}

func TestWorkloadRuntimeResolvesUniqueAdapter(t *testing.T) {
	manifest := testManifest("com.example.unique", "unique-workload")
	applicationAdapter := &stubAdapter{
		manifest: manifest,
		plan: func(request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
			plan := validPlan(request.WorkloadID, manifest.ID)
			plan.WorkloadType = request.WorkloadType
			return plan, nil
		},
	}
	registry := adapter.NewAdapterRegistry()
	if err := registry.Register(applicationAdapter); err != nil {
		t.Fatal(err)
	}
	bridge := &stubBridge{progress: adapter.JobProgress{Status: "QUEUED"}}
	runtime := adapter.NewWorkloadRuntime(bridge, registry)

	request := adapter.WorkloadRequest{WorkloadID: "unique-1", WorkloadType: "unique-workload"}
	if _, err := runtime.SubmitWorkload(context.Background(), request); err != nil {
		t.Fatalf("submit without adapter ID: %v", err)
	}
	if bridge.createdPlan.AdapterID != manifest.ID {
		t.Fatalf("expected adapter %s, got %s", manifest.ID, bridge.createdPlan.AdapterID)
	}

	// A second adapter for the same workload type makes resolution ambiguous.
	second := &stubAdapter{manifest: testManifest("com.example.unique-two", "unique-workload")}
	if err := registry.Register(second); err != nil {
		t.Fatal(err)
	}
	ambiguous := adapter.WorkloadRequest{WorkloadID: "unique-2", WorkloadType: "unique-workload"}
	if _, err := runtime.SubmitWorkload(context.Background(), ambiguous); err == nil {
		t.Fatal("expected ambiguous adapter error")
	}
}

func TestWorkloadRuntimeRejectsInvalidPlans(t *testing.T) {
	manifest := testManifest("com.example.invalid", "invalid-workload")
	applicationAdapter := &stubAdapter{
		manifest: manifest,
		plan: func(request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
			return adapter.WorkloadPlan{
				WorkloadID:   request.WorkloadID,
				AdapterID:    manifest.ID,
				WorkloadType: request.WorkloadType,
				// No tasks: invalid.
			}, nil
		},
	}
	registry := adapter.NewAdapterRegistry()
	if err := registry.Register(applicationAdapter); err != nil {
		t.Fatal(err)
	}
	bridge := &stubBridge{}
	runtime := adapter.NewWorkloadRuntime(bridge, registry)

	_, err := runtime.SubmitWorkload(context.Background(), adapter.WorkloadRequest{
		WorkloadID:   "invalid-1",
		WorkloadType: "invalid-workload",
	})
	if err == nil {
		t.Fatal("expected invalid plan error")
	}
	status, ok := runtime.GetWorkloadStatus("invalid-1")
	if !ok || status.Status != adapter.WorkloadStateFailed {
		t.Fatalf("expected failed workload, got %+v", status)
	}
	if bridge.createdPlan.WorkloadID != "" {
		t.Fatal("invalid plan must not reach the scheduler bridge")
	}
}

func TestWorkloadRuntimeRecoversFromAdapterPanic(t *testing.T) {
	manifest := testManifest("com.example.panic", "panic-workload")
	applicationAdapter := &stubAdapter{
		manifest: manifest,
		plan: func(request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
			panic("boom")
		},
	}
	registry := adapter.NewAdapterRegistry()
	if err := registry.Register(applicationAdapter); err != nil {
		t.Fatal(err)
	}
	runtime := adapter.NewWorkloadRuntime(&stubBridge{}, registry)

	_, err := runtime.SubmitWorkload(context.Background(), adapter.WorkloadRequest{
		WorkloadID:   "panic-1",
		WorkloadType: "panic-workload",
	})
	if err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("expected panic recovery error, got %v", err)
	}
	status, ok := runtime.GetWorkloadStatus("panic-1")
	if !ok || status.Status != adapter.WorkloadStateFailed {
		t.Fatalf("expected failed workload, got %+v", status)
	}
}

func TestWorkloadRuntimeCancel(t *testing.T) {
	manifest := testManifest("com.example.cancel", "cancel-workload")
	applicationAdapter := &stubAdapter{
		manifest: manifest,
		plan: func(request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
			plan := validPlan(request.WorkloadID, manifest.ID)
			plan.WorkloadType = request.WorkloadType
			return plan, nil
		},
	}
	registry := adapter.NewAdapterRegistry()
	if err := registry.Register(applicationAdapter); err != nil {
		t.Fatal(err)
	}
	bridge := &stubBridge{progress: adapter.JobProgress{Status: "QUEUED"}}
	runtime := adapter.NewWorkloadRuntime(bridge, registry)

	if _, err := runtime.SubmitWorkload(context.Background(), adapter.WorkloadRequest{
		WorkloadID:   "cancel-1",
		WorkloadType: "cancel-workload",
	}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.CancelWorkload(context.Background(), "cancel-1"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if !bridge.wasCancelled() {
		t.Fatal("expected bridge cancel call")
	}
	status, _ := runtime.GetWorkloadStatus("cancel-1")
	if status.Status != adapter.WorkloadStateCancelled {
		t.Fatalf("unexpected status %s", status.Status)
	}
	if err := runtime.CancelWorkload(context.Background(), "missing"); !errors.Is(err, adapter.ErrWorkloadNotFound) {
		t.Fatalf("expected ErrWorkloadNotFound, got %v", err)
	}
}

func TestIsRecoverableAdapterError(t *testing.T) {
	recoverable := &adapter.AdapterError{AdapterID: "a", Operation: "plan", Err: errors.New("transient"), Recoverable: true}
	if !adapter.IsRecoverable(recoverable) {
		t.Fatal("expected recoverable error")
	}
	if adapter.IsRecoverable(errors.New("plain")) {
		t.Fatal("expected non-recoverable error")
	}
}

// stubAdapter is a configurable in-memory ApplicationAdapter.
type stubAdapter struct {
	adapter.BaseAdapter
	manifest  adapter.AdapterManifest
	plan      func(adapter.WorkloadRequest) (adapter.WorkloadPlan, error)
	aggregate func(adapter.WorkloadPlan, []adapter.TaskResult) (adapter.ApplicationResult, error)
}

func (s *stubAdapter) Manifest() adapter.AdapterManifest {
	return s.manifest
}

func (s *stubAdapter) Plan(_ context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	if s.plan != nil {
		return s.plan(request)
	}
	return validPlan(request.WorkloadID, s.manifest.ID), nil
}

func (s *stubAdapter) Validate(context.Context, adapter.WorkloadPlan) error {
	return nil
}

func (s *stubAdapter) AggregateResults(_ context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	if s.aggregate != nil {
		return s.aggregate(plan, results)
	}
	return adapter.ApplicationResult{Status: adapter.ApplicationResultStatusCompleted}, nil
}

// stubBridge is a configurable WorkloadBridge for runtime tests.
type stubBridge struct {
	mu          sync.Mutex
	createdPlan adapter.WorkloadPlan
	progress    adapter.JobProgress
	results     []adapter.TaskResult
	createErr   error
	cancelled   bool
}

func (b *stubBridge) CreatePlannedJob(_ context.Context, plan adapter.WorkloadPlan) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.createErr != nil {
		return b.createErr
	}
	b.createdPlan = plan
	return nil
}

func (b *stubBridge) GetJobProgress(context.Context, string) (adapter.JobProgress, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.progress, b.progress.Status != "", nil
}

func (b *stubBridge) GetTaskResults(context.Context, string) ([]adapter.TaskResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]adapter.TaskResult(nil), b.results...), nil
}

func (b *stubBridge) CancelJob(context.Context, string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cancelled = true
	return nil
}

func (b *stubBridge) setProgress(progress adapter.JobProgress) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.progress = progress
}

func (b *stubBridge) wasCancelled() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cancelled
}

