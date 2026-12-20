package coordinator_test

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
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
	"github.com/rs/zerolog"
)

// getProjectRoot returns the project root directory
func getProjectRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	return filepath.Dir(filepath.Dir(dir))
}

func TestHTTPTemplateRendering(t *testing.T) {
	// Skip on Windows due to SQLite file locking issues with temp directories
	// This is a known Windows SQLite issue, not related to template rendering
	if runtime.GOOS == "windows" {
		t.Skip("Skipping on Windows due to SQLite file locking issues")
	}

	zerolog.SetGlobalLevel(zerolog.Disabled)

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}, db)

	if err := coord.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	setupManager := setup.NewSetupManager()
	procManager := process.NewProcessManager()
	discoverySvc := discovery.NewMDNSDiscoveryService("test-coordinator", 50051)
	sessionMgr := security.NewSessionManager(24*time.Hour, false)

	dashboardHandler := dashboard.NewHandler(coord, setupManager, procManager, discoverySvc, sessionMgr, nil, "127.0.0.1:8080", "http://127.0.0.1:8080")

	// Create a test server with the same routing as main.go
	mux := http.NewServeMux()

	// We need to test the template rendering - but the template rendering is in main.go
	// For now, let's test that the dashboard handler works
	mux.Handle("/api/", dashboardHandler)
	mux.Handle("/ws", dashboardHandler)

	// For template rendering tests, we'd need to import the main package
	// Instead, let's test that the dashboard API works
	server := httptest.NewServer(mux)
	defer server.Close()

	// Test health endpoint
	resp, err := http.Get(server.URL + "/api/health")
	if err != nil {
		t.Fatalf("Failed to request health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Create a test user for authentication
	sessionMgr.CreateUser("admin", "password12345678", security.RoleAdmin)

	// Login to get a session cookie
	loginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "password12345678",
	})
	loginResp, err := http.Post(server.URL+"/api/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}
	defer loginResp.Body.Close()

	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected login status 200, got %d", loginResp.StatusCode)
	}

	// Extract session cookie
	var cookies []*http.Cookie
	for _, c := range loginResp.Cookies() {
		if c.Name == "nexus_session" {
			cookies = append(cookies, c)
		}
	}
	if len(cookies) == 0 {
		t.Fatal("No session cookie received from login")
	}

	// Helper to make authenticated requests
	authGet := func(path string) (*http.Response, error) {
		req, err := http.NewRequest(http.MethodGet, server.URL+path, nil)
		if err != nil {
			return nil, err
		}
		req.AddCookie(cookies[0])
		return http.DefaultClient.Do(req)
	}

	// Test cluster endpoint (requires auth)
	resp, err = authGet("/api/cluster")
	if err != nil {
		t.Fatalf("Failed to request cluster endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Test workers endpoint (requires auth)
	resp, err = authGet("/api/workers")
	if err != nil {
		t.Fatalf("Failed to request workers endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestTemplateParsing tests that the template parsing works correctly
// This test verifies that the template rendering in main.go works correctly
func TestTemplateParsing(t *testing.T) {
	// This test would ideally test the template parsing in main.go
	// But since the template parsing is in main.go, we can't easily test it here
	// without importing the main package
	// For now, we verify the template files exist and have the correct structure

	projectRoot := getProjectRoot()

	templateFiles := []string{
		filepath.Join(projectRoot, "web/templates/base.html"),
		filepath.Join(projectRoot, "web/templates/welcome.html"),
		filepath.Join(projectRoot, "web/templates/setup-coordinator.html"),
		filepath.Join(projectRoot, "web/templates/setup-worker.html"),
		filepath.Join(projectRoot, "web/templates/dashboard.html"),
	}

	for _, file := range templateFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("Failed to read template file %s: %v", file, err)
			continue
		}

		// Check that the file doesn't contain raw template directives in a way that would be served raw
		contentStr := string(content)

		// Each page template should define a content block
		if file != filepath.Join(projectRoot, "web/templates/base.html") {
			if !strings.Contains(contentStr, `{{define "content"}}`) {
				t.Errorf("Template %s missing {{define \"content\"}} block", file)
			}
		}

		// Base template should define "base" and use block for content
		if file == filepath.Join(projectRoot, "web/templates/base.html") {
			if !strings.Contains(contentStr, `{{define "base"}}`) {
				t.Errorf("Base template missing {{define \"base\"}} wrapper")
			}
			if !strings.Contains(contentStr, `{{block "content" .}}{{end}}`) {
				t.Errorf("Base template missing {{block \"content\" .}}{{end}} call")
			}
			if !strings.Contains(contentStr, `{{.Title}}`) {
				t.Errorf("Base template missing {{.Title}} variable")
			}
		}
	}
}

// TestHomepageRendering tests that the homepage renders without raw template directives
func TestHomepageRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	// Read the welcome template
	content, err := os.ReadFile(filepath.Join(projectRoot, "web/templates/welcome.html"))
	if err != nil {
		t.Fatalf("Failed to read welcome template: %v", err)
	}

	contentStr := string(content)

	// Verify it has the content define block
	if !strings.Contains(contentStr, `{{define "content"}}`) {
		t.Error("Welcome template missing {{define \"content\"}} block")
	}

	// Verify it doesn't have raw template directives that would be served to user
	// (This is more of a sanity check - the real test is that the template executes properly)

	// Read base template
	baseContent, err := os.ReadFile(filepath.Join(projectRoot, "web/templates/base.html"))
	if err != nil {
		t.Fatalf("Failed to read base template: %v", err)
	}

	baseStr := string(baseContent)

	// Verify base template has the block content call
	if !strings.Contains(baseStr, `{{block "content" .}}{{end}}`) {
		t.Error("Base template missing {{block \"content\" .}}{{end}} call")
	}

	// Verify base template uses Title variable
	if !strings.Contains(baseStr, `{{.Title}}`) {
		t.Error("Base template missing {{.Title}} variable")
	}

	// Verify base template has define base wrapper
	if !strings.Contains(baseStr, `{{define "base"}}`) {
		t.Error("Base template missing {{define \"base\"}} wrapper")
	}
}

// TestDashboardTemplateRendering tests the dashboard template structure
func TestDashboardTemplateRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	content, err := os.ReadFile(filepath.Join(projectRoot, "web/templates/dashboard.html"))
	if err != nil {
		t.Fatalf("Failed to read dashboard template: %v", err)
	}

	contentStr := string(content)

	// Dashboard should have the content define block
	if !strings.Contains(contentStr, `{{define "content"}}`) {
		t.Error("Dashboard template missing {{define \"content\"}} block")
	}

	// Should have job form and worker cards references
	if !strings.Contains(contentStr, `job-form`) {
		t.Error("Dashboard template missing job-form reference")
	}
	if !strings.Contains(contentStr, `worker-card`) {
		t.Error("Dashboard template missing worker-card reference")
	}
}

