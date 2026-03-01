package data

import (
	"context"
	"strings"

	"fmt"
	"reflect"

	"time"

	"FeedDashboard/models"
	"FeedDashboard/utils"
)

var registeredWidgetDataTables = make(map[string]reflect.Type)

func (s *Store) RegisterWidgetDataTable(widgetType string, dataType reflect.Type) {
	if dataType == nil {
		s.logger.Debug().Str("widget_type", widgetType).Msg("Widget type has no specific data table to register.")
		return
	}
	actualType := dataType
	if actualType.Kind() == reflect.Ptr {
		actualType = actualType.Elem()
	}
	if actualType.Kind() != reflect.Struct {
		s.logger.Error().Str("widget_type", widgetType).Str("kind", actualType.Kind().String()).Msg("Cannot register widget data table for non-struct type")
		return
	}

	tableName := widgetTypeTableName(widgetType)
	s.logger.Debug().Str("widget_type", widgetType).Str("table_name", tableName).Msg("Registering widget data table for schema creation")
	registeredWidgetDataTables[tableName] = dataType
}

func widgetTypeTableName(widgetType string) string {
	safeName := strings.ReplaceAll(widgetType, "-", "_")
	safeName = strings.ReplaceAll(safeName, ".", "_")
	return "widget_" + safeName + "_data"
}

func (s *Store) EnsureSchema() error {
	ctx := context.Background()

	allMetas := models.GetAllWidgetMetas()
	for _, meta := range allMetas {
		if meta.DataType != nil {
			s.RegisterWidgetDataTable(meta.TypeString, meta.DataType)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction for schema creation: %w", err)
	}
	defer tx.Rollback()

	s.logger.Debug().Msg("Starting database schema setup...")
	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS pages (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			page_order INTEGER NOT NULL,
			is_default INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			UNIQUE(name)
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create pages table: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS widgets (
			id TEXT PRIMARY KEY,
			page_id TEXT NOT NULL,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			parent_id TEXT,
			widget_order INTEGER NOT NULL,
			specific_config_id TEXT NOT NULL UNIQUE,
			grid_column_span INTEGER NOT NULL DEFAULT 1,
			update_interval_seconds INTEGER NOT NULL DEFAULT 0,
			hide_header_in_view_mode INTEGER NOT NULL DEFAULT 1,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			FOREIGN KEY (parent_id) REFERENCES widgets(id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
			FOREIGN KEY (page_id) REFERENCES pages(id) ON DELETE CASCADE,
			UNIQUE(page_id, parent_id, widget_order)
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create widgets table: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS notifications (
			id TEXT PRIMARY KEY,
			widget_id TEXT NOT NULL,
			widget_name TEXT NOT NULL,
			title TEXT NOT NULL,
			message TEXT NOT NULL,
			type TEXT NOT NULL,
			severity TEXT NOT NULL,
			link TEXT,
			icon TEXT,
			read INTEGER NOT NULL DEFAULT 0,
			timestamp INTEGER NOT NULL,
			FOREIGN KEY (widget_id) REFERENCES widgets(id) ON DELETE CASCADE
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create notifications table: %w", err)
	}
	s.logger.Debug().Msg("Core tables (pages, widgets, notifications) ensured.")

	var pageCount int
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM pages;").Scan(&pageCount)
	if err != nil {
		return fmt.Errorf("failed to check for existing pages: %w", err)
	}

	if pageCount == 0 {
		now := time.Now().Unix()
		defaultPage := models.PageConfig{
			ID:        utils.NewID(),
			Name:      "Home",
			PageOrder: 1,
			IsDefault: true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		if _, err = tx.
			ExecContext(ctx,
				"INSERT INTO pages (id, name, page_order, is_default, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
				defaultPage.ID, defaultPage.Name, defaultPage.PageOrder, defaultPage.IsDefault, defaultPage.CreatedAt, defaultPage.UpdatedAt,
			); err != nil {
			return fmt.Errorf("failed to create default page: %w", err)
		}
		s.logger.Debug().Str("page_id", defaultPage.ID).Msg("Created default 'Home' page for user.")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit schema transaction: %w", err)
	}
	s.logger.Debug().Msg("Database schema verified and updated successfully.")
	return nil
}
