package models

type FormFieldOptionsItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type FormField struct {
	Name         string                 `json:"name"`
	Label        string                 `json:"label"`
	Type         string                 `json:"type"`
	DefaultValue any                    `json:"default_value,omitempty"`
	Required     bool                   `json:"required,omitempty"`
	Placeholder  string                 `json:"placeholder,omitempty"`
	Options      []FormFieldOptionsItem `json:"options,omitempty"`
	Min          *float64               `json:"min,omitempty"`
	Max          *float64               `json:"max,omitempty"`
	Step         *float64               `json:"step,omitempty"`
	Pattern      string                 `json:"pattern,omitempty"`
	HelpText     string                 `json:"help_text,omitempty"`
	Rows         int                    `json:"rows,omitempty"`
	ForceRefreshAfterChange bool `json:"force_refresh_after_change,omitempty"`
}
