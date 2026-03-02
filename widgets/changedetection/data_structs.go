package changedetection


type ChangeDetectionData struct {
	InstanceURL   string                 `json:"instance_url" db:"instance_url"`
	Token         string                 `json:"token" db:"token"`
	WatchUUIDs    string                 `json:"watch_uuids" db:"watch_uuids"`
	Limit         int                    `json:"limit" db:"limit"`
	CollapseAfter int                    `json:"collapse_after" db:"collapse_after"`
	Watches       []ChangeDetectionWatch `json:"watches,omitempty" db:"watches"`
	FetchError    string                 `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt int64                  `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type ChangeDetectionWatch struct {
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	LastChanged  int64     `json:"last_changed"`
}
