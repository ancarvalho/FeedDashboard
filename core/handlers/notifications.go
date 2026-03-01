package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/templates/partials"
	"net/http"

	"github.com/gorilla/mux"
)

type NotificationHandlers struct {
	*app.CommonServices
}

func NewNotificationHandlers(cs *app.CommonServices) *NotificationHandlers {
	return &NotificationHandlers{CommonServices: cs}
}

func (h *NotificationHandlers) GetNotifications(w http.ResponseWriter, r *http.Request) {
	notifs := h.WidgetManager.Notifications.GetAll()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	partials.NotificationList(notifs).Render(r.Context(), w)
}

func (h *NotificationHandlers) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	h.WidgetManager.Notifications.MarkAsRead(id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandlers) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	h.WidgetManager.Notifications.MarkAllAsRead()
	h.GetNotifications(w, r)
}

func (h *NotificationHandlers) ClearAll(w http.ResponseWriter, r *http.Request) {
	h.WidgetManager.Notifications.ClearAll()
	h.GetNotifications(w, r)
}

func (h *NotificationHandlers) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	count := h.WidgetManager.Notifications.GetUnreadCount()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	partials.NotificationToggle(count).Render(r.Context(), w)
}
