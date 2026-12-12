package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func (h *Handler) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("WebSocket upgrade failed")
		return
	}

	client := &wsClient{
		conn: conn,
		send: make(chan []byte, 8),
	}

	h.clientsMu.Lock()
	h.clients[client] = true
	h.clientsMu.Unlock()

	log.Info().Str("remote_addr", r.RemoteAddr).Msg("WebSocket client connected")

	// A single goroutine owns all writes for this connection.
	go h.writePump(client)
	h.enqueueState(client)

	// The read pump only detects disconnects; the protocol is server-push.
	go h.readPump(client)
}

func (h *Handler) readPump(client *wsClient) {
	defer h.removeClient(client)

	client.conn.SetReadLimit(4096)
	_ = client.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		return client.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})

	for {
		if _, _, err := client.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Handler) writePump(client *wsClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = client.conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.send:
			if !ok {
				_ = client.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				_ = client.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			_ = client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Handler) removeClient(client *wsClient) {
	h.clientsMu.Lock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		client.close()
	}
	h.clientsMu.Unlock()
	_ = client.conn.Close()
	log.Info().Msg("WebSocket client disconnected")
}

func (h *Handler) periodicUpdates() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		h.broadcastState()
	}
}

func (h *Handler) broadcastState() {
	data := h.getStateJSON()
	h.clientsMu.Lock()
	clients := make([]*wsClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.clientsMu.Unlock()

	for _, client := range clients {
		h.enqueue(client, data)
	}
}

// enqueue queues a state message without blocking. If a slow client falls
// behind, older state messages are dropped: every message is a full snapshot.
func (h *Handler) enqueue(client *wsClient, data []byte) {
	select {
	case client.send <- data:
	default:
		select {
		case <-client.send:
		default:
		}
		select {
		case client.send <- data:
		default:
		}
	}
}

func (h *Handler) enqueueState(client *wsClient) {
	h.enqueue(client, h.getStateJSON())
}

func (h *Handler) getStateJSON() []byte {
	state := map[string]any{
		"type":      "state_update",
		"timestamp": time.Now().UnixMilli(),
		"cluster":   h.coord.GetClusterStatus(),
		"workers":   h.coord.GetWorkers(),
		"jobs":      h.coord.GetJobs(),
		"activity":  h.coord.GetActivity(50),
	}
	data, _ := json.Marshal(state)
	return data
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func parsePositiveInt(raw string) (int, error) {
	var value int
	if _, err := fmt.Sscanf(raw, "%d", &value); err != nil || value <= 0 {
		return 0, errors.New("not a positive integer")
	}
	return value, nil
}
