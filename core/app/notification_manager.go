package app

import (
	"FeedDashboard/models"
	"context"
	"sync"

	"github.com/rs/zerolog"
)

type NotificationManager struct {
	logger        zerolog.Logger
	notifications []models.Notification
	maxCount      int
	mu            sync.RWMutex
	eventBus      models.EventBus
	store         models.Store
}

func NewNotificationManager(logger zerolog.Logger, maxCount int, eb models.EventBus, s models.Store) *NotificationManager {
	if maxCount <= 0 {
		maxCount = 100
	}
	m := &NotificationManager{
		logger:        logger.With().Str("component", "notifications").Logger(),
		notifications: make([]models.Notification, 0),
		maxCount:      maxCount,
		eventBus:      eb,
		store:         s,
	}
	// Load existing notifications from DB
	if s != nil {
		history, err := s.GetNotifications(context.Background(), maxCount)
		if err == nil {
			m.notifications = history
		} else {
			m.logger.Err(err).Msg("Failed to load notification history")
		}
	}
	return m
}

func (m *NotificationManager) publishCount() {
	if m.eventBus != nil {
		m.eventBus.Publish(models.TopicNotificationCount, m.GetUnreadCount())
	}
}

func (m *NotificationManager) Add(n models.Notification) bool {
	ctx := context.Background()

	m.mu.Lock()
	// Check in-memory first for quick skip
	for _, existing := range m.notifications {
		if existing.ID == n.ID {
			m.logger.Debug().Str("id", n.ID).Msg("Skipping duplicate notification (in-memory)")
			m.mu.Unlock()
			return false
		}
	}

	// Check for existence if store is available
	if m.store != nil {
		exists, err := m.store.NotificationExists(ctx, n.ID)
		if err == nil && exists {
			m.logger.Debug().Str("id", n.ID).Msg("Skipping duplicate notification (persistent)")
			m.mu.Unlock()
			return false
		}

		// Persist to DB
		if err := m.store.SaveNotification(ctx, n); err != nil {
			m.logger.Err(err).Str("id", n.ID).Msg("Failed to persist notification")
		}
	}

	// Prepend to list (newest first)
	m.notifications = append([]models.Notification{n}, m.notifications...)

	// Trim if exceeds maxCount
	if len(m.notifications) > m.maxCount {
		m.notifications = m.notifications[:m.maxCount]
	}
	m.mu.Unlock()

	m.logger.Debug().Str("id", n.ID).Str("title", n.Title).Msg("Notification added")
	m.publishCount()
	return true
}

func (m *NotificationManager) GetAll() []models.Notification {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to avoid concurrent access issues with the slice
	res := make([]models.Notification, len(m.notifications))
	copy(res, m.notifications)
	return res
}

func (m *NotificationManager) MarkAsRead(id string) {
	if m.store != nil {
		_ = m.store.MarkNotificationAsRead(context.Background(), id)
	}
	m.mu.Lock()
	for i := range m.notifications {
		if m.notifications[i].ID == id {
			m.notifications[i].Read = true
			break
		}
	}
	m.mu.Unlock()
	m.publishCount()
}

func (m *NotificationManager) MarkAllAsRead() {
	if m.store != nil {
		_ = m.store.MarkAllNotificationsAsRead(context.Background())
	}
	m.mu.Lock()
	for i := range m.notifications {
		m.notifications[i].Read = true
	}
	m.mu.Unlock()
	m.publishCount()
}

func (m *NotificationManager) ClearAll() {
	if m.store != nil {
		_ = m.store.ClearAllNotifications(context.Background())
	}
	m.mu.Lock()
	m.notifications = make([]models.Notification, 0)
	m.mu.Unlock()
	m.publishCount()
}

func (m *NotificationManager) GetUnreadCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, n := range m.notifications {
		if !n.Read {
			count++
		}
	}
	return count
}
