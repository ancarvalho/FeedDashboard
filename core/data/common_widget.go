package data

import (
	"context"
	"database/sql"
	"errors"
	"FeedDashboard/models"
	"fmt"
	"time"
)

func (s *Store) CreateWidgetConfig(ctx context.Context, config *models.WidgetConfig) error {
	query := `INSERT INTO widgets (id, page_id, name, type, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`
	config.CreatedAt = time.Now().Unix()
	config.UpdatedAt = config.CreatedAt

	_, err := s.db.ExecContext(ctx, query, config.ID, config.PageID, config.Name, config.Type, config.ParentID, config.WidgetOrder, config.SpecificConfigID, config.GridColumnSpan, int64(time.Duration(config.UpdateInterval).Seconds()), config.HideHeaderInViewMode, config.CreatedAt, config.UpdatedAt)
	if err != nil {
		return fmt.Errorf("CreateWidgetConfig: %w", err)
	}
	s.logger.Debug().Str("widget_id", config.ID).Str("type", config.Type).Msg("Widget config created")
	return nil
}

func (s *Store) GetWidgetConfig(ctx context.Context, widgetID string) (*models.WidgetConfig, error) {
	cfg := &models.WidgetConfig{}
	var intervalSecs int64
	query := `SELECT id, page_id, name, type, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at FROM widgets WHERE id = ? `

	err := s.db.QueryRowContext(ctx, query, widgetID).
		Scan(&cfg.ID, &cfg.PageID, &cfg.Name, &cfg.Type, &cfg.ParentID, &cfg.WidgetOrder, &cfg.SpecificConfigID, &cfg.GridColumnSpan, &intervalSecs, &cfg.HideHeaderInViewMode, &cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("GetWidgetConfig for ID %s: %w", widgetID, err)
	}
	cfg.UpdateInterval = models.Duration(time.Duration(intervalSecs) * time.Second)
	return cfg, nil
}

func (s *Store) GetWidgetConfigsByParentID(ctx context.Context, pageID string, parentID *string) ([]*models.WidgetConfig, error) {
	var query string
	var rows *sql.Rows
	var err error

	baseQuery := `SELECT id, name, type, page_id, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at FROM widgets WHERE page_id = ? AND`
	if parentID == nil {
		query = baseQuery + ` parent_id IS NULL ORDER BY widget_order ASC;`
		rows, err = s.db.QueryContext(ctx, query, pageID)
	} else {
		query = baseQuery + ` parent_id = ? ORDER BY widget_order ASC;`
		rows, err = s.db.QueryContext(ctx, query, pageID, *parentID)
	}

	if err != nil {
		return nil, fmt.Errorf("GetWidgetConfigsByParentID for parent %v: %w", parentID, err)
	}
	defer rows.Close()

	var configs []*models.WidgetConfig
	for rows.Next() {
		cfg := &models.WidgetConfig{}
		var intervalSecs int64
		if err := rows.Scan(&cfg.ID, &cfg.Name, &cfg.Type, &cfg.PageID, &cfg.ParentID, &cfg.WidgetOrder,
			&cfg.SpecificConfigID, &cfg.GridColumnSpan, &intervalSecs, &cfg.HideHeaderInViewMode,
			&cfg.CreatedAt, &cfg.UpdatedAt); err != nil {
			return nil, fmt.Errorf("GetWidgetConfigsByParentID scan: %w", err)
		}
		cfg.UpdateInterval = models.Duration(time.Duration(intervalSecs) * time.Second)
		configs = append(configs, cfg)
	}
	return configs, rows.Err()
}

func (s *Store) GetWidgetConfigsByExistingParentID(ctx context.Context, parentID string) ([]*models.WidgetConfig, error) {
	var rows *sql.Rows
	var err error

	query := `SELECT id, name, type, page_id, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at FROM widgets WHERE parent_id = ? ORDER BY widget_order ASC;`
	rows, err = s.db.QueryContext(ctx, query, parentID)

	if err != nil {
		return nil, fmt.Errorf("GetWidgetConfigsByParentID for parent %v: %w", parentID, err)
	}
	defer rows.Close()

	var configs []*models.WidgetConfig
	for rows.Next() {
		cfg := &models.WidgetConfig{}
		var intervalSecs int64
		if err := rows.Scan(&cfg.ID, &cfg.Name, &cfg.Type, &cfg.PageID, &cfg.ParentID, &cfg.WidgetOrder,
			&cfg.SpecificConfigID, &cfg.GridColumnSpan, &intervalSecs, &cfg.HideHeaderInViewMode,
			&cfg.CreatedAt, &cfg.UpdatedAt); err != nil {
			return nil, fmt.Errorf("GetWidgetConfigsByParentID scan: %w", err)
		}
		cfg.UpdateInterval = models.Duration(time.Duration(intervalSecs) * time.Second)
		configs = append(configs, cfg)
	}
	return configs, rows.Err()
}

func (s *Store) GetWidgetConfigs(ctx context.Context) ([]*models.WidgetConfig, error) {
	query := `SELECT id, page_id, name, type, parent_id, widget_order, specific_config_id, grid_column_span, update_interval_seconds, hide_header_in_view_mode, created_at, updated_at FROM widgets ORDER BY page_id ASC, parent_id ASC, widget_order ASC;`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetWidgetConfigs: %w", err)
	}
	defer rows.Close()
	var configs []*models.WidgetConfig
	for rows.Next() {
		cfg := &models.WidgetConfig{}
		var intervalSecs int64
		if err := rows.Scan(&cfg.ID, &cfg.PageID, &cfg.Name, &cfg.Type, &cfg.ParentID, &cfg.WidgetOrder, &cfg.SpecificConfigID, &cfg.GridColumnSpan, &intervalSecs, &cfg.HideHeaderInViewMode, &cfg.CreatedAt, &cfg.UpdatedAt); err != nil {
			return nil, fmt.Errorf("GetWidgetConfigs scan: %w", err)
		}
		cfg.UpdateInterval = models.Duration(time.Duration(intervalSecs) * time.Second)
		configs = append(configs, cfg)
	}
	return configs, rows.Err()
}

