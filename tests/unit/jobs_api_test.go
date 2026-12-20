package coordinator_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/dashboard"
	"github.com/VivekRay19/NEURON/internal/discovery"
	"github.com/VivekRay19/NEURON/internal/process"
	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/VivekRay19/NEURON/internal/setup"
	"github.com/VivekRay19/NEURON/internal/storage"
)

// newDashboardTestServer starts a coordinator plus the dashboard HTTP handler
// in the same shape used by cmd/coordinator/main.go.
// Returns the server, coordinator, and session manager for authentication.
func newDashboardTestServer(t *testing.T) (*httptest.Server, *coordinator.Server, *security.SessionManager) {
	t.Helper()

	coord, _, cleanup := createTestCoordinator(t)

	setupManager := setup.NewSetupManager()
	procManager := process.NewProcessManager()
	discoverySvc := discovery.NewMDNSDiscoveryService("test-coordinator", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)

	// Create a test admin user
	_, err := sessionMgr.CreateUser("admin", "admin12345678", security.RoleAdmin)
	if err != nil {
		t.Fatalf("Failed to create admin user: %v", err)
	}

	// Register cleanup first so it runs after the HTTP server is closed.
	t.Cleanup(func() {
		setupManager.Shutdown()
		procManager.Shutdown()
		discoverySvc.Shutdown()
		cleanup()
	})

	handler := dashboard.NewHandler(coord, setupManager, procManager, discoverySvc, sessionMgr, nil, "127.0.0.1:8080", "http://127.0.0.1:8080")
	mux := http.NewServeMux()
	mux.Handle("/api/", handler)
	mux.Handle("/ws", handler)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv, coord, sessionMgr
}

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

// TestPostJobDashboardPayload verifies that the exact JSON payload now sent by
// the dashboard is accepted, that numeric config values are honored, and that
// the response contains the new job ID.
func TestPostJobDashboardPayload(t *testing.T) {
	srv, coord, sessionMgr := newDashboardTestServer(t)
	cookie, csrfToken := authenticateTestUser(t, srv, sessionMgr)

	// Mirrors submitJob() in web/templates/dashboard.html.
	payload := map[string]any{
		"job_type": "monte_carlo_pi",
		"config": map[string]any{
			"samples": 30000000,
		},
		"task_batch_size": 1000000,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal payload: %v", err)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to POST job: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", resp.StatusCode, readBody(t, resp))
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	jobID := result["job_id"]
	if jobID == "" {
		t.Fatal("Expected non-empty job_id in response")
	}
	if !strings.HasPrefix(jobID, "job-") {
		t.Errorf("Expected job_id to start with 'job-', got %q", jobID)
	}

	// The numeric samples value must be applied: 30M samples / 1M batch = 30 tasks.
	job, ok := coord.GetJob(jobID)
	if !ok {
		t.Fatalf("Job %s was not persisted", jobID)
	}
	totalTasks, _ := job["total_tasks"].(int)
	if totalTasks != 30 {
		t.Errorf("Expected 30 tasks (30M samples / 1M batch), got %d", totalTasks)
	}
}

// TestPostJobFormEncodedRejected documents the original dashboard bug: the API
// only accepts JSON, so a flat form-encoded body is rejected.
func TestPostJobFormEncodedRejected(t *testing.T) {
	srv, _, sessionMgr := newDashboardTestServer(t)
	cookie, csrfToken := authenticateTestUser(t, srv, sessionMgr)

	form := "job_type=monte_carlo_pi&samples=30000000&task_batch_size=1000000"
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/jobs", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to POST form: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected status 400 for form-encoded body, got %d", resp.StatusCode)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}
	if result["error"] != "Invalid request body" {
		t.Errorf("Expected 'Invalid request body' error, got %q", result["error"])
	}
}

// TestPostJobMalformedJSONRejected verifies malformed JSON is rejected cleanly.
func TestPostJobMalformedJSONRejected(t *testing.T) {
	srv, _, sessionMgr := newDashboardTestServer(t)
	cookie, csrfToken := authenticateTestUser(t, srv, sessionMgr)

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/jobs", strings.NewReader(`{"job_type":`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to POST malformed JSON: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected status 400 for malformed JSON, got %d", resp.StatusCode)
	}
}

// TestPostJobBackendErrorSurfaced verifies the API returns the coordinator's
// real error message, which the dashboard displays on failure.
func TestPostJobBackendErrorSurfaced(t *testing.T) {
	srv, _, sessionMgr := newDashboardTestServer(t)
	cookie, csrfToken := authenticateTestUser(t, srv, sessionMgr)

	payload := map[string]any{
		"job_type":        "not_a_real_workload",
		"config":          map[string]any{},
		"task_batch_size": 1000,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to POST job: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected status 400 for unsupported workload, got %d", resp.StatusCode)
	}

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}
	if !strings.Contains(result["error"], "unsupported job type") {
		t.Errorf("Expected backend error to mention unsupported job type, got %q", result["error"])
	}
}

