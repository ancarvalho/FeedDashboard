package models

type DashboardExport struct {
	Version      int                             `json:"version"`
	ExportedAt   string                          `json:"exported_at"`
	Pages        []*PageConfig                   `json:"pages"`
	Widgets      []*WidgetConfig                 `json:"widgets"`
	SpecificData map[string][]SpecificDataExport `json:"specific_data"`
}

type SpecificDataExport struct {
	ID   string      `json:"id"`
	Data interface{} `json:"data"`
}
