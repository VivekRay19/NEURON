package integration_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/dashboard"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// TestAssetLifecycleEndToEnd tests the complete asset lifecycle:
// Host uploads input -> Coordinator stores -> Worker downloads -> Worker executes -> Worker uploads output -> Host retrieves output
func TestAssetLifecycleEndToEnd(t *testing.T) {
	ctx := context.Background()

	// Create temporary database
	db, err := storage.Open(filepath.Join(t.TempDir(), "asset_lifecycle_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	// Start coordinator
	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  time.Minute,
	}, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("start coordinator: %v", err)
	}
	defer coord.Shutdown()

	// Register a simple test adapter that uses input assets
	testAdapter := newTestAssetAdapter()
	if err := coord.RegisterAdapter(testAdapter); err != nil {
		t.Fatalf("register adapter: %v", err)
	}

	// Register worker
	workerID := "asset-lifecycle-worker"
	regResp, err := coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:               workerID,
		Hostname:               workerID,
		CpuCores:               2,
		MaxConcurrentTasks:     2,
		AuthToken:              "test-token",
		SupportedWorkloadTypes: []string{"test-process-asset"},
	})
	if err != nil {
		t.Fatalf("register worker: %v", err)
	}
	if !regResp.Success {
		t.Fatalf("register worker failed: %s", regResp.Message)
	}
	workerCredential := regResp.Credential
	if workerCredential == "" {
		t.Fatal("expected worker credential in registration response")
	}
	t.Logf("Worker registered with credential: %s", workerCredential[:16]+"...")

	// Set up HTTP handler for API testing
	setupManager := setup.NewSetupManager()
	procManager := process.NewProcessManager()
	discoverySvc := discovery.NewMDNSDiscoveryService("asset-lifecycle-test", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)
	_, err = sessionMgr.CreateUser("admin", "admin12345678", security.RoleAdmin)
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}
	defer setupManager.Shutdown()
	defer procManager.Shutdown()
	defer discoverySvc.Shutdown()

	handler := dashboard.NewHandler(coord, setupManager, procManager, discoverySvc, sessionMgr, nil, "127.0.0.1:8080", "http://127.0.0.1:8080")
	mux := http.NewServeMux()
	mux.Handle("/api/", handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	// Authenticate as Host (browser session)
	client, csrfToken := authenticateTestUser(t, server, sessionMgr)

	// ===== STEP 1: Host uploads input file via /api/assets/ingest =====
	inputContent := "Hello, NEURON asset pipeline!\nThis is a test input file.\n"
	inputSHA256 := sha256.Sum256([]byte(inputContent))
	inputSHA256Hex := hex.EncodeToString(inputSHA256[:])

	// Create multipart form for asset ingestion
	var ingestBody bytes.Buffer
	ingestWriter := multipart.NewWriter(&ingestBody)
	ingestWriter.WriteField("name", "test_input.txt")
	ingestWriter.WriteField("content_type", "text/plain")
	part, err := ingestWriter.CreateFormFile("file", "test_input.txt")
	if err != nil {
		t.Fatalf("create ingest form file: %v", err)
	}
	if _, err := io.Copy(part, bytes.NewReader([]byte(inputContent))); err != nil {
		t.Fatalf("copy ingest file: %v", err)
	}
	if err := ingestWriter.Close(); err != nil {
		t.Fatalf("close ingest writer: %v", err)
	}

	ingestReq, _ := http.NewRequest(http.MethodPost, server.URL+"/api/assets/ingest", &ingestBody)
	ingestReq.Header.Set("Content-Type", ingestWriter.FormDataContentType())
	// Cookie jar will automatically add the session cookie
	ingestReq.Header.Set("X-CSRF-Token", csrfToken)

	ingestResp, err := client.Do(ingestReq)
	if err != nil {
		t.Fatalf("ingest asset: %v", err)
	}
	defer ingestResp.Body.Close()

	if ingestResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(ingestResp.Body)
		t.Fatalf("ingest asset: HTTP %s: %s", ingestResp.Status, string(body))
	}

	var ingestResult struct {
		AssetID      string `json:"asset_id"`
		SHA256       string `json:"sha256"`
		SizeBytes    int64  `json:"size_bytes"`
		ContentType  string `json:"content_type"`
		OriginalName string `json:"original_name"`
	}
	if err := json.NewDecoder(ingestResp.Body).Decode(&ingestResult); err != nil {
		t.Fatalf("decode ingest response: %v", err)
	}

	if ingestResult.SHA256 != inputSHA256Hex {
		t.Fatalf("SHA256 mismatch: expected %s, got %s", inputSHA256Hex, ingestResult.SHA256)
	}
	if ingestResult.AssetID == "" {
		t.Fatal("expected asset_id in ingest response")
	}
	t.Logf("Host ingested asset: asset_id=%s sha256=%s", ingestResult.AssetID, ingestResult.SHA256)

	// ===== STEP 2: Host submits workload with input asset reference =====
	workloadID := fmt.Sprintf("asset-lifecycle-%d", time.Now().UnixNano())
	workloadRequest := adapter.WorkloadRequest{
		WorkloadID:   workloadID,
		AdapterID:    testAdapter.Manifest().ID,
		WorkloadType: "test-asset-processing",
		Config: map[string]any{
			"input_asset_name": "test_input.txt",
		},
		Priority:    5,
		ShareWeight: 2,
		// Include input asset reference for the adapter
		// The desktop service would put this in Config["_input_assets"]
	}
	// Manually add _input_assets to Config to simulate desktop service
	workloadRequest.Config["_input_assets"] = []map[string]any{
		{
			"asset_id":      ingestResult.AssetID,
			"sha256":        ingestResult.SHA256,
			"size_bytes":    ingestResult.SizeBytes,
			"content_type":  ingestResult.ContentType,
			"original_name": ingestResult.OriginalName,
			"name":          "test_input.txt",
		},
	}

	workloadBody, _ := json.Marshal(workloadRequest)
	submitReq, _ := http.NewRequest(http.MethodPost, server.URL+"/api/adapters/workloads", bytes.NewReader(workloadBody))
	submitReq.Header.Set("Content-Type", "application/json")
	submitReq.Header.Set("X-CSRF-Token", csrfToken)

	submitResp, err := client.Do(submitReq)
	if err != nil {
		t.Fatalf("submit workload: %v", err)
	}
	defer submitResp.Body.Close()

	if submitResp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(submitResp.Body)
		t.Fatalf("submit workload: HTTP %s: %s", submitResp.Status, string(body))
	}

	var submitResult struct {
		WorkloadID string `json:"workload_id"`
	}
	if err := json.NewDecoder(submitResp.Body).Decode(&submitResult); err != nil {
		t.Fatalf("decode submit response: %v", err)
	}
	t.Logf("Workload submitted: %s", submitResult.WorkloadID)

	// ===== STEP 3: Worker processes the task (simulate worker agent) =====
	// Poll the workload runtime to trigger task creation
	coord.WorkloadRuntime().PollOnce(ctx)

	// Get the job ID (same as workload ID for adapter workloads)
	jobID := submitResult.WorkloadID

	// Wait for tasks to be created
	var taskIDs []string
	for i := 0; i < 10; i++ {
		tasks := coord.GetJobTasks(jobID)
		if len(tasks) > 0 {
			for _, task := range tasks {
				taskIDs = append(taskIDs, task["task_id"].(string))
			}
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(taskIDs) == 0 {
		t.Fatal("no tasks created for workload")
	}
	t.Logf("Tasks created: %v", taskIDs)

	var outputSHA256Hex string

	// Simulate worker leasing and executing tasks
	for _, taskID := range taskIDs {
		// Worker leases the task
		leaseResp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           workerID,
			SupportedTaskTypes: []string{"test-process-asset"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		t.Logf("LeaseTask response: HasTask=%v TaskId=%s LeaseId=%s", leaseResp.HasTask, leaseResp.TaskId, leaseResp.LeaseId)
		if !leaseResp.HasTask {
			t.Fatalf("no task available for leasing")
		}
		if leaseResp.TaskId != taskID {
			t.Logf("Leased different task: %s (expected %s)", leaseResp.TaskId, taskID)
			taskID = leaseResp.TaskId // Use the actual leased task ID
		}
		leaseID := leaseResp.LeaseId
		if leaseID == "" {
			t.Fatalf("lease_id is empty in LeaseTask response")
		}
		t.Logf("Worker leased task %s with lease %s", taskID, leaseID)

		// Get task details to see input artifacts
		task, ok := coord.TaskQueue().GetTask(taskID)
		if !ok {
			t.Fatalf("task not found: %s", taskID)
		}
		t.Logf("Task payload: %s", string(task.Payload))

		// Simulate worker downloading input asset using credential
		// In real flow, WorkerAgent would do this automatically
		assetResp, err := downloadAssetWithCredential(client, server.URL, workerCredential, ingestResult.AssetID)
		if err != nil {
			t.Fatalf("download asset: %v", err)
		}
		if string(assetResp) != inputContent {
			t.Fatalf("downloaded asset content mismatch: got %q", string(assetResp))
		}
		t.Logf("Worker downloaded input asset (%d bytes)", len(assetResp))

		// Execute the task (simulate test executor)
		outputContent := "Processed: " + inputContent
		outputSHA256 := sha256.Sum256([]byte(outputContent))
		outputSHA256Hex = hex.EncodeToString(outputSHA256[:])

		// Simulate worker uploading output asset
		uploadResp, err := uploadAssetWithCredential(client, server.URL, workerCredential, taskID, leaseID, "output.txt", []byte(outputContent), outputSHA256Hex, "text/plain")
		if err != nil {
			t.Fatalf("upload output asset: %v", err)
		}
		if uploadResp.AssetID == "" {
			t.Fatal("expected asset_id in upload response")
		}
		if uploadResp.SHA256 != outputSHA256Hex {
			t.Fatalf("upload response SHA256 mismatch: expected %s, got %s", outputSHA256Hex, uploadResp.SHA256)
		}
		t.Logf("Worker uploaded output asset: asset_id=%s", uploadResp.AssetID)

		// Worker submits task result with output artifact reference
		resultReq := &v1.SubmitResultRequest{
			WorkerId:        workerID,
			TaskId:          taskID,
			LeaseId:         leaseID,
			Result:          []byte(`{"status": "success"}`),
			ExecutionTimeMs: 100,
			OutputArtifacts: []*v1.OutputArtifactReference{
				{
					AssetId:          uploadResp.AssetID,
					Name:             "output.txt",
					Sha256:           uploadResp.SHA256,
					SizeBytes:        int64(len(outputContent)),
					ContentType:      "text/plain",
					StorageReference: "asset://" + uploadResp.AssetID,
				},
			},
		}
		submitResultResp, err := coord.SubmitResult(ctx, resultReq)
		if err != nil {
			t.Fatalf("submit result: %v", err)
		}
		if !submitResultResp.Accepted {
			t.Fatalf("submit result failed: %s", submitResultResp.Message)
		}
		t.Logf("Worker submitted result for task %s", taskID)
	}

	// ===== STEP 4: Host retrieves outputs via /api/jobs/{jobID}/outputs =====
	// Poll to ensure aggregation completes
	coord.WorkloadRuntime().PollOnce(ctx)

	outputsReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/jobs/"+jobID+"/outputs", nil)

	outputsResp, err := client.Do(outputsReq)
	if err != nil {
		t.Fatalf("get job outputs: %v", err)
	}
	defer outputsResp.Body.Close()

	if outputsResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(outputsResp.Body)
		t.Fatalf("get job outputs: HTTP %s: %s", outputsResp.Status, string(body))
	}

	var outputs []struct {
		AssetID      string `json:"asset_id"`
		SHA256       string `json:"sha256"`
		SizeBytes    int64  `json:"size_bytes"`
		ContentType  string `json:"content_type"`
		OriginalName string `json:"original_name"`
		TaskID       string `json:"task_id"`
	}
	if err := json.NewDecoder(outputsResp.Body).Decode(&outputs); err != nil {
		t.Fatalf("decode outputs response: %v", err)
	}

	if len(outputs) == 0 {
		t.Fatal("expected at least one output artifact")
	}

	// Verify output matches
	found := false
	for _, out := range outputs {
		if out.SHA256 == outputSHA256Hex {
			found = true
			t.Logf("Found matching output: asset_id=%s sha256=%s", out.AssetID, out.SHA256)
			break
		}
	}
	if !found {
		t.Fatalf("expected output with SHA256 %s not found in job outputs: %+v", outputSHA256Hex, outputs)
	}

	// ===== STEP 5: Host downloads the output file and verifies content =====
	outputAssetID := outputs[0].AssetID
	downloadResp, err := downloadAssetWithSession(client, server.URL, outputAssetID)
	if err != nil {
		t.Fatalf("download output asset: %v", err)
	}
	expectedOutputContent := "Processed: " + inputContent
	if string(downloadResp) != expectedOutputContent {
		t.Fatalf("downloaded output content mismatch: got %q, expected %q", string(downloadResp), expectedOutputContent)
	}
	t.Logf("Host downloaded and verified output asset (%d bytes)", len(downloadResp))

	t.Log("Asset lifecycle end-to-end test PASSED")
}

func downloadAssetWithCredential(client *http.Client, serverURL, credential, assetID string) ([]byte, error) {
	req, _ := http.NewRequest(http.MethodGet, serverURL+"/api/assets/download/"+assetID, nil)
	if credential != "" {
		req.Header.Set("Authorization", "Bearer "+credential)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, string(body))
	}
	return io.ReadAll(resp.Body)
}

