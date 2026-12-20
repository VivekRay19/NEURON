package dashboard

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// handleAdapterRoutes serves adapter discovery and workload submission.
func (h *Handler) handleAdapterRoutes(w http.ResponseWriter, r *http.Request) {
	// Workload submission is hosted under /api/adapters/workloads so the CLI
	// and dashboard submit through one documented endpoint.
	if r.URL.Path == "/api/adapters/workloads" {
		h.handleSubmitWorkload(w, r)
		return
	}

	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/adapters"), "/")
	if path == "" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		h.handleListAdapters(w, r)
		return
	}

	parts := strings.Split(path, "/")
	adapterID := parts[0]
	if adapterID == "" {
		writeError(w, http.StatusNotFound, "Adapter not found")
		return
	}

	if len(parts) == 2 && parts[1] == "discover" {
		h.handleDiscover(w, r, adapterID)
		return
	}
	if len(parts) != 1 {
		writeError(w, http.StatusNotFound, "Not found")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	registered, ok := h.coord.AdapterRegistry().GetRegistration(adapterID)
	if !ok {
		writeError(w, http.StatusNotFound, "Adapter not found")
		return
	}
	writeJSON(w, map[string]any{
		"manifest":      registered.Manifest,
		"enabled":       registered.Enabled,
		"registered_at": registered.RegisteredAt,
	})
}

func (h *Handler) handleListAdapters(w http.ResponseWriter, r *http.Request) {
	registered := h.coord.AdapterRegistry().ListAll()
	result := make([]map[string]any, 0, len(registered))
	for _, item := range registered {
		result = append(result, map[string]any{
			"id":                       item.Manifest.ID,
			"name":                     item.Manifest.Name,
			"version":                  item.Manifest.Version,
			"description":              item.Manifest.Description,
			"publisher":                item.Manifest.Publisher,
			"enabled":                  item.Enabled,
			"supports_discovery":       item.Manifest.SupportsDiscovery,
			"supports_aggregation":     item.Manifest.SupportsAggregation,
			"supports_checkpointing":   item.Manifest.SupportsCheckpointing,
			"supported_workload_types": item.Manifest.SupportedWorkloadTypes,
			"required_capabilities":    item.Manifest.RequiredCapabilities,
			"registered_at":            item.RegisteredAt,
		})
	}
	writeJSON(w, result)
}

func (h *Handler) handleDiscover(w http.ResponseWriter, r *http.Request, adapterID string) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	applicationAdapter, _, ok := h.coord.AdapterRegistry().Get(adapterID)
	if !ok {
		writeError(w, http.StatusNotFound, "Adapter not found or disabled")
		return
	}

	scope := adapter.ApplicationScope{IncludeRunning: true, IncludeInstalled: true}
	if r.Method == http.MethodPost && r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&scope); err != nil && !errors.Is(err, io.EOF) {
			// An empty body is valid and means default scope.
			writeError(w, http.StatusBadRequest, "Invalid discovery scope")
			return
		}
	}

	workloads, err := applicationAdapter.Discover(r.Context(), scope)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, workloads)
}

func (h *Handler) handleSubmitWorkload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	var request adapter.WorkloadRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if request.Config == nil {
		request.Config = map[string]any{}
	}

	// Set owner ID from authenticated session
	if h.sessionMgr != nil {
		if session, err := h.sessionMgr.GetSessionFromRequest(r); err == nil {
			request.OwnerID = session.UserID
		}
	}

	workloadID, err := h.coord.WorkloadRuntime().SubmitWorkload(r.Context(), request)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]string{"workload_id": workloadID})
}

// handleWorkloadRoutes serves workload status, results, and cancellation.
func (h *Handler) handleWorkloadRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/workloads"), "/")
	if path == "" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		writeJSON(w, h.coord.WorkloadRuntime().ListWorkloads())
		return
	}

	parts := strings.Split(path, "/")
	workloadID := parts[0]
	if workloadID == "" {
		writeError(w, http.StatusNotFound, "Workload not found")
		return
	}

	runtime := h.coord.WorkloadRuntime()
	switch {
	case len(parts) == 1:
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		workload, ok := runtime.GetWorkloadStatus(workloadID)
		if !ok {
			writeError(w, http.StatusNotFound, "Workload not found")
			return
		}
		writeJSON(w, workload)

	case len(parts) == 2 && parts[1] == "result":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		result, ok := runtime.GetResult(workloadID)
		if !ok {
			if _, exists := runtime.GetWorkloadStatus(workloadID); !exists {
				writeError(w, http.StatusNotFound, "Workload not found")
				return
			}
			writeError(w, http.StatusConflict, "Workload has not completed")
			return
		}
		writeJSON(w, result)

	case len(parts) == 2 && parts[1] == "cancel":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		if err := runtime.CancelWorkload(r.Context(), workloadID); err != nil {
			if errors.Is(err, adapter.ErrWorkloadNotFound) {
				writeError(w, http.StatusNotFound, "Workload not found")
				return
			}
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "cancelled", "workload_id": workloadID})

	default:
		writeError(w, http.StatusNotFound, "Not found")
	}
}

