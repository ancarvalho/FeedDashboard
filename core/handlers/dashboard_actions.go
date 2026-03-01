package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/templates/forms"
	"FeedDashboard/utils"
	"encoding/json"

	"fmt"
	"net/http"
	"time"
)

type DashboardActionHandlers struct {
	*app.CommonServices
}

func NewDashboardActionHandlers(cs *app.CommonServices) *DashboardActionHandlers {
	return &DashboardActionHandlers{CommonServices: cs}
}

func (h *DashboardActionHandlers) GetImportForm(w http.ResponseWriter, r *http.Request) {
	utils.SendOpenModal(w, "Import Dashboard")
	forms.ImportDashboardForm().Render(r.Context(), w)
}

func (h *DashboardActionHandlers) ExportDashboard(w http.ResponseWriter, r *http.Request) {
	exportData, err := h.Store.GetAllDashboardData(r.Context())
	if err != nil {
		h.Logger.Err(err).Msg("Failed to get data for export")
		http.Error(w, "Failed to export data", http.StatusInternalServerError)
		return
	}

	exportData.Version = 1
	exportData.ExportedAt = time.Now().UTC().Format(time.RFC3339)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"dashboard_export_%s.json\"", time.Now().Format("20060102")))

	if err := json.NewEncoder(w).Encode(exportData); err != nil {
		h.Logger.Err(err).Msg("Failed to encode and write export data")
	}
}

func (h *DashboardActionHandlers) ImportDashboard(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.SendToastEvent(w, "error", "Invalid form data.")
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("importFile")
	if err != nil {
		utils.SendToastEvent(w, "error", "Import file is missing.")
		http.Error(w, "Import file not found", http.StatusBadRequest)
		return
	}
	defer file.Close()

	var importData models.DashboardExport
	if err := json.NewDecoder(file).Decode(&importData); err != nil {
		utils.SendToastEvent(w, "error", "Invalid JSON format.")
		http.Error(w, "Could not decode JSON file", http.StatusBadRequest)
		return
	}

	h.WidgetManager.StopAndRemoveAllWidgets(r.Context())

	if err := h.Store.ImportData(r.Context(), &importData); err != nil {
		h.Logger.Err(err).Msg("Failed to import data into store")
		utils.SendToastEvent(w, "error", "Failed to import dashboard.")
		http.Error(w, "Import failed", http.StatusInternalServerError)

		h.WidgetManager.LoadAndInitializeAllWidgets(r.Context())
		return
	}

	if err := h.WidgetManager.LoadAndInitializeAllWidgets(r.Context()); err != nil {
		h.Logger.Err(err).Msg("Failed to initialize widgets after import")
	}

	utils.SendToastEvent(w, "success", "Dashboard imported successfully! The page will now reload.")
	w.Header().Set("HX-Refresh", "true")
	utils.SendCloseModal(w)
}
