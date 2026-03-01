package data

import (
	"context"
	"database/sql"
	"errors"
	"FeedDashboard/models"
	"fmt"
)



func (s *Store) DeleteSpecificWidgetData(ctx context.Context, widgetType string, specificDataID string) error {
	s.logger.Debug().Str("widget_type", widgetType).Str("id", specificDataID).Msg("Attempting to delete specific widget data")
	
	meta, ok := models.GetWidgetMeta(widgetType)
	if !ok {
		s.logger.Warn().Str("widget_type", widgetType).Msg("DeleteSpecificWidgetData: Metadata not found. Using fallback table name.")
	}

	if ok && meta.DataType == nil && meta.TypeString != "" {
		s.logger.Trace().Str("widget_type", widgetType).Msg("No specific data table for this type, skipping delete.")
		return nil
	}

	tableName := widgetTypeTableName(widgetType)
	q := fmt.Sprintf("DELETE FROM `%s` WHERE `specific_config_id` = ?;", tableName)
	res, err := s.db.ExecContext(ctx, q, specificDataID)
	if err != nil {
		s.logger.Err(err).Str("table", tableName).Str("id", specificDataID).Msg("Failed to execute delete query for specific data")
		return fmt.Errorf("DeleteSpecificWidgetData for %s ID %s: %w", widgetType, specificDataID, err)
	}
	aff, _ := res.RowsAffected()
	s.logger.Info().Str("table", tableName).Str("id", specificDataID).Int64("rows_affected", aff).Msg("Specific widget data deletion attempt completed")
	return nil
}

func (s *Store) GetWidgetLastFetchedAt(ctx context.Context, widgetType string, specificDataID string) (int64, error) {
	meta, ok := models.GetWidgetMeta(widgetType)
	if !ok || meta.DataType == nil {
		return 0, nil
	}
	tableName := widgetTypeTableName(widgetType)

	var fetchedAt int64
	query := fmt.Sprintf("SELECT last_fetched_at FROM `%s` WHERE specific_config_id = ?", tableName)

	err := s.db.QueryRowContext(ctx, query, specificDataID).Scan(&fetchedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("GetWidgetLastFetchedAt query for %s failed: %w", widgetType, err)
	}
	return fetchedAt, nil
}
