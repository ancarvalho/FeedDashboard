package handlers

import (
	"bytes"
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/templates/forms"
	"FeedDashboard/templates/pages"
	"FeedDashboard/templates/partials"
	"FeedDashboard/utils"
	"net/http"

	"github.com/gorilla/mux"
)

type PageActionHandlers struct {
	*app.CommonServices
}

func NewPageActionHandlers(cs *app.CommonServices) *PageActionHandlers {
	return &PageActionHandlers{CommonServices: cs}
}

func (h *PageActionHandlers) GetManagePagesForm(w http.ResponseWriter, r *http.Request) {
	pages, err := h.Store.GetAllPages(r.Context())
	if err != nil {
		http.Error(w, "Could not load pages", http.StatusInternalServerError)
		return
	}

	utils.SendOpenModal(w, "Manage Pages")
	forms.ManagePagesForm(pages).Render(r.Context(), w)
}

func (h *PageActionHandlers) CreatePage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		utils.SendToastEvent(w, "error", "Invalid form data.")
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	name := r.FormValue("page_name")
	if name == "" {
		utils.SendToastEvent(w, "error", "Page name cannot be empty.")
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	newPage := &models.PageConfig{
		ID:        models.NewID(),
		Name:      name,
		IsDefault: false,
	}
	if err := h.Store.CreatePage(r.Context(), newPage); err != nil {
		utils.SendToastEvent(w, "error", "Failed to create page.")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var navBuf, pageBuf bytes.Buffer
	partials.PageNavItem(newPage).Render(r.Context(), &navBuf)
	pages.EmptyDashboardPage(newPage).Render(r.Context(), &pageBuf)

	utils.NewEventPayload().
		AddCustomEvent("pageAdded", map[string]interface{}{
			"navHtml":  navBuf.String(),
			"pageHtml": pageBuf.String(),
		}).
		BroadcastEvent(h.Broadcaster.BroadcastEvent)

	utils.NewEventPayload().
		AddCloseModal().
		AddCustomEvent("switchPage", map[string]interface{}{"pageId": newPage.ID}).
		SendHXTriggerAfterSwap(w)
	w.WriteHeader(http.StatusOK)
}

func (h *PageActionHandlers) UpdatePage(w http.ResponseWriter, r *http.Request) {
	pageID := mux.Vars(r)["page_id"]
	r.ParseForm()
	name := r.FormValue("name")

	page, err := h.Store.GetPage(r.Context(), pageID)
	if err != nil {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}
	page.Name = name

	if err := h.Store.UpdatePage(r.Context(), page); err != nil {
		utils.SendToastEvent(w, "error", "Failed to update page.")
		return
	}

	utils.NewEventPayload().
		AddCustomEvent("pageUpdated", map[string]interface{}{
			"pageId":  page.ID,
			"newName": page.Name,
		}).
		BroadcastEvent(h.Broadcaster.BroadcastEvent)
	utils.SendCloseModal(w)
}

func (h *PageActionHandlers) DeletePage(w http.ResponseWriter, r *http.Request) {
	pageID := mux.Vars(r)["page_id"]
	pages, _ := h.Store.GetAllPages(r.Context())
	if len(pages) <= 1 {
		utils.SendToastEvent(w, "error", "Cannot delete the last page.")
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	// 1. Delete all widgets on this page via Manager to ensure actor and data cleanup
	widgets, err := h.Store.GetWidgetConfigsByParentID(r.Context(), pageID, nil) // Root widgets
	if err == nil {
		for _, widget := range widgets {
			// Manager.DeleteWidget handles recursion
			if err := h.WidgetManager.DeleteWidget(r.Context(), widget.ID); err != nil {
				h.Logger.Err(err).Str("widget_id", widget.ID).Msg("Failed to delete widget during page deletion")
			}
		}
	}

	// 2. Delete the page from DB
	if err := h.Store.DeletePage(r.Context(), pageID); err != nil {
		http.Error(w, "Failed to delete page", http.StatusInternalServerError)
		return
	}

	remainingPages, _ := h.Store.GetAllPages(r.Context())
	newActivePageId := ""
	if len(remainingPages) > 0 {
		defaultPage, err := h.Store.GetDefaultPage(r.Context())
		if err != nil || defaultPage == nil {
			newActivePageId = remainingPages[0].ID
		} else {
			newActivePageId = defaultPage.ID
		}
	}

	utils.NewEventPayload().
		AddCustomEvent("pageRemoved", map[string]interface{}{
			"pageId":          pageID,
			"newActivePageId": newActivePageId,
		}).
		BroadcastEvent(h.Broadcaster.BroadcastEvent)

	utils.SendCloseModal(w)
}

func (h *PageActionHandlers) SetDefaultPage(w http.ResponseWriter, r *http.Request) {
	pageID := mux.Vars(r)["page_id"]

	if err := h.Store.SetDefaultPage(r.Context(), pageID); err != nil {
		http.Error(w, "Failed to set default page", http.StatusInternalServerError)
		return
	}

	pages, _ := h.Store.GetAllPages(r.Context())
	orderedIDs := make([]string, len(pages))
	for i, p := range pages {
		orderedIDs[i] = p.ID
	}
	utils.NewEventPayload().
		AddPagesReorderedEvent(orderedIDs).
		BroadcastEvent(h.Broadcaster.BroadcastEvent)

	utils.SendCloseModal(w)
}

func (h *PageActionHandlers) GetPageNav(w http.ResponseWriter, r *http.Request) {
	pages, _ := h.Store.GetAllPages(r.Context())
	partials.PageNav(pages).Render(r.Context(), w)
}

func (h *PageActionHandlers) UpdatePageOrders(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	orderedIDs := r.Form["orderedPageIds[]"]

	if err := h.Store.UpdatePageOrders(r.Context(), orderedIDs); err != nil {
		h.Logger.Err(err).Msg("Failed to update page orders in store")
		utils.SendToastEvent(w, "error", "Could not save new page order.")
		http.Error(w, "Failed to save order", http.StatusInternalServerError)
		return
	}

	utils.NewEventPayload().
		AddPagesReorderedEvent(orderedIDs).
		BroadcastEvent(h.Broadcaster.BroadcastEvent)

	w.WriteHeader(http.StatusOK)
}
