package dashboard

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/setup"
)

// wsClient serializes all writes to one WebSocket connection. Gorilla
// WebSocket connections do not support concurrent writers.
type wsClient struct {
	conn      *websocket.Conn
	send      chan []byte
	closeOnce sync.Once
}

func (c *wsClient) close() {
	c.closeOnce.Do(func() {
		close(c.send)
	})
}

// Handler handles HTTP requests for the dashboard API.
type Handler struct {
	coord        *coordinator.Server
	setupManager *setup.SetupManager
	procManager  *process.ProcessManager
	upgrader     websocket.Upgrader
	clients      map[*wsClient]bool
	clientsMu    sync.Mutex
}

// NewHandler creates a new dashboard handler.
func NewHandler(coord *coordinator.Server, setupManager *setup.SetupManager, procManager *process.ProcessManager) *Handler {
	h := &Handler{
		coord:        coord,
		setupManager: setupManager,
		procManager:  procManager,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 8192,
			CheckOrigin:     sameOriginOrLoopback,
		},
		clients: make(map[*wsClient]bool),
	}

	// Start periodic updates.
	go h.periodicUpdates()

	return h
}

// sameOriginOrLoopback allows browser clients served by this dashboard and
// loopback origins, including the desktop wrapper. Cross-site origins are
// rejected so another web page cannot drive the local cluster API.
func sameOriginOrLoopback(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		// Non-browser clients (CLI, desktop, tests) do not send Origin.
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if strings.EqualFold(parsed.Host, r.Host) {
		return true
	}
	host := parsed.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS headers for dashboard - restrict to same origin
	origin := r.Header.Get("Origin")
	if origin != "" {
		// Only allow localhost origins for security
		if strings.HasPrefix(origin, "http://localhost") || strings.HasPrefix(origin, "http://127.0.0.1") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Route requests
	switch r.URL.Path {
	case "/api/health":
		h.handleHealth(w, r)
	case "/api/cluster":
		h.handleCluster(w, r)
	case "/api/workers":
		h.handleWorkers(w, r)
	case "/api/jobs":
		h.handleJobs(w, r)
	case "/api/activity":
		h.handleActivity(w, r)
	case "/api/task-types":
		h.handleSupportedTaskTypes(w, r)
	case "/ws":
		h.handleWebSocket(w, r)
	// Setup API routes
	case "/api/setup/coordinator/start":
		h.handleSetupCoordinatorStart(w, r)
	case "/api/setup/coordinator/status":
		h.handleSetupCoordinatorStatus(w, r)
	case "/api/setup/coordinator/step":
		h.handleSetupCoordinatorStep(w, r)
	case "/api/setup/worker/start":
		h.handleSetupWorkerStart(w, r)
	case "/api/setup/worker/status":
		h.handleSetupWorkerStatus(w, r)
	case "/api/setup/worker/step":
		h.handleSetupWorkerStep(w, r)
	// Process management API routes
	case "/api/process/status":
		h.handleProcessStatus(w, r)
	case "/api/process/coordinator/start":
		h.handleProcessCoordinatorStart(w, r)
	case "/api/process/coordinator/stop":
		h.handleProcessCoordinatorStop(w, r)
	case "/api/process/coordinator/restart":
		h.handleProcessCoordinatorRestart(w, r)
	case "/api/process/worker/start":
		h.handleProcessWorkerStart(w, r)
	case "/api/process/worker/stop":
		h.handleProcessWorkerStop(w, r)
	case "/api/process/worker/restart":
		h.handleProcessWorkerRestart(w, r)
	// Network API routes
	case "/api/network/discover":
		h.handleNetworkDiscover(w, r)
	case "/api/network/test":
		h.handleNetworkTest(w, r)
	default:
		// Check for job-specific routes
		if len(r.URL.Path) > len("/api/jobs/") && r.URL.Path[:len("/api/jobs/")] == "/api/jobs/" {
			h.handleJobRoutes(w, r)
			return
		}
		http.NotFound(w, r)
	}
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.coord.HealthCheck())
}

func (h *Handler) handleCluster(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.coord.GetClusterStatus())
}

func (h *Handler) handleWorkers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.coord.GetWorkers())
}

