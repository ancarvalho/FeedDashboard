package speedtest


type TestResult struct {
	Timestamp int64   `json:"timestamp"`
	Download  float64 `json:"download"`
	Upload    float64 `json:"upload"`
	Ping      int     `json:"ping"`
}

type SpeedTestData struct {
	History       []TestResult `json:"history" db:"history"`
	FetchError    string       `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt int64        `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
