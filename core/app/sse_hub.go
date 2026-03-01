package app

import (
	"FeedDashboard/models"
	"FeedDashboard/utils"
	"context"
	"encoding/json"

	"fmt"
	"net/http"
	"sync"

	"github.com/rs/zerolog"
)

type SSEClient struct {
	id            string
	send          chan []byte
	widgetIDs     map[string]struct{} // Optional: filter by widget IDs
	deviceName    string
	remoteEnabled bool
}

type sseMessage struct {
	data     []byte
	widgetID string // Optional: targeted widget
	targetID string // Optional: targeted client
}

type SSEHub struct {
	clients            map[string]*SSEClient
	byWidget           map[string]map[string]*SSEClient // widgetID -> clientID -> client
	globalClients      map[string]*SSEClient            // clientID -> client (listening to all)
	broadcast          chan sseMessage
	register           chan *SSEClient
	unregister         chan *SSEClient
	logger             zerolog.Logger
	mu                 sync.RWMutex
	onConnectionChange func(int)
}

func NewSSEHub(logger zerolog.Logger) *SSEHub {
	return &SSEHub{
		broadcast:     make(chan sseMessage, 256),
		register:      make(chan *SSEClient),
		unregister:    make(chan *SSEClient),
		byWidget:      make(map[string]map[string]*SSEClient),
		clients:       make(map[string]*SSEClient),
		globalClients: make(map[string]*SSEClient),
		logger:        logger.With().Str("component", "sse_hub").Logger(),
	}
}

func (h *SSEHub) SetOnConnectionChange(fn func(int)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onConnectionChange = fn
}

func (h *SSEHub) Run(ctx context.Context) {
	h.logger.Debug().Msg("SSE Hub started")
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.id] = client
			if len(client.widgetIDs) > 0 {
				for wID := range client.widgetIDs {
					if h.byWidget[wID] == nil {
						h.byWidget[wID] = make(map[string]*SSEClient)
					}
					h.byWidget[wID][client.id] = client
				}
			} else {
				h.globalClients[client.id] = client
			}
			h.mu.Unlock()
			h.logger.Debug().Str("client_id", client.id).Str("device_name", client.deviceName).Msg("SSE Client registered")

			// Notify everyone about the new device
			h.broadcastDeviceList()

			count := h.GetConnectionCount()
			cb := h.onConnectionChange
			if cb != nil {
				go cb(count)
			}
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.id]; ok {
				if len(client.widgetIDs) > 0 {
					for wID := range client.widgetIDs {
						if clients, ok := h.byWidget[wID]; ok {
							delete(clients, client.id)
							if len(clients) == 0 {
								delete(h.byWidget, wID)
							}
						}
					}
				} else {
					delete(h.globalClients, client.id)
				}
				delete(h.clients, client.id)
				close(client.send)
				h.logger.Debug().Str("client_id", client.id).Msg("SSE Client unregistered")
			}
			h.mu.Unlock()

			// Notify everyone that a device left
			h.broadcastDeviceList()

			count := h.GetConnectionCount()
			cb := h.onConnectionChange
			if cb != nil {
				go cb(count)
			}
		case msg := <-h.broadcast:
			h.mu.RLock()
			if msg.targetID != "" {
				if client, ok := h.clients[msg.targetID]; ok {
					h.sendToClient(msg.targetID, client, msg.data)
				}
			} else if msg.widgetID != "" {
				// Targeted broadcast: send to specific subscribers
				if clients, ok := h.byWidget[msg.widgetID]; ok {
					for id, client := range clients {
						h.sendToClient(id, client, msg.data)
					}
				}
				// AND send to all global listeners (Dashboard)
				for id, client := range h.globalClients {
					h.sendToClient(id, client, msg.data)
				}
			} else {
				// Global broadcast: ONLY send to global listeners (Dashboard)
				for id, client := range h.globalClients {
					h.sendToClient(id, client, msg.data)
				}
			}
			h.mu.RUnlock()
		case <-ctx.Done():
			h.logger.Info().Msg("SSE Hub shutting down.")
			h.mu.Lock()
			for id, client := range h.clients {
				close(client.send)
				delete(h.clients, id)
			}
			h.mu.Unlock()
			return
		}
	}
}

