package data

import (
	"context"
	"database/sql"
	"errors"
	"FeedDashboard/models"
	"fmt"
	"time"
)

func (s *Store) SaveNotification(ctx context.Context, n models.Notification) error {
	query := `INSERT INTO notifications (id, widget_id, widget_name, title, message, type, severity, link, icon, read, timestamp)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	          ON CONFLICT(id) DO UPDATE SET
	          widget_name = excluded.widget_name,
	          title = excluded.title,
	          message = excluded.message,
	          type = excluded.type,
	          severity = excluded.severity,
	          link = excluded.link,
	          icon = excluded.icon,
	          read = excluded.read,
	          timestamp = excluded.timestamp;`
	
	readInt := 0
	if n.Read {
		readInt = 1
	}
	
	ts := n.Timestamp
	if ts == 0 {
		ts = time.Now().Unix()
	}

	_, err := s.db.ExecContext(ctx, query,
		n.ID, n.WidgetID, n.WidgetName, n.Title, n.Message, n.Type, n.Severity, n.Link, n.Icon, readInt, ts,
	)
	if err != nil {
		return fmt.Errorf("SaveNotification: %w", err)
	}
	return nil
}

func (s *Store) GetNotifications(ctx context.Context, limit int) ([]models.Notification, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `SELECT id, widget_id, widget_name, title, message, type, severity, link, icon, read, timestamp
	          FROM notifications ORDER BY timestamp DESC LIMIT ?;`
	
	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("GetNotifications: %w", err)
	}
	defer rows.Close()

	var res []models.Notification
	for rows.Next() {
		var n models.Notification
		var readInt int
		err := rows.Scan(
			&n.ID, &n.WidgetID, &n.WidgetName, &n.Title, &n.Message, &n.Type, &n.Severity, &n.Link, &n.Icon, &readInt, &n.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("GetNotifications scan: %w", err)
		}
		n.Read = readInt == 1
		res = append(res, n)
	}
	return res, rows.Err()
}

func (s *Store) MarkNotificationAsRead(ctx context.Context, id string) error {
	query := `UPDATE notifications SET read = 1 WHERE id = ?;`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

func (s *Store) MarkAllNotificationsAsRead(ctx context.Context) error {
	query := `UPDATE notifications SET read = 1;`
	_, err := s.db.ExecContext(ctx, query)
	return err
}

func (s *Store) ClearAllNotifications(ctx context.Context) error {
	query := `DELETE FROM notifications;`
	_, err := s.db.ExecContext(ctx, query)
	return err
}

func (s *Store) NotificationExists(ctx context.Context, id string) (bool, error) {
	var exists int
	query := `SELECT 1 FROM notifications WHERE id = ? LIMIT 1;`
	err := s.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
