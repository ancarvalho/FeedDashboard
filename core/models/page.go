package models

type PageConfig struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PageOrder int    `json:"page_order"`
	IsDefault bool   `json:"is_default"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}
