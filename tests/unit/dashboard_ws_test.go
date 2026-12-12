package coordinator_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type wsState struct {
	Type     string           `json:"type"`
	Cluster  map[string]any   `json:"cluster"`
	Workers  []any            `json:"workers"`
	Jobs     []map[string]any `json:"jobs"`
	Activity []any            `json:"activity"`
}

// TestWebSocketStreamsState verifies the dashboard WebSocket sends an initial
// snapshot and keeps streaming updates on a single-writer connection.
func TestWebSocketStreamsState(t *testing.T) {
	srv, coord, _ := newDashboardTestServer(t)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("WebSocket dial failed: %v", err)
	}
	defer conn.Close()

	readState := func() wsState {
		t.Helper()
		_ = conn.SetReadDeadline(time.Now().Add(6 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("WebSocket read failed: %v", err)
		}
		var state wsState
		if err := json.Unmarshal(data, &state); err != nil {
			t.Fatalf("Invalid WebSocket JSON: %v", err)
		}
		return state
	}

	initial := readState()
	if initial.Type != "state_update" {
		t.Fatalf("Expected state_update, got %q", initial.Type)
	}
	if initial.Cluster == nil {
		t.Errorf("Expected cluster data in initial state")
	}
	if initial.Jobs == nil {
		t.Errorf("Expected jobs array in initial state (even when empty)")
	}
	if initial.Workers == nil {
		t.Errorf("Expected workers array in initial state (even when empty)")
	}
	if initial.Activity == nil {
		t.Errorf("Expected activity array in initial state")
	}

	// Create a job and wait for the next periodic snapshot. This also
	// exercises activity + job aggregation in the pushed payload.
	if _, err := coord.CreateJob("monte_carlo_pi", map[string]any{"samples": float64(1000)}, 1000); err != nil {
		t.Fatalf("CreateJob failed: %v", err)
	}

	deadline := time.Now().Add(8 * time.Second)
	for {
		state := readState()
		if len(state.Jobs) > 0 {
			if state.Jobs[0]["job_id"] == "" {
				t.Errorf("Expected job_id in pushed job")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Timed out waiting for a pushed state containing the new job")
		}
	}
}