func (h *Handler) handleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, h.coord.GetJobs())
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req struct {
			JobType       string         `json:"job_type"`
			Config        map[string]any `json:"config"`
			TaskBatchSize int            `json:"task_batch_size"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		req.JobType = strings.TrimSpace(req.JobType)
		if req.JobType == "" {
			writeError(w, http.StatusBadRequest, "job_type is required")
			return
		}
		if req.Config == nil {
			req.Config = map[string]any{}
		}

		jobID, err := h.coord.CreateJob(req.JobType, req.Config, req.TaskBatchSize)
		if err != nil {
			status := http.StatusInternalServerError
			message := err.Error()
			if strings.Contains(message, "unsupported") ||
				strings.Contains(message, "samples") ||
				strings.Contains(message, "maximum") ||
				strings.Contains(message, "no tasks") {
				status = http.StatusBadRequest
			}
			writeError(w, status, message)
			return
		}

		writeJSON(w, map[string]string{"job_id": jobID})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) handleActivity(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := parsePositiveInt(raw); err == nil {
			limit = parsed
		}
	}
	if limit > 200 {
		limit = 200
	}
	writeJSON(w, h.coord.GetActivity(limit))
}

func (h *Handler) handleJobRoutes(w http.ResponseWriter, r *http.Request) {
	// Extract job ID from path
	path := r.URL.Path[len("/api/jobs/"):]

	// Check for /tasks or /cancel suffix
	if len(path) > len("/tasks") && path[len(path)-len("/tasks"):] == "/tasks" {
		jobID := path[:len(path)-len("/tasks")]
		h.handleJobTasks(w, r, jobID)
		return
	}

	if len(path) > len("/cancel") && path[len(path)-len("/cancel"):] == "/cancel" {
		jobID := path[:len(path)-len("/cancel")]
		h.handleCancelJob(w, r, jobID)
		return
	}

	// Otherwise it's a job detail request
	jobID := path
	h.handleJobDetail(w, r, jobID)
}

func (h *Handler) handleJobDetail(w http.ResponseWriter, r *http.Request, jobID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	job, ok := h.coord.GetJob(jobID)
	if !ok {
		writeError(w, http.StatusNotFound, "Job not found")
		return
	}
	writeJSON(w, job)
}

func (h *Handler) handleJobTasks(w http.ResponseWriter, r *http.Request, jobID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if _, ok := h.coord.GetJob(jobID); !ok {
		writeError(w, http.StatusNotFound, "Job not found")
		return
	}
	tasks := h.coord.GetJobTasks(jobID)
	writeJSON(w, tasks)
}

func (h *Handler) handleCancelJob(w http.ResponseWriter, r *http.Request, jobID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := h.coord.CancelJob(jobID); err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "finished") {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "cancelled"})
}

func (h *Handler) handleSupportedTaskTypes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.coord.GetSupportedTaskTypes())
}

// Setup API handlers
func (h *Handler) handleSetupCoordinatorStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	// Create new setup state
	state := h.setupManager.CreateState("coordinator")
	if state == nil {
		writeError(w, http.StatusInternalServerError, "Failed to create setup state")
		return
	}
	writeJSON(w, map[string]string{"status": "started", "step": "1"})
}

func (h *Handler) handleSetupCoordinatorStatus(w http.ResponseWriter, r *http.Request) {
	state, ok := h.setupManager.GetState("coordinator")
	if !ok {
		writeError(w, http.StatusNotFound, "Setup state not found")
		return
	}
	data, _ := state.ToJSON()
	writeJSON(w, data)
}

func (h *Handler) handleSetupCoordinatorStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	// In real implementation, parse step data and advance setup
	writeJSON(w, map[string]string{"status": "ok"})
}

func (h *Handler) handleSetupWorkerStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	state := h.setupManager.CreateState("worker")
	if state == nil {
		writeError(w, http.StatusInternalServerError, "Failed to create setup state")
		return
	}
	writeJSON(w, map[string]string{"status": "started", "step": "1"})
}

func (h *Handler) handleSetupWorkerStatus(w http.ResponseWriter, r *http.Request) {
	state, ok := h.setupManager.GetState("worker")
	if !ok {
		writeError(w, http.StatusNotFound, "Setup state not found")
		return
	}
	data, _ := state.ToJSON()
	writeJSON(w, data)
}

func (h *Handler) handleSetupWorkerStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

// Process management handlers
func (h *Handler) handleProcessStatus(w http.ResponseWriter, r *http.Request) {
	statuses := h.procManager.GetAllProcessStatuses()
	writeJSON(w, statuses)
}

func (h *Handler) handleProcessCoordinatorStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	proc, err := h.procManager.StartCoordinator(r.Context(), map[string]string{})
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, proc.GetStatus())
}

func (h *Handler) handleProcessCoordinatorStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := h.procManager.StopCoordinator(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "stopped"})
}

func (h *Handler) handleProcessCoordinatorRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := h.procManager.StopCoordinator(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	proc, err := h.procManager.StartCoordinator(r.Context(), map[string]string{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, proc.GetStatus())
}

func (h *Handler) handleProcessWorkerStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	// In real implementation, parse request body
	proc, err := h.procManager.StartWorker(r.Context(), map[string]string{"worker_id": "worker-1"})
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, proc.GetStatus())
}

func (h *Handler) handleProcessWorkerStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	// In real implementation, parse worker ID from request
	if err := h.procManager.StopWorker(r.Context(), "worker-1"); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "stopped"})
}

func (h *Handler) handleProcessWorkerRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := h.procManager.StopWorker(r.Context(), "worker-1"); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	proc, err := h.procManager.StartWorker(r.Context(), map[string]string{"worker_id": "worker-1"})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, proc.GetStatus())
}

// Network handlers
func (h *Handler) handleNetworkDiscover(w http.ResponseWriter, r *http.Request) {
	// In real implementation, use mDNS discovery
	writeJSON(w, map[string]any{"coordinators": []any{}})
}

func (h *Handler) handleNetworkTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	// In real implementation, test connection
	writeJSON(w, map[string]any{
		"success": true,
		"message": "Connection successful",
		"latency": 2,
	})
}