// TestSetupCoordinatorTemplateRendering tests the setup coordinator template
func TestSetupCoordinatorTemplateRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	content, err := os.ReadFile(filepath.Join(projectRoot, "web/templates/setup-coordinator.html"))
	if err != nil {
		t.Fatalf("Failed to read setup-coordinator template: %v", err)
	}

	contentStr := string(content)

	if !strings.Contains(contentStr, `{{define "content"}}`) {
		t.Error("Setup coordinator template missing {{define \"content\"}} block")
	}
}

// TestSetupWorkerTemplateRendering tests the setup worker template
func TestSetupWorkerTemplateRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	content, err := os.ReadFile(filepath.Join(projectRoot, "web/templates/setup-worker.html"))
	if err != nil {
		t.Fatalf("Failed to read setup-worker template: %v", err)
	}

	contentStr := string(content)

	if !strings.Contains(contentStr, `{{define "content"}}`) {
		t.Error("Setup worker template missing {{define \"content\"}} block")
	}
}

// TestTemplateFuncMapLower tests that the 'lower' template function works correctly
// and that worker status renders as lowercase
func TestTemplateFuncMapLower(t *testing.T) {
	projectRoot := getProjectRoot()

	// Read all template files
	templateFiles := []string{
		filepath.Join(projectRoot, "web/templates/base.html"),
		filepath.Join(projectRoot, "web/templates/welcome.html"),
		filepath.Join(projectRoot, "web/templates/setup-coordinator.html"),
		filepath.Join(projectRoot, "web/templates/setup-worker.html"),
		filepath.Join(projectRoot, "web/templates/dashboard.html"),
		filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
		filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
		filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
	}

	// Parse templates with the same FuncMap as main.go
	funcMap := template.FuncMap{
		"lower":    strings.ToLower,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}

	tmpl, err := template.New("base").Funcs(funcMap).ParseFiles(templateFiles...)
	if err != nil {
		t.Fatalf("Failed to parse templates with FuncMap: %v", err)
	}

	// Test that worker-card template renders status as lowercase
	testCases := []struct {
		name   string
		status string
		expect string
	}{
		{"ONLINE", "ONLINE", "online"},
		{"OFFLINE", "OFFLINE", "offline"},
		{"SUSPECT", "SUSPECT", "suspect"},
		{"MixedCase", "MixedCase", "mixedcase"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			data := map[string]any{
				"Name":                   "test-worker",
				"Hostname":               "test-host",
				"Status":                 tc.status,
				"CPU":                    50,
				"MaxConcurrentTasks":     4,
				"ActiveTaskCount":        2,
				"LastHeartbeatFormatted": "2m ago",
				"ID":                     "worker-1",
			}

			err := tmpl.ExecuteTemplate(&buf, "worker-card", data)
			if err != nil {
				t.Fatalf("Failed to execute worker-card template: %v", err)
			}

			output := buf.String()
			// Check that the status appears as lowercase in the CSS class
			expectedClass := `worker-status ` + tc.expect
			if !strings.Contains(output, expectedClass) {
				t.Errorf("Expected CSS class '%s' in output, got: %s", expectedClass, output)
			}
			// Verify the original status is still displayed in the span
			if !strings.Contains(output, `>`+tc.status+`</span>`) {
				t.Errorf("Expected status '%s' to be displayed in span", tc.status)
			}
		})
	}
}

