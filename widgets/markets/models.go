package markets


type MarketsData struct {
	SymbolsCSV      string       `json:"symbols_csv" db:"symbols_csv"`
	SortBy          string       `json:"sort_by" db:"sort_by"`
	ChartDataPoints int          `json:"chart_data_points" db:"chart_data_points"`
	CollapseAfter   int          `json:"collapse_after" db:"collapse_after"`
	Markets         []MarketInfo `json:"markets,omitempty" db:"markets"`
	LastFetchedAt   int64        `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError      string       `json:"fetch_error,omitempty" db:"fetch_error"`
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

type MarketInfo struct {
	Symbol         string       `json:"symbol"`
	Name           string       `json:"name"`
	Currency       string       `json:"currency"`
	Price          float64      `json:"price"`
	PriceHint      int          `json:"price_hint"`
	PercentChange  float64      `json:"percent_change"`
	SvgChartPoints string       `json:"svg_chart_points"`
	ChartLink      string       `json:"chart_link"`
	SymbolLink     string       `json:"symbol_link"`
	Alerts         []PriceAlert `json:"alerts,omitempty"`
}
