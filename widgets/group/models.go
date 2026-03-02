package group

type GroupWidgetData struct {
	DisplayMode string `json:"display_mode" db:"display_mode"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