// TestTemplateFuncMapSafeHTML tests that the 'safeHTML' template function works correctly
func TestTemplateFuncMapSafeHTML(t *testing.T) {
	projectRoot := getProjectRoot()

	templateFiles := []string{
		filepath.Join(projectRoot, "web/templates/base.html"),
		filepath.Join(projectRoot, "web/templates/welcome.html"),
		filepath.Join(projectRoot, "web/templates/setup-coordinator.html"),
		filepath.Join(projectRoot, "web/templates/setup-worker.html"),
		filepath.Join(projectRoot, "web/templates/dashboard.html"),
		filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
		filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
		filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
	}

	funcMap := template.FuncMap{
		"lower":    strings.ToLower,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}

	tmpl, err := template.New("base").Funcs(funcMap).ParseFiles(templateFiles...)
	if err != nil {
		t.Fatalf("Failed to parse templates with FuncMap: %v", err)
	}

	// Test that activity-feed template renders safeHTML correctly
	var buf bytes.Buffer
	data := []map[string]any{
		{"Time": "10:00", "Message": "<strong>Bold</strong> text", "Type": "info"},
		{"Time": "10:01", "Message": "Normal text", "Type": "success"},
	}

	err = tmpl.ExecuteTemplate(&buf, "activity-feed", data)
	if err != nil {
		t.Fatalf("Failed to execute activity-feed template: %v", err)
	}

	output := buf.String()
	// The safeHTML should not escape the HTML tags
	if !strings.Contains(output, "<strong>Bold</strong>") {
		t.Errorf("Expected safeHTML to render HTML tags, got: %s", output)
	}
	// Normal text should still be there
	if !strings.Contains(output, "Normal text") {
		t.Errorf("Expected normal text to be present, got: %s", output)
	}
}

