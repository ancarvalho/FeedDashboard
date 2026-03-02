package deals

import (
)

type DealsData struct {
	Provider        string               `json:"provider" db:"provider"`
	FetchLimit      int                  `json:"fetch_limit" db:"fetch_limit"`
	DisplayLimit    int                  `json:"display_limit" db:"display_limit"`
	Style           string               `json:"style" db:"style"`
	TrackedKeywords map[string]int64     `json:"tracked_keywords" db:"tracked_keywords"`
	LastFetchedAt   int64                `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError      string               `json:"fetch_error,omitempty" db:"fetch_error"`

	// Persistence
	Deals []DealInfo `json:"deals" db:"deals"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type DealInfo struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Price        float64   `json:"price"`
	OldPrice     float64   `json:"old_price"`
	CommentCount int       `json:"comment_count"`
	SourceUrl    string    `json:"source_url"`
	ImageUrl     string    `json:"image_url"`
	StoreName    string    `json:"store_name"`
	StoreLogoUrl string    `json:"store_logo_url"`
	PostedAt     int64     `json:"posted_at"`
	IsTracked    bool      `json:"is_tracked"`
	PriceHistory []float64 `json:"price_history,omitempty"`
}
