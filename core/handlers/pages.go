package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/templates/layout"
	"FeedDashboard/templates/pages"
	"FeedDashboard/templates/partials"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/gorilla/mux"
)

type PageHandlers struct {
	*app.CommonServices
}

func NewPageHandlers(cs *app.CommonServices) *PageHandlers {
	return &PageHandlers{CommonServices: cs}
}

func (h *PageHandlers) DashboardPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	requestedPageID := vars["page_id"]

	allPages, err := h.Store.GetAllPages(r.Context())
	if err != nil || len(allPages) == 0 {
		http.Error(w, "Failed to load pages", http.StatusInternalServerError)
		return
	}

	requestedPage, err := h.Store.GetPageByIDOrDefault(r.Context(), requestedPageID)
	if err != nil {
		http.Error(w, "page not found", http.StatusInternalServerError)
		return
	}

	allWidgets, err := h.Store.GetWidgetConfigs(r.Context())
	if err != nil {
		http.Error(w, "Failed to load widgets", http.StatusInternalServerError)
		return
	}

	widgetsByPage := make(map[string][]templ.Component)
	widgetScriptPaths := make(map[string]struct{})
	widgetStylesheetPaths := make(map[string]struct{})
	for _, widgetCfg := range allWidgets {
		if widgetCfg.ParentID == nil {
			renderedWidget, err := h.WidgetManager.GetWidgetRendered(r.Context(), widgetCfg.ID)
			if err != nil {
				meta, _ := models.GetWidgetMeta(widgetCfg.Type)
				renderedWidget = partials.WidgetChromeWithMeta(widgetCfg, meta, partials.WidgetErrorState(widgetCfg, "Failed to load widget."), "", 0)
			}
			widgetsByPage[widgetCfg.PageID] = append(widgetsByPage[widgetCfg.PageID], renderedWidget)
		}

		meta, hasMeta := models.GetWidgetMeta(widgetCfg.Type)
		if hasMeta {
			if meta.ScriptPath != "" {
				manifestKey := fmt.Sprintf("widgets/%s", meta.ScriptPath)
				hashedPath := h.Assets.GetHashedPath(manifestKey)
				widgetScriptPaths[hashedPath] = struct{}{}
			}
			if meta.StylesheetPath != "" {
				manifestKey := fmt.Sprintf("widgets/%s", meta.StylesheetPath)
				hashedPath := h.Assets.GetHashedPath(manifestKey)
				widgetStylesheetPaths[hashedPath] = struct{}{}
			}
		}
	}

	pageContent := pages.Dashboard(allPages, widgetsByPage, requestedPage.ID)
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		pageContent.Render(r.Context(), w)
		return
	}

	scripts := make([]string, 0, len(widgetScriptPaths))
	for path := range widgetScriptPaths {
		scripts = append(scripts, path)
	}
	stylesheets := make([]string, 0, len(widgetStylesheetPaths))
	for path := range widgetStylesheetPaths {
		stylesheets = append(stylesheets, path)
	}

	unreadCount := h.WidgetManager.Notifications.GetUnreadCount()
	base := layout.BaseLayout(requestedPage.Name, scripts, stylesheets, pageContent, allPages, requestedPage.ID, unreadCount, h.Assets.GetHashedPath)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err = base.Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		h.Logger.Err(err).Msg("Error rendering base layout")
	}
}