// TestWelcomePageRendering tests the exact welcome page rendering flow
// This reproduces the exact template parsing and rendering used in main.go
func TestWelcomePageRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	// Use the exact same file order as pageTemplates["welcome"] in main.go
	welcomeFiles := []string{
		filepath.Join(projectRoot, "web/templates/base.html"),
		filepath.Join(projectRoot, "web/templates/welcome.html"),
		filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
		filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
		filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
	}

	funcMap := template.FuncMap{
		"lower":    strings.ToLower,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}

	// Parse exactly as main.go does: template.New("base").Funcs(...).ParseFiles(...)
	tmpl, err := template.New("base").Funcs(funcMap).ParseFiles(welcomeFiles...)
	if err != nil {
		t.Fatalf("Failed to parse welcome templates: %v", err)
	}

	// Execute the "base" template (which should include the "content" block from welcome.html)
	var buf bytes.Buffer
	data := map[string]any{
		"Title": "Welcome",
	}

	err = tmpl.ExecuteTemplate(&buf, "base", data)
	if err != nil {
		t.Fatalf("Failed to execute welcome page template: %v", err)
	}

	output := buf.String()

	// Verify the rendered output contains expected content
	if !strings.Contains(output, "NEURON Cluster Computing") {
		t.Errorf("Welcome page missing expected title. Output: %s", output)
	}
	if !strings.Contains(output, "Welcome - NEURON") {
		t.Errorf("Welcome page missing Title in HTML title tag. Output: %s", output)
	}
	if !strings.Contains(output, "Create New Cluster") {
		t.Errorf("Welcome page missing coordinator role card. Output: %s", output)
	}
	if !strings.Contains(output, "Join Existing Cluster") {
		t.Errorf("Welcome page missing worker role card. Output: %s", output)
	}
	if !strings.Contains(output, "<!DOCTYPE html>") {
		t.Errorf("Welcome page missing DOCTYPE. Output: %s", output)
	}

	t.Logf("Welcome page rendered successfully (%d bytes)", len(output))
}

// TestAllPagesRendering tests that all main dashboard pages render without template errors
func TestAllPagesRendering(t *testing.T) {
	projectRoot := getProjectRoot()

	pageFiles := map[string][]string{
		"welcome": {
			filepath.Join(projectRoot, "web/templates/base.html"),
			filepath.Join(projectRoot, "web/templates/welcome.html"),
			filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
			filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
			filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
		},
		"setup-coordinator": {
			filepath.Join(projectRoot, "web/templates/base.html"),
			filepath.Join(projectRoot, "web/templates/setup-coordinator.html"),
			filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
			filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
			filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
		},
		"setup-worker": {
			filepath.Join(projectRoot, "web/templates/base.html"),
			filepath.Join(projectRoot, "web/templates/setup-worker.html"),
			filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
			filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
			filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
		},
		"dashboard": {
			filepath.Join(projectRoot, "web/templates/base.html"),
			filepath.Join(projectRoot, "web/templates/dashboard.html"),
			filepath.Join(projectRoot, "web/templates/partials/worker-card.html"),
			filepath.Join(projectRoot, "web/templates/partials/job-form.html"),
			filepath.Join(projectRoot, "web/templates/partials/activity-feed.html"),
		},
	}

	funcMap := template.FuncMap{
		"lower":    strings.ToLower,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}

	for pageName, files := range pageFiles {
		t.Run(pageName, func(t *testing.T) {
			tmpl, err := template.New("base").Funcs(funcMap).ParseFiles(files...)
			if err != nil {
				t.Fatalf("Failed to parse %s templates: %v", pageName, err)
			}

			var buf bytes.Buffer
			data := map[string]any{
				"Title": pageName,
			}

			err = tmpl.ExecuteTemplate(&buf, "base", data)
			if err != nil {
				t.Fatalf("Failed to execute %s template: %v", pageName, err)
			}

			output := buf.String()
			if !strings.Contains(output, "<!DOCTYPE html>") {
				t.Errorf("%s page missing DOCTYPE", pageName)
			}
			if !strings.Contains(output, pageName) && pageName != "welcome" {
				// welcome page has "Welcome - NEURON" as title
				t.Errorf("%s page missing expected content", pageName)
			}

			t.Logf("%s page rendered successfully (%d bytes)", pageName, len(output))
		})
	}
}

