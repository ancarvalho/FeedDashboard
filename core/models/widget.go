package models

import (
	"context"
	"database/sql"
)

type WidgetSQLQueries struct {
	CreateTable string
	Select      string
	Upsert      string
}

type DBExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type WidgetDataPersistence interface {
	Save(ctx context.Context, store DBExecutor, specificConfigID string) error
	Load(ctx context.Context, store DBExecutor, specificConfigID string) error
	EnsureTable(ctx context.Context, store DBExecutor) error
	DeleteAll(ctx context.Context, store DBExecutor) error
	GetAll(ctx context.Context, store DBExecutor) ([]SpecificDataExport, error)
	RestoreAll(ctx context.Context, store DBExecutor, exports []SpecificDataExport) error
}