func downloadAssetWithSession(client *http.Client, serverURL string, assetID string) ([]byte, error) {
	req, _ := http.NewRequest(http.MethodGet, serverURL+"/api/assets/download/"+assetID, nil)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, string(body))
	}
	return io.ReadAll(resp.Body)
}

func uploadAssetWithCredential(client *http.Client, serverURL, credential, taskID, leaseID, name string, content []byte, expectedSHA256, contentType string) (*assetUploadResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	
	// Write form fields
	fields := map[string]string{
		"task_id":      taskID,
		"lease_id":     leaseID,
		"name":         name,
		"sha256":       expectedSHA256,
		"content_type": contentType,
		"size":         fmt.Sprintf("%d", len(content)),
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("write field %s: %w", key, err)
		}
	}
	
	// Write file
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(content)); err != nil {
		return nil, fmt.Errorf("copy file to form: %w", err)
	}
	
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	req, _ := http.NewRequest(http.MethodPost, serverURL+"/api/assets", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+credential)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result assetUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

type assetUploadResponse struct {
	AssetID     string `json:"asset_id"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
	Status      string `json:"status"`
}

// testAssetAdapter is a simple adapter for testing asset processing.
type testAssetAdapter struct {
	manifest adapter.AdapterManifest
}

func newTestAssetAdapter() *testAssetAdapter {
	return &testAssetAdapter{
		manifest: adapter.AdapterManifest{
			ID:                       "com.neuron.test.asset-processing",
			Name:                     "Test Asset Processor",
			Version:                  "1.0.0",
			Description:              "Processes input assets and produces output",
			Publisher:                "NEURON Test",
			SupportedWorkloadTypes:   []string{"test-asset-processing"},
			RequiredCapabilities:     []string{},
			SupportedOS:              []string{"windows", "linux", "darwin"},
			SupportedArch:            []string{"amd64"},
			SupportsDiscovery:        false,
			SupportsAggregation:      true,
			SupportsCheckpointing:    false,
			RequiredPermissions:      []string{},
			APIVersion:               adapter.AdapterAPIVersion,
		},
	}
}

func (a *testAssetAdapter) Manifest() adapter.AdapterManifest {
	return a.manifest
}

func (a *testAssetAdapter) OptionalCapabilities() []adapter.AdapterCapability {
	return []adapter.AdapterCapability{
		adapter.CapabilityPlanning,
		adapter.CapabilityDependencies,
	}
}

func (a *testAssetAdapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
	return nil, nil
}

func (a *testAssetAdapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
	// Create a single task that processes the input asset
	taskID := request.WorkloadID + "-task-0"
	payload := map[string]any{
		"input_asset_name": request.Config["input_asset_name"],
	}
	payloadBytes, _ := json.Marshal(payload)

	return adapter.WorkloadPlan{
		WorkloadID:     request.WorkloadID,
		AdapterID:      a.manifest.ID,
		AdapterVersion: a.manifest.Version,
		WorkloadType:   request.WorkloadType,
		JobConfig: adapter.JobConfig{
			JobType:       "test-asset-processing",
			Priority:      request.Priority,
			ShareWeight:   request.ShareWeight,
			TaskBatchSize: 1,
		},
		Tasks: []adapter.TaskDefinition{
			{
				TaskID:   taskID,
				TaskType: "test-process-asset",
				Payload:  payloadBytes,
				ResourceNeeds: adapter.ResourceRequirements{
					CPUCores:     0.5,
					MemoryBytes:  64 * 1024 * 1024,
					DiskBytes:    10 * 1024 * 1024,
				},
				MaxRetries: 3,
				Timeout:    5 * time.Minute,
			},
		},
		// InputDependencies will be populated by WorkloadRuntime.mergeHostInputAssets
		ResultExpectations: adapter.ResultExpectations{
			ExpectedTaskCount:    1,
			RequiredResultFields: []string{"status"},
		},
	}, nil
}

func (a *testAssetAdapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
	return nil
}

func (a *testAssetAdapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
	return adapter.ApplicationResult{
		WorkloadID: plan.WorkloadID,
		Status:     adapter.ApplicationResultStatusCompleted,
		Results:    results,
	}, nil
}

func (a *testAssetAdapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
	return nil
}



