package models

type Notification struct {
	ID         string `json:"id"`
	WidgetID   string `json:"widget_id,omitempty"`
	WidgetName string `json:"widget_name,omitempty"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Type       string `json:"type"`     // e.g., "deal_match", "game_start", "event"
	Severity   string `json:"severity"` // "info", "success", "warning", "error"
	Link       string `json:"link,omitempty"`
	Icon       string `json:"icon,omitempty"`
	Timestamp  int64  `json:"timestamp"`
	Read       bool   `json:"read"`
}