func (h *SSEHub) broadcastDeviceList() {
	clients := h.GetClients()
	payload := map[string]interface{}{
		"device_list_updated": clients,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		h.logger.Err(err).Msg("Failed to marshal device list for broadcast")
		return
	}

	// Use broadcast channel to avoid deadlocks
	h.broadcast <- sseMessage{data: jsonPayload}
}

func (h *SSEHub) sendToClient(id string, client *SSEClient, data []byte) {
	select {
	case client.send <- data:
	default:
		h.logger.Warn().Str("client_id", id).Msg("SSE Client send channel full, skipping")
	}
}

func (h *SSEHub) RegisterClient(w http.ResponseWriter, r *http.Request) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming unsupported")
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	query := r.URL.Query()
	widgetIDs := make(map[string]struct{})
	for _, id := range query["widget_id"] {
		if id != "" {
			widgetIDs[id] = struct{}{}
		}
	}

	deviceName := query.Get("device_name")
	if deviceName == "" {
		deviceName = "Unknown Device"
	}
	remoteEnabled := query.Get("remote_enabled") == "true"
	clientID := query.Get("client_id")
	if clientID == "" {
		clientID = utils.NewID()
	}

	client := &SSEClient{
		id:            clientID,
		send:          make(chan []byte, 256),
		widgetIDs:     widgetIDs,
		deviceName:    deviceName,
		remoteEnabled: remoteEnabled,
	}
	h.register <- client

	defer func() {
		select {
		case h.unregister <- client:
		default:
			// Hub is likely already shut down, no need to wait
		}
	}()

	// Gather current devices for initial connection event
	clients := h.GetClients()
	clientsJson, _ := json.Marshal(clients)

	// Send an initial "connected" event with the current device list
	fmt.Fprintf(w, "event: connected\ndata: {\"status\": \"ok\", \"filters\": %d, \"client_id\": %q, \"devices\": %s }\n\n", len(client.widgetIDs), client.id, string(clientsJson))
	flusher.Flush()

	notify := r.Context().Done()
	for {
		select {
		case <-notify:
			return nil
		case message, ok := <-client.send:
			if !ok {
				return nil
			}
			fmt.Fprintf(w, "data: %s\n\n", message)
			flusher.Flush()
		}
	}
}

func (h *SSEHub) BroadcastToAll(message []byte) {
	h.broadcast <- sseMessage{data: message}
}

func (h *SSEHub) BroadcastEvent(payload map[string]interface{}) {
	widgetID, _ := payload["widgetId"].(string)

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		h.logger.Err(err).Msg("Failed to marshal event payload for broadcast")
		return
	}
	h.broadcast <- sseMessage{data: jsonPayload, widgetID: widgetID}
}

func (h *SSEHub) SendToDevice(targetID string, payload map[string]interface{}) {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		h.logger.Err(err).Msg("Failed to marshal event payload for targeted send")
		return
	}
	h.broadcast <- sseMessage{data: jsonPayload, targetID: targetID}
}

func (h *SSEHub) GetClients() []models.ClientInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()
	clients := make([]models.ClientInfo, 0, len(h.clients))
	for _, c := range h.clients {
		clients = append(clients, models.ClientInfo{
			ID:            c.id,
			DeviceName:    c.deviceName,
			RemoteEnabled: c.remoteEnabled,
		})
	}
	return clients
}

func (h *SSEHub) BroadcastRawMessage(messageType int, data []byte) {
	h.broadcast <- sseMessage{data: data}
}

func (h *SSEHub) GetConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

var _ models.Broadcaster = (*SSEHub)(nil)
