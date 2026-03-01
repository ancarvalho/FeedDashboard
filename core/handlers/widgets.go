package handlers

import (
	"errors"
	"FeedDashboard/app"
	"FeedDashboard/data"
	"FeedDashboard/models"
	"FeedDashboard/templates/forms"
	"FeedDashboard/templates/layout"
	"FeedDashboard/templates/partials"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/gorilla/mux"
)

type WidgetActionHandlers struct {
	*app.CommonServices
}

func NewWidgetActionHandlers(cs *app.CommonServices) *WidgetActionHandlers {
	return &WidgetActionHandlers{CommonServices: cs}
}

func (h *WidgetActionHandlers) GetAddWidgetForm(w http.ResponseWriter, r *http.Request) {
	parentID := r.URL.Query().Get("parent_id")
	pageID := r.URL.Query().Get("page_id")
	var parentWidget *models.WidgetConfig
	if parentID != "" {
		if parentWidget, err := h.Store.GetWidgetConfig(r.Context(), parentID); err == nil {
			parentWidget = parentWidget
			pageID = parentWidget.PageID
		}
	}

	if pageID == "" && parentWidget == nil {
		defaultPage, err := h.Store.GetDefaultPage(r.Context())
		if err != nil {
			http.Error(w, "Could not determine a page to add the widget to.", http.StatusBadRequest)
			return
		}
		pageID = defaultPage.ID
	}

	availableWidgets := models.GetAllWidgetMetas()

	modalTitle := "Add Widget"
	if parentWidget != nil {
		modalTitle = fmt.Sprintf("Add Widget to '%s'", parentWidget.Name)
	}

	utils.SendOpenModal(w, modalTitle)
	if err := forms.AddWidgetTabsForm(pageID, parentID, availableWidgets, true).Render(r.Context(), w); err != nil {
		h.Logger.Err(err).Msg("Error rendering add widget type selection form")
	}
}

func (h *WidgetActionHandlers) GetConfigureWidgetForm(w http.ResponseWriter, r *http.Request) {
	widgetType := r.URL.Query().Get("type")
	parentIDStr := r.URL.Query().Get("parent_id")
	pageIDStr := r.URL.Query().Get("page_id")

	if widgetType == "" || pageIDStr == "" {
		http.Error(w, "Widget type and Page ID are required", http.StatusBadRequest)
		return
	}

	meta, ok := models.GetWidgetMeta(widgetType)
	if !ok {
		http.Error(w, "Invalid widget type", http.StatusBadRequest)
		return
	}

	initialSpecificData := meta.InitialDataFn()
	commonDefaults := map[string]interface{}{
		"name":                    meta.DisplayName,
		"grid_column_span":        meta.DefaultGridColSpan,
		"update_interval_seconds": int(meta.DefaultUpdateInterval.Seconds()),
	}

	utils.SendOpenModal(w, fmt.Sprintf("Configure New %s Widget", meta.DisplayName))
	forms.
		WidgetConfigForm(widgetType, pageIDStr, parentIDStr, "POST", "/widgets", nil, commonDefaults, initialSpecificData, nil, nil).
		Render(r.Context(), w)
}

