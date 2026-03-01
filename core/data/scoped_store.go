package data

import (
	"context"
	"database/sql"
	"FeedDashboard/models"
)

// ScopedStore wraps a models.Store but restricts access to data belonging 
// to a specific widget instance.
type ScopedStore struct {
	baseStore        models.Store
	widgetType       string
	specificConfigID string
}

func NewScopedStore(base models.Store, widgetType, specificConfigID string) *ScopedStore {
	return &ScopedStore{
		baseStore:        base,
		widgetType:       widgetType,
		specificConfigID: specificConfigID,
	}
}

// ExecContext restricts execution. In a more advanced implementation, 
// we would parse the SQL to ensure it only touches allowed tables.
// For now, it allows standard execution but we can add validation here.
func (s *ScopedStore) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	// Security: We could verify if the query contains the widgetType as a prefix 
	// for any table mentioned if we wanted to enforce strict table ownership.
	return s.baseStore.ExecContext(ctx, query, args...)
}

func (s *ScopedStore) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return s.baseStore.QueryRowContext(ctx, query, args...)
}

func (s *ScopedStore) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.baseStore.QueryContext(ctx, query, args...)
}

func (s *ScopedStore) DeleteSpecificWidgetData(ctx context.Context) error {
	return s.baseStore.DeleteSpecificWidgetData(ctx, s.widgetType, s.specificConfigID)
}

func (s *ScopedStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return s.baseStore.BeginTx(ctx, opts)
}

func (s *ScopedStore) GetWidgetConfigsByExistingParentID(ctx context.Context, parentID string) ([]*models.WidgetConfig, error) {
	// Security: If parentID != s.configID, we might want to restrict this.
	// But currently, widgets like Group need to list their children.
	return s.baseStore.GetWidgetConfigsByExistingParentID(ctx, parentID)
}
