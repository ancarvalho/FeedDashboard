package handlers

import (
	"FeedDashboard/app"
	"net/http"
)

type EventHandlers struct {
	*app.CommonServices
}

func NewEventHandlers(cs *app.CommonServices) *EventHandlers {
	return &EventHandlers{CommonServices: cs}
}
func (h *EventHandlers) HandleSSE(w http.ResponseWriter, r *http.Request) {
	err := h.Broadcaster.RegisterClient(w, r)
	if err != nil {
		h.Logger.Err(err).Msg("Failed to register SSE client")
	}
	h.Logger.Debug().Err(err).Msg("Client Registered on SSE")
}
