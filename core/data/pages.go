package data

import (
	"context"
	"database/sql"
	"errors"
	"FeedDashboard/models"
	"fmt"
	"time"
)

func (s *Store) CreatePage(ctx context.Context, page *models.PageConfig) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("CreatePage: failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var maxOrder sql.NullInt64
	err = tx.QueryRowContext(ctx, "SELECT MAX(page_order) FROM pages;").Scan(&maxOrder)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("CreatePage: failed to get max order: %w", err)
	}
	page.PageOrder = int(maxOrder.Int64) + 1
	page.CreatedAt = time.Now().Unix()
	page.UpdatedAt = page.CreatedAt

	query := `INSERT INTO pages (id, name, page_order, is_default, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, query, page.ID, page.Name, page.PageOrder, page.IsDefault, page.CreatedAt, page.UpdatedAt)
	if err != nil {
		return fmt.Errorf("CreatePage: failed to insert: %w", err)
	}

	if page.IsDefault {
		_, err := tx.ExecContext(ctx, "UPDATE pages SET is_default = 0 WHERE id != ?", page.ID)
		if err != nil {
			return fmt.Errorf("CreatePage: failed to unset other defaults: %w", err)
		}
	}

	return tx.Commit()
}

func (s *Store) GetPage(ctx context.Context, pageID string) (*models.PageConfig, error) {
	page := &models.PageConfig{}
	query := "SELECT id, name, page_order, is_default, created_at, updated_at FROM pages WHERE id = ?;"
	err := s.db.QueryRowContext(ctx, query, pageID).Scan(&page.ID, &page.Name, &page.PageOrder, &page.IsDefault, &page.CreatedAt, &page.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("GetPage: %w", err)
	}
	return page, nil
}

func (s *Store) GetPageByIDOrDefault(ctx context.Context, pageID string) (*models.PageConfig, error) {
	if pageID != "" {
		page, err := s.GetPage(ctx, pageID)
		if err == nil {
			return page, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	}
	return s.GetDefaultPage(ctx)
}

func (s *Store) GetAllPages(ctx context.Context) ([]*models.PageConfig, error) {
	query := "SELECT id, name, page_order, is_default, created_at, updated_at FROM pages ORDER BY page_order ASC;"
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetAllPages: %w", err)
	}
	defer rows.Close()

	var pages []*models.PageConfig
	for rows.Next() {
		page := &models.PageConfig{}
		if err := rows.Scan(&page.ID, &page.Name, &page.PageOrder, &page.IsDefault, &page.CreatedAt, &page.UpdatedAt); err != nil {
			return nil, fmt.Errorf("GetAllPages scan: %w", err)
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func (s *Store) GetDefaultPage(ctx context.Context) (*models.PageConfig, error) {
	page := &models.PageConfig{}
	query := "SELECT id, name, page_order, is_default, created_at, updated_at FROM pages WHERE is_default = 1 LIMIT 1;"
	err := s.db.QueryRowContext(ctx, query).Scan(&page.ID, &page.Name, &page.PageOrder, &page.IsDefault, &page.CreatedAt, &page.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return s.getFirstPage(ctx)
		}
		return nil, fmt.Errorf("GetDefaultPage: %w", err)
	}
	return page, nil
}

func (s *Store) getFirstPage(ctx context.Context) (*models.PageConfig, error) {
	page := &models.PageConfig{}
	query := "SELECT id, name, page_order, is_default, created_at, updated_at FROM pages ORDER BY page_order ASC LIMIT 1;"
	err := s.db.QueryRowContext(ctx, query).Scan(&page.ID, &page.Name, &page.PageOrder, &page.IsDefault, &page.CreatedAt, &page.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getFirstPage: %w", err)
	}
	return page, nil
}

func (s *Store) UpdatePage(ctx context.Context, page *models.PageConfig) error {
	page.UpdatedAt = time.Now().Unix()
	query := `UPDATE pages SET name = ?, updated_at = ? WHERE id = ? ;`
	_, err := s.db.ExecContext(ctx, query, page.Name, page.UpdatedAt, page.ID)
	return err
}

func (s *Store) DeletePage(ctx context.Context, pageID string) error {
	// Re-enable foreign keys for this connection just in case
	_, _ = s.db.ExecContext(ctx, "PRAGMA foreign_keys = ON;")

	query := "DELETE FROM pages WHERE id = ? ;"
	res, err := s.db.ExecContext(ctx, query, pageID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UpdatePageOrders(ctx context.Context, orderedPageIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UpdatePageOrders: begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "UPDATE pages SET page_order = ?, updated_at = ? WHERE id = ?;")
	if err != nil {
		return fmt.Errorf("UpdatePageOrders: prepare statement: %w", err)
	}
	defer stmt.Close()

	updatedAt := time.Now().Unix()
	for i, pageID := range orderedPageIDs {
		order := i + 1
		_, err := stmt.ExecContext(ctx, order, updatedAt, pageID)
		if err != nil {
			return fmt.Errorf("UpdatePageOrders: exec for page %s: %w", pageID, err)
		}
	}
	return tx.Commit()
}

func (s *Store) SetDefaultPage(ctx context.Context, pageID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("SetDefaultPage: begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE pages SET is_default = 0")
	if err != nil {
		return fmt.Errorf("SetDefaultPage: unset old default: %w", err)
	}

	_, err = tx.ExecContext(ctx, "UPDATE pages SET is_default = 1 WHERE id = ? ;", pageID)
	if err != nil {
		return fmt.Errorf("SetDefaultPage: set new default: %w", err)
	}
	return tx.Commit()
}
