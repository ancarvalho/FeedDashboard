package models


// Standard Event Bus Topics
const (
	TopicWidgetUpdated = "widget.updated"
	TopicInteraction   = "interaction.occurred"
	TopicSystemAlert   = "system.alert"
	TopicDataStale     = "data.stale"
	TopicNotification  = "notification.occurred"
	TopicNotificationCount = "notification.count_changed"
)

type SystemAlertPayload struct {
	Level     string `json:"level"` // "info", "warn", "error"
	Message   string `json:"message"`
	Source    string `json:"source"`
	Timestamp int64  `json:"timestamp"`
}

type EventBus interface {
	Publish(topic string, payload any)
	Subscribe(pattern string, handler func(any))
}
