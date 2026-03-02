package crypto


type CryptoData struct {
	SymbolsText    string       `json:"symbols_text" db:"symbols_text"`
	SortBy         string       `json:"sort_by" db:"sort_by"`
	MaxPricePoints int          `json:"max_price_points" db:"max_price_points"`
	CollapseAfter  int          `json:"collapse_after" db:"collapse_after"`
	Coins          []CryptoInfo `json:"coins,omitempty" db:"coins"`
	FetchError     string       `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt  int64        `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type PriceAlert struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"` // "above", "below"
	TargetPrice   float64 `json:"target_price"`
	LastTriggered int64   `json:"last_triggered"`
	CreatedAt     int64   `json:"created_at"`
	Frequency     string  `json:"frequency"` // "once", "daily", "weekly", "monthly"
}

type CryptoInfo struct {
	Symbol      string       `json:"symbol"`
	BaseAsset   string       `json:"base_asset"`
	QuoteAsset  string       `json:"quote_asset"`
	Name        string       `json:"name"`
	IconURL     string       `json:"icon_url"`
	Price       float64      `json:"price"`
	Change24h   float64      `json:"change_24h"`
	Volume24h   float64      `json:"volume_24h"`
	PricePoints []float64    `json:"price_points"`
	ChartSVG    string       `json:"chart_svg"`
	Source      string       `json:"source"`
	Alerts      []PriceAlert `json:"alerts,omitempty"`
}