func (s *Store) UpdateWidgetConfig(ctx context.Context, config *models.WidgetConfig) error {
	query := `UPDATE widgets SET name = ?, grid_column_span = ?, update_interval_seconds = ?, hide_header_in_view_mode = ?, updated_at = ? WHERE id = ? ;`
	config.UpdatedAt = time.Now().Unix()

	_, err := s.db.ExecContext(ctx, query, config.Name, config.GridColumnSpan, int64(time.Duration(config.UpdateInterval).Seconds()), config.HideHeaderInViewMode, config.UpdatedAt, config.ID)
	if err != nil {
		return fmt.Errorf("UpdateWidgetConfig for ID %s: %w", config.ID, err)
	}
	s.logger.Debug().Str("widget_id", config.ID).Msg("Widget config updated")
	return nil
}

func (s *Store) DeleteWidgetConfig(ctx context.Context, widgetID string) error {
	// Re-enable foreign keys for this connection just in case
	_, _ = s.db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")

	query := "DELETE FROM widgets WHERE id = ?;"
	result, err := s.db.ExecContext(ctx, query, widgetID)
	if err != nil {
		return fmt.Errorf("DeleteWidgetConfig for ID %s: %w", widgetID, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	s.logger.Debug().Str("widget_id", widgetID).Msg("Widget config deleted")
	return nil
}

func (s *Store) UpdateWidgetParentAndOrder(ctx context.Context, widgetID, pageID string, newParentID *string, orderedWidgetIDs []string) error {
	maxOrder, err := s.GetMaxWidgetOrderForParent(ctx, pageID, newParentID)
	if err != nil {
		return fmt.Errorf("UpdateWidgetParentAndOrder: failed to retrieve parent max order: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UpdateWidgetParentAndOrder: failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "UPDATE widgets SET widget_order = ?, updated_at = ?, parent_id = ?, page_id = ? WHERE id = ? ")
	if err != nil {
		return fmt.Errorf("UpdateWidgetParentAndOrder: failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	updatedAt := time.Now().Unix()
	for i, currentWidgetID := range orderedWidgetIDs {
		order := i + maxOrder + 1
		if _, err := stmt.ExecContext(ctx, order, updatedAt, newParentID, pageID, currentWidgetID); err != nil {
			return fmt.Errorf("UpdateWidgetParentAndOrder: failed to update order for widget %s: %w", currentWidgetID, err)
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateWidgetOrdersForParent(ctx context.Context, pageID string, parentID *string, orderedWidgetIDs []string) error {
	maxOrder, err := s.GetMaxWidgetOrderForParent(ctx, pageID, parentID)
	if err != nil {
		return fmt.Errorf("UpdateWidgetOrdersForParent: failed to retrieve parent max order: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UpdateWidgetOrdersForParent: failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "UPDATE widgets SET widget_order = ?, updated_at = ? WHERE id = ? ")
	if err != nil {
		return fmt.Errorf("UpdateWidgetOrdersForParent: failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	updatedAt := time.Now().Unix()
	for i, widgetID := range orderedWidgetIDs {
		order := i + maxOrder + 1
		if _, err := stmt.ExecContext(ctx, order, updatedAt, widgetID); err != nil {
			return fmt.Errorf("UpdateWidgetOrdersForParent: failed to update order for widget %s: %w", widgetID, err)
		}
	}
	return tx.Commit()
}

func (s *Store) GetMaxWidgetOrderForParent(ctx context.Context, pageID string, parentID *string) (int, error) {
	var maxOrder sql.NullInt64
	var query string
	var err error

	baseQuery := "SELECT MAX(widget_order) FROM widgets WHERE"
	if parentID == nil {
		query = baseQuery + " page_id = ? AND parent_id IS NULL;"
		err = s.db.QueryRowContext(ctx, query, pageID).Scan(&maxOrder)
	} else {
		query = baseQuery + " parent_id = ?;"
		err = s.db.QueryRowContext(ctx, query, *parentID).Scan(&maxOrder)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("GetMaxWidgetOrderForParent for parent %v: %w", parentID, err)
	}
	if !maxOrder.Valid {
		return 0, nil
	}
	return int(maxOrder.Int64), nil
}

func (s *Store) MoveWidget(ctx context.Context, pageID string, widgetID string, newParentID *string, newOrder int) error {
	stmt, err := s.db.PrepareContext(ctx, "UPDATE widgets SET widget_order = ?, updated_at = ?, parent_id = ?, page_id = ? WHERE id = ?")
	if err != nil {
		return fmt.Errorf("MoveWidget: failed to prepare statement: %w", err)
	}
	defer stmt.Close()
	updatedAt := time.Now().Unix()
	if _, err := stmt.ExecContext(ctx, newOrder, updatedAt, newParentID, pageID, widgetID); err != nil {
		return fmt.Errorf("MoveWidget: failed to update order for widget %s: %w", widgetID, err)
	}
	return nil
}

var _ models.Store = (*Store)(nil)
