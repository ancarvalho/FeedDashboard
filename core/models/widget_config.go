package models

type WidgetConfig struct {
	ID                   string  `json:"id"`
	PageID               string  `json:"page_id"`
	Name                 string  `json:"name"`
	Type                 string  `json:"type"`
	ParentID             *string `json:"parent_id"`
	WidgetOrder          uint    `json:"widget_order"`
	SpecificConfigID     string  `json:"specific_config_id"`
	HideHeaderInViewMode bool    `json:"hide_header_in_view_mode"`
	GridColumnSpan       uint8   `json:"grid_column_span"`
	UpdateInterval       uint    `json:"update_interval"`
	CreatedAt            int64   `json:"created_at"`
	UpdatedAt            int64   `json:"updated_at"`
}

func NewWidgetConfig(id, name, widgetType, pageID string, parentId *string, specific_config_id string, order uint, grid_column_span uint8, hide_header_in_view_mode bool, update_interval uint) *WidgetConfig {
	if grid_column_span > 5 {
		grid_column_span = 5
	}

	return &WidgetConfig{
		ID:                   id,
		PageID:               pageID,
		Name:                 name,
		Type:                 widgetType,
		ParentID:             parentId,
		WidgetOrder:          order,
		SpecificConfigID:     specific_config_id,
		HideHeaderInViewMode: hide_header_in_view_mode,
		GridColumnSpan:       grid_column_span,
		UpdateInterval:       update_interval,
	}
}