func (h *WidgetActionHandlers) CreateWidget(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		utils.SendToastEvent(w, "error", "Invalid form data.")
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	pageID := r.FormValue("page_id")
	if pageID == "" {
		http.Error(w, "Page ID is a required field", http.StatusBadRequest)
		return
	}

	widgetType := r.FormValue("widget_type")
	parentIDStr := r.FormValue("parent_id")
	name := r.FormValue("name")
	gridColSpanStr := r.FormValue("grid_column_span")
	updateIntervalMinutesStr := r.FormValue("update_interval_minutes")
	var parentID *string
	if parentIDStr != "" {
		parentID = &parentIDStr
	}

	gridColSpan, _ := strconv.Atoi(gridColSpanStr)
	updateIntervalMinutes, _ := strconv.Atoi(updateIntervalMinutesStr)
	updateIntervalSecs := updateIntervalMinutes * 60
	specificConfigFormData := make(map[string]string)
	for key, values := range r.Form {
		if !isCommonWidgetFormField(key) && len(values) > 0 {
			specificConfigFormData[key] = values[0]
		}
	}

	commonCfg, err := h.WidgetManager.AddWidget(
		r.Context(), pageID, widgetType, parentID, name, gridColSpan, time.Duration(updateIntervalSecs)*time.Second, specificConfigFormData,
	)

	if err != nil {
		h.Logger.Err(err).Msg("Failed to add widget via manager")
		utils.SendToastEvent(w, "error", fmt.Sprintf("Failed to add widget: %s", err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SendToastEvent(w, "success", fmt.Sprintf("Widget '%s' added.", commonCfg.Name))
	utils.SendCloseModal(w)
}

func (h *WidgetActionHandlers) GetParentOptionsForPage(w http.ResponseWriter, r *http.Request) {
	pageID := r.URL.Query().Get("page_id")
	widgetID := r.URL.Query().Get("widget_id")

	if pageID == "" {
		http.Error(w, "Page ID is required", http.StatusBadRequest)
		return
	}

	allWidgets, err := h.Store.GetWidgetConfigs(r.Context())
	if err != nil {
		h.Logger.Err(err).Msg("Failed to get widgets for parent options")
		forms.ParentOptions(make(map[string]string), nil).Render(r.Context(), w)
		return
	}

	parentOptions := make(map[string]string)
	for _, w := range allWidgets {
		if w.PageID == pageID && w.ID != widgetID {
			meta, ok := models.GetWidgetMeta(w.Type)
			if ok && meta.IsLayout {
				parentOptions[w.ID] = w.Name
			}
		}
	}

	forms.ParentOptions(parentOptions, nil).Render(r.Context(), w)
}

func (h *WidgetActionHandlers) GetEditWidgetForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID := vars["widget_id"]

	commonCfg, err := h.Store.GetWidgetConfig(r.Context(), widgetID)
	if err != nil {
		utils.SendToastEvent(w, "error", "Widget not found.")
		http.Error(w, "Widget not found", http.StatusNotFound)
		return
	}

	allPages, err := h.Store.GetAllPages(r.Context())
	if err != nil {
		h.Logger.Err(err).Msg("Failed to get all pages")
	}
	pageOptions := make(map[string]string)
	for _, p := range allPages {
		pageOptions[p.ID] = p.Name
	}

	allWidgets, err := h.Store.GetWidgetConfigs(r.Context())
	if err != nil {
		h.Logger.Err(err).Msg("Failed to get all widgets for parent selection")
	}
	parentOptions := make(map[string]string)
	for _, w := range allWidgets {
		if w.PageID == commonCfg.PageID && w.ID != widgetID {
			wMeta, ok := models.GetWidgetMeta(w.Type)
			if ok && wMeta.IsLayout {
				parentOptions[w.ID] = w.Name
			}
		}
	}

	commonDefaults := map[string]interface{}{
		"name":                    commonCfg.Name,
		"grid_column_span":        commonCfg.GridColumnSpan,
		"update_interval_seconds": int(time.Duration(commonCfg.UpdateInterval).Seconds()),
	}

	var currentSpecificData any
	currentSpecificData = h.WidgetManager.GetWidgetCurrentData(widgetID)

	utils.SendOpenModal(w, fmt.Sprintf("Edit %s", commonCfg.Name))
	forms.
		WidgetConfigForm(
			commonCfg.Type, "", "", "PUT", fmt.Sprintf("/widgets/%s", widgetID),
			commonCfg, commonDefaults, currentSpecificData, pageOptions, parentOptions,
		).
		Render(r.Context(), w)
}

func (h *WidgetActionHandlers) UpdateWidget(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID := vars["widget_id"]

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	newPageID := r.FormValue("page_id")
	newParentIDStr := r.FormValue("parent_id")
	var newParentID *string
	if newParentIDStr == "root" {
		newParentID = nil
	} else if newParentIDStr != "" {
		newParentID = &newParentIDStr
	}

	name := r.FormValue("name")
	gridColSpan, _ := strconv.Atoi(r.FormValue("grid_column_span"))
	updateIntervalMinutes, _ := strconv.Atoi(r.FormValue("update_interval_minutes"))
	hideHeader := r.FormValue("hide_header_in_view_mode") == "true"
	updateIntervalSecs := updateIntervalMinutes * 60

	specificConfigFormData := make(map[string]string)
	for key, values := range r.Form {
		if !isCommonWidgetFormField(key) && len(values) > 0 {
			specificConfigFormData[key] = values[0]
		}
	}

	updatedCfg, err := h.WidgetManager.UpdateWidget(
		r.Context(), widgetID, name, gridColSpan, time.Duration(updateIntervalSecs)*time.Second, &hideHeader, specificConfigFormData, newParentID, newPageID,
	)

	if err != nil {
		utils.SendToastEvent(w, "error", fmt.Sprintf("Update failed: %s", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.NewEventPayload().
		AddTriggerToast("success", fmt.Sprintf("Widget '%s' updated.", updatedCfg.Name)).
		AddCloseModal().
		SendHXTrigger(w)
}

func (h *WidgetActionHandlers) DeleteWidget(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID := vars["widget_id"]

	if err := h.WidgetManager.DeleteWidget(r.Context(), widgetID); err != nil {
		if !errors.Is(err, data.ErrNotFound) {
			utils.SendToastEvent(w, "error", "Failed to delete widget.")
			http.Error(w, "Failed to delete widget", http.StatusInternalServerError)
			return
		}
	}

	utils.SendToastEvent(w, "success", "Widget deleted.")
	w.WriteHeader(http.StatusOK)
}

func (h *WidgetActionHandlers) HandleWidgetInteraction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID := vars["widget_id"]
	interactionType := vars["interaction_type"]

	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			utils.SendToastEvent(w, "error", "Invalid interaction data.")
			http.Error(w, "Invalid interaction data", http.StatusBadRequest)
			return
		}
	}

	resp, err := h.WidgetManager.HandleWidgetInteraction(w, r, widgetID, interactionType)
	if err != nil {
		h.Logger.Err(err).Str("widget_id", widgetID).Str("interaction", interactionType).Msg("Widget interaction failed")
		utils.SendToastEvent(w, "error", fmt.Sprintf("Action failed: %s", err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if resp != nil {
		eventPayload := utils.NewEventPayload()

		if resp.ToastMessage != "" {
			eventPayload.AddTriggerToast("info", resp.ToastMessage)
		}

		if resp.ModalTitle != "" {
			eventPayload.AddOpenModal(resp.ModalTitle)
		}

		if resp.Event != "" && resp.Event != "openModal" {
			eventPayload.AddCustomEvent(resp.Event, resp.EventPayload)
		}

		eventPayload.SendHXTrigger(w)

		if resp.Component != nil {
			errRender := resp.Component.Render(r.Context(), w)
			if errRender != nil {
				h.Logger.Err(errRender).Msg("Failed to render component from widget interaction")
				http.Error(w, "Failed to render interaction result", http.StatusInternalServerError)
			}
		} else {
			w.WriteHeader(http.StatusOK)
		}
	} else {
		w.WriteHeader(http.StatusOK)
	}
}

func (h *WidgetActionHandlers) WidgetPreviewPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetType, ok := vars["widgetType"]
	if !ok {
		http.Error(w, "Widget type missing from URL", http.StatusBadRequest)
		return
	}
	pageID := r.URL.Query().Get("page_id")
	parentID := r.URL.Query().Get("parent_id")

	meta, hasMeta := models.GetWidgetMeta(widgetType)
	if !hasMeta {
		http.Error(w, fmt.Sprintf("Widget type '%s' not found or not registered.", widgetType), http.StatusNotFound)
		return
	}

	if meta.IsLayout {
		http.Error(w, "Layout widgets do not have previews.", http.StatusNotFound)
		return
	}

	h.Logger.Debug().Str("widget_type", widgetType).Msg("Serving widget preview modal partial")

	staticPath := filepath.Join("static", "previews", widgetType+".html")
	content, err := os.ReadFile(staticPath)
	if err != nil {
		h.Logger.Warn().Str("widget_type", widgetType).Err(err).Msg("Static preview not found, attempt dynamic render for partial")
		
		// Fallback: Dynamic render of core content if static file is missing
		serviceInstance := meta.ServiceFactory()
		var childWidgets []templ.Component
		if meta.IsLayout {
			childWidgets = []templ.Component{}
		}
		
		coreContent, err := serviceInstance.Render(r.Context(), meta.InitialDataFn(), childWidgets)
		if err != nil {
			coreContent = partials.WidgetErrorState(nil, "Preview not available.")
		}
		
		previewModal := forms.WidgetPreviewModal(pageID, parentID, meta, coreContent)
		_ = previewModal.Render(r.Context(), w)
		return
	}

	// Serve the pre-rendered static HTML wrapped in the modal layout
	previewModal := forms.WidgetPreviewModal(pageID, parentID, meta, templ.Raw(string(content)))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = previewModal.Render(r.Context(), w)
}

func (h *WidgetActionHandlers) ReorderWidgets(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}
	newPageID := r.FormValue("pageId")
	if newPageID == "" {
		http.Error(w, "Page ID is required to add a widget", http.StatusBadRequest)
		return
	}

	widgetID := r.FormValue("widgetId")
	newParentIDStr := r.FormValue("newParentId")
	orderedWidgetIDs := r.Form["orderedIds[]"]

	widgetCfg, err := h.Store.GetWidgetConfig(r.Context(), widgetID)
	if err != nil {
		h.Logger.Err(err).Str("widget_id", widgetID).Msg("Failed to get widget config for reorder")
		http.Error(w, "Widget not found", http.StatusNotFound)
		return
	}

	var newParentID *string
	if newParentIDStr != "" {
		newParentID = &newParentIDStr
	}

	parentChanged := (widgetCfg.ParentID == nil && newParentID != nil) ||
		(widgetCfg.ParentID != nil && newParentID == nil) ||
		(widgetCfg.ParentID != nil && newParentID != nil && *widgetCfg.ParentID != *newParentID)

	if parentChanged {
		newOrderStr := r.FormValue("newOrderInParent")
		newOrder, err := strconv.Atoi(newOrderStr)
		if err != nil {
			http.Error(w, "Invalid new order for move operation", http.StatusBadRequest)
			return
		}
		newOrder++

		err = h.WidgetManager.MoveWidget(r.Context(), newPageID, widgetID, newParentID, newOrder, orderedWidgetIDs)
		if err != nil {
			h.Logger.Err(err).Msg("Failed to move widget")
			http.Error(w, "Failed to move widget", http.StatusInternalServerError)
			return
		}
		h.Logger.Debug().Str("widget_id", widgetID).Interface("new_parent_id", newParentID).Int("new_order", newOrder).Msg("Widget moved")
	} else {
		if len(orderedWidgetIDs) == 0 {
			http.Error(w, "Missing ordered widget IDs for reorder operation", http.StatusBadRequest)
			return
		}

		err = h.WidgetManager.ReorderWidgetsInParent(r.Context(), newPageID, newParentID, orderedWidgetIDs)
		if err != nil {
			h.Logger.Err(err).Msg("Failed to reorder widgets")
			http.Error(w, "Failed to reorder widgets", http.StatusInternalServerError)
			return
		}
		h.Logger.Debug().Interface("parent_id", newParentID).Msg("Widgets reordered in parent")
	}

	h.Logger.Debug().Str("widget_id", widgetID).Msg("Widget reordered/moved")
	w.WriteHeader(http.StatusOK)
}

func isCommonWidgetFormField(key string) bool {
	switch key {
	case "widget_type", "page_id", "parent_id", "name", "grid_column_span", "update_interval_minutes", "_method", "csrf_token", "hide_header_in_view_mode":
		return true
	default:
		return false
	}
}

func (h *WidgetActionHandlers) ForceWidgetUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID := vars["widget_id"]

	h.Logger.Debug().Str("widget_id", widgetID).Msg("Force update request received")
	err := h.WidgetManager.ForceUpdate(r.Context(), widgetID)
	if err != nil {
		utils.SendToastEvent(w, "error", err.Error())
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SendToastEvent(w, "info", "Update triggered. New data will appear shortly.")
	w.WriteHeader(http.StatusOK)
}

func (h *WidgetActionHandlers) RenderSingleWidgetPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	widgetID, ok := vars["widget_id"]
	if !ok {
		http.Error(w, "Widget ID missing from URL", http.StatusBadRequest)
		return
	}
	h.Logger.Debug().Str("widget_id", widgetID).Msg("Serving single widget page")

	widgetCfg, err := h.Store.GetWidgetConfig(r.Context(), widgetID)
	if err != nil {
		if errors.Is(err, data.ErrNotFound) {
			http.Error(w, "Widget not found", http.StatusNotFound)
		} else {
			http.Error(w, "Error retrieving widget data", http.StatusInternalServerError)
		}
		h.Logger.Err(err).Str("widget_id", widgetID).Msg("Failed to get widget config for solo render")
		return
	}

	meta, hasMeta := models.GetWidgetMeta(widgetCfg.Type)
	if !hasMeta {
		http.Error(w, fmt.Sprintf("Widget type '%s' not found or not registered.", widgetCfg.Type), http.StatusNotFound)
		return
	}

	renderedWidget, err := h.WidgetManager.GetWidgetRendered(r.Context(), widgetID)
	if err != nil {
		h.Logger.Err(err).Str("widget_id", widgetID).Msg("Failed to render widget for solo page")
		errorContent := partials.WidgetErrorState(widgetCfg, "Failed to render widget.")
		renderedWidget = partials.WidgetChromeWithMeta(widgetCfg, meta, errorContent, "", 0)
	}

	var scripts, styles = make(map[string]bool, 0), make(map[string]bool, 0)
	h.WidgetManager.GetWidgetRecursiveAssets(r.Context(), widgetID,  scripts, styles)


	soloPage := layout.WidgetSoloLayout(widgetCfg, scripts, styles, renderedWidget, h.Assets.GetHashedPath)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = soloPage.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Failed to render solo widget page", http.StatusInternalServerError)
		h.Logger.Err(err).Msg("Error rendering WidgetSoloLayout")
	}
}
