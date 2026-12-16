package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nexus/api/nexus/v1"
	batchtext "github.com/nexus/examples/adapters/batch-text-analysis"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/dashboard"
	"github.com/nexus/internal/discovery"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/security"
	"github.com/nexus/internal/setup"
	"github.com/nexus/internal/storage"
	"github.com/nexus/pkg/adapter"
)

// authenticateTestUser authenticates as admin and returns the session cookie and CSRF token.
func authenticateTestUser(t *testing.T, srv *httptest.Server, sessionMgr *security.SessionManager) (*http.Cookie, string) {
	t.Helper()

	payload := map[string]string{
		"username": "admin",
		"password": "admin12345678",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Login failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Extract session cookie
	var sessionCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "nexus_session" {
			sessionCookie = cookie
			break
		}
	}
	if sessionCookie == nil {
		t.Fatal("No session cookie returned")
	}

	// Extract CSRF token from response
	var loginResp struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("Failed to decode login response: %v", err)
	}

	return sessionCookie, loginResp.CSRFToken
}

// TestAdapterWorkloadEndToEnd submits the bundled example adapter's workload
// through the HTTP API, executes its tasks through the real coordinator lease
// and result path with two logical workers, and verifies aggregation and the
// adapter/workload API surface.
func TestAdapterWorkloadEndToEnd(t *testing.T) {
	ctx := context.Background()

	db, err := storage.Open(filepath.Join(t.TempDir(), "adapter_test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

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

	applicationAdapter := batchtext.NewAdapter()
	if err := coord.RegisterAdapter(applicationAdapter); err != nil {
		t.Fatalf("register adapter: %v", err)
	}

	workerIDs := []string{"adapter-worker-1", "adapter-worker-2"}
	for _, workerID := range workerIDs {
		response, err := coord.RegisterWorker(ctx, &v1.RegisterWorkerRequest{
			WorkerId:           workerID,
			Hostname:           workerID,
			CpuCores:           2,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("register worker %s: %v", workerID, err)
		}
		if !response.Success {
			t.Fatalf("register worker %s: %s", workerID, response.Message)
		}
	}

	inputDir := t.TempDir()
	writeTextFile(t, filepath.Join(inputDir, "alpha.txt"), "alpha beta gamma\nbatch analysis runs on workers\n")
	writeTextFile(t, filepath.Join(inputDir, "beta.txt"), "distributed workloads\nadapters create plans\n")
	writeTextFile(t, filepath.Join(inputDir, "sub", "gamma.txt"), "nested file content\nthird task payload\n")

	setupManager := setup.NewSetupManager()
	procManager := process.NewProcessManager()
	discoverySvc := discovery.NewMDNSDiscoveryService("adapter-test", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)
	// Create a test admin user
	_, err = sessionMgr.CreateUser("admin", "admin12345678", security.RoleAdmin)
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

	// Authenticate
	cookie, csrfToken := authenticateTestUser(t, server, sessionMgr)
	client := &http.Client{}

	// Adapter catalog endpoints.
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/adapters", nil)
	req.AddCookie(cookie)
	adaptersResponse, err := client.Do(req)
	if err != nil {
		t.Fatalf("list adapters: %v", err)
	}
	defer adaptersResponse.Body.Close()
	if adaptersResponse.StatusCode != http.StatusOK {
		t.Fatalf("list adapters: HTTP %s", adaptersResponse.Status)
	}
	var adapters []map[string]any
	if err := json.NewDecoder(adaptersResponse.Body).Decode(&adapters); err != nil {
		t.Fatalf("decode adapters: %v", err)
	}
	if len(adapters) != 1 || adapters[0]["id"] != "com.nexus.example.batch-text-analysis" {
		t.Fatalf("unexpected adapters response: %+v", adapters)
	}

	adapterID := "com.nexus.example.batch-text-analysis"
	detailResponse, err := http.Get(server.URL + "/api/adapters/" + adapterID)
	if err != nil {
		t.Fatalf("adapter detail: %v", err)
	}
	detailResponse.Body.Close()
	if detailResponse.StatusCode != http.StatusOK {
		t.Fatalf("adapter detail: HTTP %s", detailResponse.Status)
	}

	discoverResponse, err := http.Post(server.URL+"/api/adapters/"+adapterID+"/discover", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	body, _ := io.ReadAll(discoverResponse.Body)
	discoverResponse.Body.Close()
	t.Logf("discover response: %s", string(body))
	var discovered []adapter.DiscoveredWorkload
	if err := json.Unmarshal(body, &discovered); err != nil {
		t.Fatalf("decode discovery: %v", err)
	}
	if len(discovered) == 0 || discovered[0].AdapterID != adapterID {
		t.Fatalf("unexpected discovery results: %+v", discovered)
	}

	// Invalid request bodies must be rejected before reaching the scheduler.
	req2, _ := http.NewRequest(http.MethodPost, server.URL+"/api/adapters/workloads", bytes.NewReader([]byte(`not-json`)))
	req2.Header.Set("Content-Type", "application/json")
	req2.AddCookie(cookie)
	invalidResponse, err := client.Do(req2)
	if err != nil {
		t.Fatalf("invalid submit: %v", err)
	}
	invalidResponse.Body.Close()
	if invalidResponse.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid submit: expected 400, got %s", invalidResponse.Status)
	}

	workloadID := fmt.Sprintf("integration-adapter-%d", time.Now().UnixNano())
	request := adapter.WorkloadRequest{
		WorkloadID:   workloadID,
		AdapterID:    adapterID,
		WorkloadType: "batch-text-analysis",
		Config: map[string]any{
			"input_directory":        inputDir,
			"file_pattern":           "*.txt",
			"include_subdirectories": true,
			"analysis_types":         []string{"word_count", "line_count"},
			"min_word_length":        1,
			"case_sensitive":         false,
		},
		Priority:    5,
		ShareWeight: 2,
	}
	requestBody, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/adapters/workloads", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	submitResponse, err := client.Do(req)
	if err != nil {
		t.Fatalf("submit workload: %v", err)
	}
	defer submitResponse.Body.Close()
	if submitResponse.StatusCode != http.StatusAccepted {
		var payload map[string]any
		_ = json.NewDecoder(submitResponse.Body).Decode(&payload)
		t.Fatalf("submit workload: HTTP %s: %+v", submitResponse.Status, payload)
	}

	taskResult, err := executeAdapterTasks(ctx, coord, workerIDs, 10)
	if err != nil {
		t.Fatalf("execute tasks: %v", err)
	}
	if taskResult.completed != 3 || taskResult.failed != 0 {
		t.Fatalf("expected 3 completed tasks, got %+v", taskResult)
	}

	// The coordinator monitors in the background; poll explicitly for a
	// deterministic test and then verify the public API snapshot.
	coord.WorkloadRuntime().PollOnce(ctx)

	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/workloads/"+workloadID, nil)
	req.AddCookie(cookie)
	statusResponse, err := client.Do(req)
	if err != nil {
		t.Fatalf("workload status: %v", err)
	}
	defer statusResponse.Body.Close()
	if statusResponse.StatusCode != http.StatusOK {
		t.Fatalf("workload status: HTTP %s", statusResponse.Status)
	}
	var workload adapter.ActiveWorkload
	if err := json.NewDecoder(statusResponse.Body).Decode(&workload); err != nil {
		t.Fatalf("decode workload status: %v", err)
	}
	if workload.Status != adapter.WorkloadStateCompleted {
		t.Fatalf("expected COMPLETED workload, got %s (%s)", workload.Status, workload.LastError)
	}
	if workload.TotalTasks != 3 || workload.CompletedTasks != 3 {
		t.Fatalf("unexpected task counts: %+v", workload)
	}

	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/workloads/"+workloadID+"/result", nil)
	req.AddCookie(cookie)
	resultResponse, err := client.Do(req)
	if err != nil {
		t.Fatalf("workload result: %v", err)
	}
	defer resultResponse.Body.Close()
	if resultResponse.StatusCode != http.StatusOK {
		t.Fatalf("workload result: HTTP %s", resultResponse.Status)
	}
	var result adapter.ApplicationResult
	if err := json.NewDecoder(resultResponse.Body).Decode(&result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.Status != adapter.ApplicationResultStatusCompleted {
		t.Fatalf("unexpected application result status: %s", result.Status)
	}

	var aggregated struct {
		TotalFiles int              `json:"total_files"`
		TotalWords int64            `json:"total_words"`
		TotalLines int64            `json:"total_lines"`
		WordFreq   map[string]int64 `json:"word_frequency"`
	}
	if err := json.Unmarshal(result.AggregatedOutput, &aggregated); err != nil {
		t.Fatalf("decode aggregated output: %v", err)
	}
	if aggregated.TotalFiles != 3 {
		t.Fatalf("expected 3 aggregated files, got %d", aggregated.TotalFiles)
	}
	if aggregated.TotalWords == 0 || aggregated.TotalLines == 0 {
		t.Fatalf("expected non-zero aggregates, got %+v", aggregated)
	}
	if result.Statistics.CompletedTasks != 3 || result.Statistics.TotalTasks != 3 {
		t.Fatalf("unexpected result statistics: %+v", result.Statistics)
	}

	// Unknown workloads return 404 and completed workloads can be cancelled
	// idempotently.
	req, _ = http.NewRequest(http.MethodGet, server.URL+"/api/workloads/does-not-exist", nil)
	req.AddCookie(cookie)
	missingResponse, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	missingResponse.Body.Close()
	if missingResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("missing workload: expected 404, got %s", missingResponse.Status)
	}

	req, _ = http.NewRequest(http.MethodPost, server.URL+"/api/workloads/"+workloadID+"/cancel", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)
	cancelResponse, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	cancelResponse.Body.Close()
	if cancelResponse.StatusCode != http.StatusOK {
		t.Fatalf("cancel completed workload: HTTP %s", cancelResponse.Status)
	}

	// Verify every task was completed through the coordinator task queue.
	tasks := coord.GetJobTasks(workloadID)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 persisted tasks, got %d", len(tasks))
	}
	for _, task := range tasks {
		if fmt.Sprint(task["status"]) != "COMPLETED" {
			t.Fatalf("task %v not completed: %v", task["task_id"], task["status"])
		}
	}
}

type adapterExecutionResult struct {
	completed int
	failed    int
}

// executeAdapterTasks leases adapter tasks from the real scheduler and executes
// them with the example worker handler until the queue is empty.
func executeAdapterTasks(ctx context.Context, coord *coordinator.Server, workerIDs []string, maxRounds int) (adapterExecutionResult, error) {
	handler := batchtext.NewBatchTextAnalysisTaskHandler()
	execution := adapterExecutionResult{}

	for round := 0; round < maxRounds; round++ {
		leasedThisRound := false
		for _, workerID := range workerIDs {
			response, err := coord.Scheduler().LeaseTask(ctx, &v1.LeaseTaskRequest{
				WorkerId:           workerID,
				SupportedTaskTypes: []string{"batch-text-analysis-task"},
			})
			if err != nil {
				return execution, err
			}
			if !response.HasTask {
				continue
			}
			leasedThisRound = true

			result, execErr := handler.Execute(ctx, response.Payload)
			if execErr != nil {
				failure, err := coord.Scheduler().ReportTaskFailure(ctx, &v1.ReportTaskFailureRequest{
					WorkerId:     workerID,
					TaskId:       response.TaskId,
					LeaseId:      response.LeaseId,
					ErrorMessage: execErr.Error(),
					Retryable:    true,
				})
				if err != nil {
					return execution, fmt.Errorf("report failure: %w", err)
				}
				if !failure.Accepted {
					return execution, fmt.Errorf("failure not accepted: %s", failure.Message)
				}
				execution.failed++
				continue
			}

			submitted, err := coord.Scheduler().SubmitResult(ctx, &v1.SubmitResultRequest{
				WorkerId:        workerID,
				TaskId:          response.TaskId,
				LeaseId:         response.LeaseId,
				Result:          result,
				ExecutionTimeMs: 1,
			})
			if err != nil {
				return execution, fmt.Errorf("submit result: %w", err)
			}
			if !submitted.Accepted {
				return execution, fmt.Errorf("result not accepted: %s", submitted.Message)
			}
			execution.completed++
		}
		if !leasedThisRound {
			return execution, nil
		}
	}
	return execution, fmt.Errorf("task queue did not drain after %d rounds", maxRounds)
}

func writeTextFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
