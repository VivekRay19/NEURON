package dashboard

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/nexus/internal/coordinator"
	"github.com/nexus/internal/discovery"
	"github.com/nexus/internal/process"
	"github.com/nexus/internal/setup"
	"github.com/rs/zerolog/log"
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
	coord         *coordinator.Server
	setupManager  *setup.SetupManager
	procManager   *process.ProcessManager
	discoverySvc  *discovery.DiscoveryService
	upgrader      websocket.Upgrader
	clients       map[*wsClient]bool
	clientsMu     sync.Mutex
	localWorkerID string
}

// NewHandler creates a new dashboard handler.
func NewHandler(coord *coordinator.Server, setupManager *setup.SetupManager, procManager *process.ProcessManager, discoverySvc *discovery.DiscoveryService) *Handler {
	h := &Handler{
		coord:        coord,
		setupManager: setupManager,
		procManager:  procManager,
		discoverySvc: discoverySvc,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 8192,
			CheckOrigin:     sameOriginOrLoopback,
		},
		clients: make(map[*wsClient]bool),
	}
	// Set local worker ID based on hostname
	h.localWorkerID, _ = os.Hostname()
	if h.localWorkerID == "" {
		h.localWorkerID = "host-worker"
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
		// Check for adapter and workload routes.
		if strings.HasPrefix(r.URL.Path, "/api/adapters") {
			h.handleAdapterRoutes(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/workloads") {
			h.handleWorkloadRoutes(w, r)
			return
		}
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
	proc, err := h.procManager.RestartCoordinator(r.Context())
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
	// Parse request body for worker config
	var req struct {
		WorkerID    string `json:"worker_id"`
		Coordinator string `json:"coordinator"`
		AuthToken   string `json:"auth_token"`
		Slots       int    `json:"slots"`
		TaskTypes   string `json:"task_types"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Use defaults if parsing fails
		req.WorkerID = "worker-1"
	}
	if req.WorkerID == "" {
		req.WorkerID = "worker-1"
	}

	proc, err := h.procManager.StartWorker(r.Context(), map[string]string{
		"worker_id":   req.WorkerID,
		"coordinator": req.Coordinator,
		"auth_token":  req.AuthToken,
		"slots":       fmt.Sprintf("%d", req.Slots),
		"task_type":   req.TaskTypes,
	})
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
	// Parse worker ID from request
	var req struct {
		WorkerID string `json:"worker_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.WorkerID = "worker-1"
	}
	if req.WorkerID == "" {
		req.WorkerID = "worker-1"
	}
	if err := h.procManager.StopWorker(r.Context(), req.WorkerID); err != nil {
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
	var req struct {
		WorkerID string `json:"worker_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.WorkerID = "worker-1"
	}
	if req.WorkerID == "" {
		req.WorkerID = "worker-1"
	}
	proc, err := h.procManager.RestartWorker(r.Context(), req.WorkerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, proc.GetStatus())
}

// Network handlers
func (h *Handler) handleNetworkDiscover(w http.ResponseWriter, r *http.Request) {
	if h.discoverySvc == nil {
		writeJSON(w, map[string]any{"coordinators": []any{}})
		return
	}
	coordinators := h.discoverySvc.GetDiscoveredCoordinators()

	// Convert to JSON-serializable format
	result := make([]map[string]any, len(coordinators))
	for i, c := range coordinators {
		result[i] = map[string]any{
			"id":        c.ID,
			"name":      c.Name,
			"address":   c.Address,
			"port":      c.Port,
			"metadata":  c.Metadata,
			"last_seen": c.LastSeen,
		}
	}
	writeJSON(w, map[string]any{"coordinators": result})
}

func (h *Handler) handleNetworkTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Address = "127.0.0.1:50051"
	}
	if req.Address == "" {
		req.Address = "127.0.0.1:50051"
	}

	start := time.Now()
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).Dial("tcp", req.Address)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		writeJSON(w, map[string]any{
			"success": false,
			"message": err.Error(),
			"latency": latency,
		})
		return
	}
	conn.Close()

	writeJSON(w, map[string]any{
		"success": true,
		"message": "Connection successful",
		"latency": latency,
	})
}

// WebSocket handling
func (h *Handler) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("WebSocket upgrade failed")
		return
	}

	client := &wsClient{
		conn: conn,
		send: make(chan []byte, 256),
	}

	h.clientsMu.Lock()
	h.clients[client] = true
	h.clientsMu.Unlock()

	go h.writePump(client)
	go h.readPump(client)
}

func (h *Handler) writePump(client *wsClient) {
	ticker := time.NewTicker(5 * time.Second)
	defer func() {
		ticker.Stop()
		client.close()
	}()

	for {
		select {
		case message, ok := <-client.send:
			if !ok {
				client.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			// Send periodic state update
			state := map[string]any{
				"type":     "state_update",
				"cluster":  h.coord.GetClusterStatus(),
				"workers":  h.coord.GetWorkers(),
				"jobs":     h.coord.GetJobs(),
				"activity": h.coord.GetActivity(50),
			}
			data, _ := json.Marshal(state)
			client.send <- data
		}
	}
}

func (h *Handler) readPump(client *wsClient) {
	defer func() {
		h.clientsMu.Lock()
		delete(h.clients, client)
		h.clientsMu.Unlock()
		client.close()
	}()

	client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Error().Err(err).Msg("WebSocket read error")
			}
			break
		}
	}
}

func (h *Handler) periodicUpdates() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		h.clientsMu.Lock()
		if len(h.clients) == 0 {
			h.clientsMu.Unlock()
			continue
		}

		state := map[string]any{
			"type":     "state_update",
			"cluster":  h.coord.GetClusterStatus(),
			"workers":  h.coord.GetWorkers(),
			"jobs":     h.coord.GetJobs(),
			"activity": h.coord.GetActivity(50),
		}
		data, _ := json.Marshal(state)
		h.clientsMu.Unlock()

		h.clientsMu.Lock()
		for client := range h.clients {
			select {
			case client.send <- data:
			default:
				// Client buffer full, skip
			}
		}
		h.clientsMu.Unlock()
	}
}

// Helper functions
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func writeJSONStatus(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func parsePositiveInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid positive integer: %s", s)
	}
	return n, nil
}
