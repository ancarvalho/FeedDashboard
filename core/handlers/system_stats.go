package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/templates/pages"
	"net/http"
)

type SystemHandlers struct {
	*app.CommonServices
}

func NewSystemHandlers(cs *app.CommonServices) *SystemHandlers {
	return &SystemHandlers{CommonServices: cs}
}

func (h *SystemHandlers) SystemDashboard(w http.ResponseWriter, r *http.Request) {
	stats := h.WidgetManager.GetSystemStats()
	
	// Add SSE connection count from broadcaster
	if hub, ok := h.Broadcaster.(*app.SSEHub); ok {
		stats["sse_connections"] = hub.GetConnectionCount()
	}

	if err := pages.SystemDashboard(stats, h.Assets.GetHashedPath).Render(r.Context(), w); err != nil {
		h.Logger.Err(err).Msg("Failed to render system dashboard")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *SystemHandlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Simple health check: check if store is responsive
	// We use a simple query
	var result int
	err := h.Store.QueryRowContext(r.Context(), "SELECT 1").Scan(&result)
	if err != nil {
		h.Logger.Err(err).Msg("Health check failed: DB unresponsive")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("DOWN - DB error"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("UP"))
}