// TestDashboardJobFormUsesJSONSubmission guards against regressing back to the
// HTMX form-encoded submission that caused HTTP 400.
func TestDashboardJobFormUsesJSONSubmission(t *testing.T) {
	projectRoot := getProjectRoot()

	for _, file := range []string{
		filepath.Join(projectRoot, "web/templates/dashboard.html"),
		filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
	} {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", file, err)
		}
		src := string(content)

		if strings.Contains(src, `hx-post="/api/jobs"`) {
			t.Errorf("%s still posts to /api/jobs via HTMX (form-encoded); must use JSON fetch", file)
		}
		if !strings.Contains(src, `@submit.prevent="submitJob"`) {
			t.Errorf("%s missing Alpine submit handler", file)
		}
		if !strings.Contains(src, `x-model="jobType"`) {
			t.Errorf("%s job type select is not bound to Alpine state", file)
		}
	}

	// The dashboard script must build the nested JSON payload with numbers.
	dashboardPath := filepath.Join(projectRoot, "web/templates/dashboard.html")
	content, err := os.ReadFile(dashboardPath)
	if err != nil {
		t.Fatalf("Failed to read dashboard.html: %v", err)
	}
	src := string(content)

	for _, want := range []string{
		`this.fetchJSON('/api/jobs'`,
		`method: 'POST'`,
		`'Content-Type': 'application/json'`,
		`JSON.stringify(payload)`,
		`samples: Number(this.samples)`,
		`task_batch_size: Number(this.taskBatchSize)`,
		`body.error`,
		`data.job_id`,
		`id: j.job_id`,
		`completed: j.completed_tasks || 0`,
		`total: j.total_tasks || 0`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("dashboard.html missing expected submission code: %q", want)
		}
	}
}

// TestDashboardSubmissionVisibleInJobsList verifies the dashboard's post-submit
// refresh (GET /api/jobs) includes the job that was just created.
func TestDashboardSubmissionVisibleInJobsList(t *testing.T) {
	srv, _, sessionMgr := newDashboardTestServer(t)
	cookie, csrfToken := authenticateTestUser(t, srv, sessionMgr)

	payload := map[string]any{
		"job_type": "monte_carlo_pi",
		"config": map[string]any{
			"samples": 30000000,
		},
		"task_batch_size": 1000000,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal payload: %v", err)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)

	client := &http.Client{}
	createResp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to POST job: %v", err)
	}
	defer createResp.Body.Close()

	if createResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", createResp.StatusCode, readBody(t, createResp))
	}

	var created map[string]string
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("Failed to decode create response: %v", err)
	}

	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/api/jobs", nil)
	req.Header.Set("X-CSRF-Token", csrfToken)
	req.AddCookie(cookie)
	listResp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to GET jobs: %v", err)
	}
	defer listResp.Body.Close()

	var jobs []map[string]any
	if err := json.NewDecoder(listResp.Body).Decode(&jobs); err != nil {
		t.Fatalf("Failed to decode jobs list: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("Expected 1 job in list, got %d", len(jobs))
	}

	job := jobs[0]
	if job["job_id"] != created["job_id"] {
		t.Errorf("Expected job_id %q, got %v", created["job_id"], job["job_id"])
	}
	if job["job_type"] != "monte_carlo_pi" {
		t.Errorf("Expected job_type monte_carlo_pi, got %v", job["job_type"])
	}
	if job["status"] != "QUEUED" {
		t.Errorf("Expected status QUEUED, got %v", job["status"])
	}

	totalTasks, _ := job["total_tasks"].(float64)
	if totalTasks != 30 {
		t.Errorf("Expected 30 tasks, got %v", job["total_tasks"])
	}

	config, ok := job["configuration"].(map[string]any)
	if !ok {
		t.Fatalf("Expected configuration object, got %T", job["configuration"])
	}
	if samples, _ := config["samples"].(float64); samples != 30000000 {
		t.Errorf("Expected samples 30000000, got %v", config["samples"])
	}
}

// TestPendingJobSurvivesRestart ensures a job created through the dashboard API
// can be reloaded from SQLite while it is still queued (NULL result/completed
// columns) instead of breaking coordinator startup.
func TestPendingJobSurvivesRestart(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "restart.db")

	cfg := coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}

	db1, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	coord1 := coordinator.NewServer(cfg, db1)
	if err := coord1.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	jobID := "test-job-pending-restart"
	if err := coord1.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", map[string]any{"samples": float64(2000000)}, 1000000); err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	coord1.Shutdown()
	db1.Close()

	// Give the OS a moment to release the SQLite file on Windows.
	time.Sleep(100 * time.Millisecond)

	db2, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to reopen database: %v", err)
	}

	// Debug: check database schema
	rows, err := db2.Query(`PRAGMA table_info(jobs)`)
	if err != nil {
		t.Logf("PRAGMA error: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
				t.Logf("Scan error: %v", err)
			} else {
				t.Logf("Column: cid=%d name=%s type=%s notnull=%d dflt=%v pk=%d", cid, name, ctype, notnull, dflt, pk)
			}
		}
	}

	coord2 := coordinator.NewServer(cfg, db2)
	t.Cleanup(func() {
		coord2.Shutdown()
		db2.Close()
	})

	if err := coord2.Start(); err != nil {
		t.Fatalf("Failed to restart coordinator with pending job: %v", err)
	}

	jobs := coord2.GetJobs()
	if len(jobs) != 1 {
		t.Fatalf("Expected 1 job after restart, got %d", len(jobs))
	}
	if jobs[0]["job_id"] != jobID {
		t.Errorf("Expected job_id %q, got %v", jobID, jobs[0]["job_id"])
	}
	if status, ok := jobs[0]["status"].(coordinator.JobStatus); !ok || status != coordinator.JobStatusQueued {
		t.Errorf("Expected status QUEUED, got %v", jobs[0]["status"])
	}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return ""
	}
	return buf.String()
}

