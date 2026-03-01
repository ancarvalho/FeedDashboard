package data

import (
	"context"
	"FeedDashboard/models"
	"fmt"
	"reflect"
	"time"
)

func (s *Store) GetAllDashboardData(ctx context.Context) (*models.DashboardExport, error) {
	pages, err := s.GetAllPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not get pages for export: %w", err)
	}

	widgets, err := s.GetWidgetConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not get widgets for export: %w", err)
	}

	specificData := make(map[string][]models.SpecificDataExport)

	allMetas := models.GetAllWidgetMetas()
	for _, meta := range allMetas {
		if meta.DataType == nil {
			continue
		}

		// Create an instance of the data type to access generated methods
		instance := reflect.New(meta.DataType).Interface()
		if persistence, ok := instance.(models.WidgetDataPersistence); ok {
			exports, err := persistence.GetAll(ctx, s)
			if err != nil {
				s.logger.Err(err).Str("type", meta.TypeString).Msg("Failed to export specific widget data")
				// We continue exporting other widgets even if one fails?
				// Or return error? Better to warn and continue for partial export?
				// For now, let's error out to ensure integrity.
				return nil, fmt.Errorf("failed to export data for %s: %w", meta.TypeString, err)
			}
			if len(exports) > 0 {
				specificData[meta.TypeString] = exports
			}
		}
	}

	return &models.DashboardExport{
		Pages:        pages,
		Widgets:      widgets,
		SpecificData: specificData,
	}, nil
}

func (s *Store) ImportData(ctx context.Context, data *models.DashboardExport) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin import transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM widgets;"); err != nil {
		return fmt.Errorf("failed to delete old widgets: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM pages;"); err != nil {
		return fmt.Errorf("failed to delete old pages: %w", err)
	}

	pageStmt, err := tx.PrepareContext(ctx, `INSERT INTO pages (id, name, page_order, is_default, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare page statement: %w", err)
	}
	defer pageStmt.Close()
	for _, page := range data.Pages {
		_, err := pageStmt.ExecContext(ctx, page.ID, page.Name, page.PageOrder, page.IsDefault, page.CreatedAt, page.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert page %s: %w", page.Name, err)
		}
	}

	widgetStmt, err := tx.PrepareContext(ctx, `INSERT INTO widgets (id, page_id, name, type, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare widget statement: %w", err)
	}
	defer widgetStmt.Close()
	for _, widget := range data.Widgets {
		// UpdateInterval is Duration (int64 seconds)
		_, err := widgetStmt.ExecContext(ctx, widget.ID, widget.PageID, widget.Name, widget.Type, widget.ParentID, widget.WidgetOrder, widget.SpecificConfigID, widget.GridColumnSpan, int64(time.Duration(widget.UpdateInterval).Seconds()), widget.HideHeaderInViewMode, widget.CreatedAt, widget.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert widget %s: %w", widget.Name, err)
		}
	}

	// Import Specific Data
	for typeString, exports := range data.SpecificData {
		meta, ok := models.GetWidgetMeta(typeString)
		if !ok || meta.DataType == nil {
			continue
		}

		instance := reflect.New(meta.DataType).Interface()
		if persistence, ok := instance.(models.WidgetDataPersistence); ok {
			// Clear old data for this type
			if err := persistence.DeleteAll(ctx, tx); err != nil {
				return fmt.Errorf("failed to clear data for %s: %w", typeString, err)
			}

			// Restore new data
			if err := persistence.RestoreAll(ctx, tx, exports); err != nil {
				return fmt.Errorf("failed to restore data for %s: %w", typeString, err)
			}
		}
	}

	return tx.Commit()
}
