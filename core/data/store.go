package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"FeedDashboard/models"

	"github.com/rs/zerolog"

	_ "github.com/mattn/go-sqlite3"
)

var ErrNotFound = errors.New("requested item not found")

type dbExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type Store struct {
	db     *sql.DB
	logger zerolog.Logger
}

func NewStore(dataSourceName string, logger zerolog.Logger) (*Store, error) {
	separator := "?"
	if strings.Contains(dataSourceName, "?") {
		separator = "&"
	}
	connStr := fmt.Sprintf("%s%s_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000", dataSourceName, separator)
	db, err := sql.Open("sqlite3", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	store := &Store{db: db, logger: logger}
	logger.Debug().Str("datasource", dataSourceName).Msg("Database connection established")
	return store, nil
}

func (s *Store) Close() error {
	s.logger.Debug().Msg("Closing database connection")
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Store) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

func (s *Store) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, query, args...)
}

func (s *Store) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, query, args...)
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, opts)
}

var _ models.Store = (*Store)(nil)
