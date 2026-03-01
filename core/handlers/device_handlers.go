package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/templates/forms"
	"FeedDashboard/templates/partials"
	"FeedDashboard/utils"
	"encoding/json"

	"net/http"

	"github.com/gorilla/mux"
)

type DeviceHandlers struct {
	*app.CommonServices
}

func NewDeviceHandlers(cs *app.CommonServices) *DeviceHandlers {
	return &DeviceHandlers{CommonServices: cs}
}

func (h *DeviceHandlers) GetDeviceConfigForm(w http.ResponseWriter, r *http.Request) {
	utils.SendOpenModal(w, "Device Configuration")
	forms.DeviceConfigForm().Render(r.Context(), w)
}

func (h *DeviceHandlers) ListDevices(w http.ResponseWriter, r *http.Request) {
	clients := h.Broadcaster.GetClients()

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		partials.DeviceListTable(clients).Render(r.Context(), w)
		return
	}

	type deviceDTO struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		RemoteEnabled bool   `json:"remote_enabled"`
	}

	devices := make([]deviceDTO, 0, len(clients))
	for _, c := range clients {
		devices = append(devices, deviceDTO{
			ID:            c.ID,
			Name:          c.DeviceName,
			RemoteEnabled: c.RemoteEnabled,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

func (h *DeviceHandlers) SendCommand(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deviceID := vars["device_id"]

	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hub, ok := h.Broadcaster.(*app.SSEHub)
	if !ok {
		http.Error(w, "Broadcaster is not SSEHub", http.StatusInternalServerError)
		return
	}

	// Wrap command in a RemoteCommand event type
	event := map[string]interface{}{
		"remote_command": payload,
	}

	h.Logger.Info().Str("device_id", deviceID).Interface("payload", payload).Msg("Sending remote command")
	hub.SendToDevice(deviceID, event)
	w.WriteHeader(http.StatusAccepted)
}
