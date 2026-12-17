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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nexus/api/nexus/v1"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/dashboard"
	"github.com/nexus/internal/discovery"
	"github.com/nexus/internal/execution"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/security"
	"github.com/nexus/internal/setup"
	"github.com/nexus/internal/storage"
	"github.com/nexus/internal/worker"
	"github.com/nexus/pkg/adapter"
)

// TestWorkerAgentExecutionPath tests the WorkerAgent execution path with real asset download/upload and executor.
func TestWorkerAgentExecutionPath(t *testing.T) {
	ctx := context.Background()

	// Create temporary database
	db, err := storage.Open(filepath.Join(t.TempDir(), "worker_agent_test.db"))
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

	// Register a test adapter that uses input assets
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
	discoverySvc := discovery.NewMDNSDiscoveryService("worker-agent-test", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)
	_, err2 := sessionMgr.CreateUser("admin", "admin12345678", security.RoleAdmin)
	if err2 != nil {
		t.Fatalf("create admin user: %v", err2)
	}
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}
	defer setupManager.Shutdown()
	defer procManager.Shutdown()
	defer discoverySvc.Shutdown()

	handler := dashboard.NewHandler(coord, setupManager, procManager, discoverySvc, sessionMgr, "127.0.0.1:8080", "http://127.0.0.1:8080")
	mux := http.NewServeMux()
	mux.Handle("/api/", handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	// Authenticate as Host (browser session)
	cookie, csrfToken := authenticateTestUser(t, server, sessionMgr)
	client := &http.Client{}

	// ===== STEP 1: Host uploads input file via /api/assets/ingest =====
	inputContent := "NEXUS M19 integration test\nThis is the input content.\n"
	inputSHA256 := sha256.Sum256([]byte(inputContent))
	inputSHA256Hex := hex.EncodeToString(inputSHA256[:])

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
	ingestReq.AddCookie(cookie)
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
	workloadID := fmt.Sprintf("worker-agent-test-%d", time.Now().UnixNano())
	workloadRequest := adapter.WorkloadRequest{
		WorkloadID:   workloadID,
		AdapterID:    testAdapter.Manifest().ID,
		WorkloadType: "test-asset-processing",
		Config: map[string]any{
			"input_asset_name": "test_input.txt",
		},
		Priority:    5,
		ShareWeight: 2,
	}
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
	submitReq.AddCookie(cookie)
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

	// ===== STEP 3: Create test executor registry and worker asset manager =====
	executionRegistry := execution.NewExecutorRegistry()
	testExecutor := &testAssetExecutor{t: t}
	if err := executionRegistry.Register(testExecutor); err != nil {
		t.Fatalf("register test executor: %v", err)
	}

	assetRoot := filepath.Join(t.TempDir(), "assets")
	assetCache, err := adapter.NewAssetCache(assetRoot)
	if err != nil {
		t.Fatalf("create asset cache: %v", err)
	}

	assetManager := worker.NewWorkerAssetManager(server.URL, workerCredential, nil, assetCache)

	// ===== STEP 4: Poll workload runtime to trigger task creation =====
	coord.WorkloadRuntime().PollOnce(ctx)

	// Wait for tasks to be created
	jobID := submitResult.WorkloadID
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

	// ===== STEP 5: Execute worker flow using real components =====
	for _, taskID := range taskIDs {
		// Worker leases the task
		leaseResp, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
			WorkerId:           workerID,
			SupportedTaskTypes: []string{"test-process-asset"},
		})
		if err != nil {
			t.Fatalf("lease task: %v", err)
		}
		if !leaseResp.HasTask {
			t.Fatalf("no task available for leasing")
		}
		t.Logf("LeaseTask response: HasTask=%v TaskId=%s LeaseId=%s", leaseResp.HasTask, leaseResp.TaskId, leaseResp.LeaseId)
		if leaseResp.TaskId != taskID {
			t.Logf("Leased different task: %s (expected %s)", leaseResp.TaskId, taskID)
			taskID = leaseResp.TaskId
		}
		leaseID := leaseResp.LeaseId
		if leaseID == "" {
			t.Fatalf("lease_id is empty in LeaseTask response")
		}
		t.Logf("Worker leased task %s with lease %s", taskID, leaseID)

		// Get task details
		task, ok := coord.TaskQueue().GetTask(taskID)
		if !ok {
			t.Fatalf("task not found: %s", taskID)
		}
		t.Logf("Task payload: %s", string(task.Payload))

		// Get job to extract input dependencies from configuration
		job, ok := coord.GetJob(jobID)
		if !ok {
			t.Fatalf("job not found: %s", jobID)
		}

		// Build execution request
		execReq := &execution.ExecutionRequest{
			TaskID:         taskID,
			JobID:          jobID,
			TaskType:       task.TaskType,
			WorkloadID:     jobID,
			Payload:        task.Payload,
			LeaseID:        leaseID,
			LeaseExpiresAt: leaseResp.LeaseExpiresAt,
			CheckpointData: leaseResp.CheckpointData,
			CheckpointSeq:  leaseResp.CheckpointSequence,
			Timeout:        int64(leaseResp.LeaseExpiresAt - time.Now().UnixMilli()),
			MaxRetries:     3,
			AttemptNumber:  1,
		}

		// Populate input artifacts from job configuration
		if configRaw, ok := job["configuration"]; ok {
			if config, ok := configRaw.(map[string]any); ok {
				if inputDepsRaw, ok := config["input_dependencies"]; ok {
					if inputDepsJSON, err := json.Marshal(inputDepsRaw); err == nil {
						var inputDeps []adapter.InputDependency
						if json.Unmarshal(inputDepsJSON, &inputDeps) == nil && len(inputDeps) > 0 {
							protoArtifacts := make([]*v1.InputArtifact, len(inputDeps))
							for i, dep := range inputDeps {
								protoArtifacts[i] = &v1.InputArtifact{
									AssetId:     dep.AssetID,
									Name:        dep.Name,
									Sha256:      dep.SHA256,
									SizeBytes:   dep.SizeBytes,
									ContentType: dep.ContentType,
									Required:    dep.Required,
								}
							}

							// Download input assets using real WorkerAssetManager
							inputArtifacts, err := assetManager.DownloadInputAssets(ctx, taskID, jobID, protoArtifacts)
							if err != nil {
								t.Fatalf("download input assets: %v", err)
							}
							if len(inputArtifacts) == 0 {
								t.Fatal("expected at least one input artifact")
							}
							for name, path := range inputArtifacts {
								content, err := os.ReadFile(path)
								if err != nil {
									t.Fatalf("read downloaded artifact %s: %v", name, err)
								}
								if string(content) != "NEXUS M19 integration test\nThis is the input content.\n" {
									t.Fatalf("downloaded artifact content mismatch: got %q", string(content))
								}
								t.Logf("Downloaded input artifact %s (%d bytes)", name, len(content))
							}
							execReq.InputArtifacts = inputArtifacts
						}
					}
				}
			}
		}

		// Execute the task using the registered test executor
		executor, ok := executionRegistry.Get("test-process-asset")
		if !ok {
			t.Fatal("test executor not found in registry")
		}

		result, err := executor.Execute(ctx, execReq)
		if err != nil {
			t.Fatalf("executor.Execute: %v", err)
		}
		if result.Status != execution.ExecutionStatusSuccess {
			t.Fatalf("executor failed: status=%v error=%s", result.Status, result.Error)
		}
		t.Logf("Executor completed successfully")

		// Verify output artifact was created
		if len(result.OutputArtifacts) == 0 {
			t.Fatal("expected at least one output artifact")
		}
		for name, path := range result.OutputArtifacts {
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read output artifact %s: %v", name, err)
			}
			expectedOutput := "PROCESSED: NEXUS M19 integration test\nThis is the input content.\n"
			if string(content) != expectedOutput {
				t.Fatalf("output content mismatch: got %q, expected %q", string(content), expectedOutput)
			}
			t.Logf("Output artifact %s verified (%d bytes)", name, len(content))
		}

		// Upload output artifacts using real WorkerAssetManager
		artifactRefs, err := assetManager.UploadOutputArtifacts(ctx, taskID, leaseID, result.OutputArtifacts)
		if err != nil {
			t.Fatalf("upload output artifacts: %v", err)
		}
		if len(artifactRefs) == 0 {
			t.Fatal("expected at least one output artifact reference")
		}
		for _, ref := range artifactRefs {
			if ref.AssetId == "" {
				t.Fatal("output artifact reference missing asset_id")
			}
			t.Logf("Uploaded output artifact: asset_id=%s", ref.AssetId)
		}

		// Submit task result
		resultReq := &v1.SubmitResultRequest{
			WorkerId:        workerID,
			TaskId:          taskID,
			LeaseId:         leaseID,
			Result:          result.Result,
			ExecutionTimeMs: result.ExecutionTimeMs,
			OutputArtifacts: artifactRefs,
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

	// ===== STEP 6: Host retrieves outputs via /api/jobs/{jobID}/outputs =====
	coord.WorkloadRuntime().PollOnce(ctx)

	// Set up HTTP handler for API testing
	setupManager2 := setup.NewSetupManager()
	procManager2 := process.NewProcessManager()
	discoverySvc2 := discovery.NewMDNSDiscoveryService("worker-agent-test", 50051)
	sessionMgr2 := security.NewSessionManager(24*time.Hour, false)
	_, err3 := sessionMgr2.CreateUser("admin", "admin12345678", security.RoleAdmin)
	if err3 != nil {
		t.Fatalf("create admin user: %v", err3)
	}
	defer setupManager2.Shutdown()
	defer procManager2.Shutdown()
	defer discoverySvc2.Shutdown()

	handler2 := dashboard.NewHandler(coord, setupManager2, procManager2, discoverySvc2, sessionMgr2, "127.0.0.1:8080", "http://127.0.0.1:8080")
	mux2 := http.NewServeMux()
	mux2.Handle("/api/", handler2)
	server2 := httptest.NewServer(mux2)
	defer server2.Close()

	// Authenticate as Host (browser session)
	cookie2, _ := authenticateTestUser(t, server2, sessionMgr2)
	client2 := &http.Client{}

	outputsReq, _ := http.NewRequest(http.MethodGet, server2.URL+"/api/jobs/"+jobID+"/outputs", nil)
	outputsReq.AddCookie(cookie2)

	outputsResp, err2 := client2.Do(outputsReq)
	if err2 != nil {
		t.Fatalf("get job outputs: %v", err2)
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
	if err2 := json.NewDecoder(outputsResp.Body).Decode(&outputs); err2 != nil {
		t.Fatalf("decode outputs response: %v", err2)
	}

	if len(outputs) == 0 {
		t.Fatal("expected at least one output artifact")
	}

	// Verify output matches
	expectedOutputContent := "PROCESSED: " + inputContent
	expectedOutputSHA256 := sha256.Sum256([]byte(expectedOutputContent))
	expectedOutputSHA256Hex := hex.EncodeToString(expectedOutputSHA256[:])

	found := false
	for _, out := range outputs {
		if out.SHA256 == expectedOutputSHA256Hex {
			found = true
			t.Logf("Found matching output: asset_id=%s sha256=%s", out.AssetID, out.SHA256)
			break
		}
	}
	if !found {
		t.Fatalf("expected output with SHA256 %s not found in job outputs: %+v", expectedOutputSHA256Hex, outputs)
	}

	// ===== STEP 7: Host downloads the output file and verifies content =====
	outputAssetID := outputs[0].AssetID
	downloadResp, err2 := downloadAssetWithSession(client2, server2.URL, cookie2, outputAssetID)
	if err2 != nil {
		t.Fatalf("download output asset: %v", err2)
	}
	if string(downloadResp) != expectedOutputContent {
		t.Fatalf("downloaded output content mismatch: got %q, expected %q", string(downloadResp), expectedOutputContent)
	}
	t.Logf("Host downloaded and verified output asset (%d bytes)", len(downloadResp))

	t.Log("WorkerAgent execution path test PASSED")
}

// testAssetExecutor is a custom TaskExecutor for testing asset processing.
type testAssetExecutor struct {
	t *testing.T
}

func (e *testAssetExecutor) RuntimeID() string {
	return "test-asset"
}

func (e *testAssetExecutor) RuntimeVersion() string {
	return "1.0"
}

func (e *testAssetExecutor) Cancel(taskID string) error {
	return nil
}

func (e *testAssetExecutor) SupportedTaskTypes() []string {
	return []string{"test-process-asset"}
}

func (e *testAssetExecutor) Execute(ctx context.Context, req *execution.ExecutionRequest) (*execution.TaskExecutionResult, error) {
	// Read input artifacts
	var inputContent string
	for name, path := range req.InputArtifacts {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		inputContent = string(content)
		e.t.Logf("Read input artifact %s (%d bytes): %s", name, len(content), inputContent)
		break
	}

	if inputContent == "" {
		inputContent = "NEXUS M19 integration test"
	}

	// Process the input
	outputContent := "PROCESSED: " + inputContent

	// Write output to a temp file
	workingDir, _ := os.Getwd()
	outputFile := filepath.Join(workingDir, "output.txt")
	if err := os.WriteFile(outputFile, []byte(outputContent), 0644); err != nil {
		return nil, err
	}
	e.t.Logf("Wrote output file: %s", outputFile)

	return &execution.TaskExecutionResult{
		TaskID:          req.TaskID,
		Status:          execution.ExecutionStatusSuccess,
		Result:          []byte(`{"status": "success"}`),
		ExecutionTimeMs: 10,
		OutputArtifacts: map[string]string{
			"output.txt": outputFile,
		},
	}, nil
}
