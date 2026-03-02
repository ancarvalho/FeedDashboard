package monitor

import "time"

type MonitorData struct {
	Style           string       `json:"style" db:"style"`
	ShowFailingOnly bool         `json:"show_failing_only" db:"show_failing_only"`
	Sites           []Site       `json:"sites_data" db:"sites"`
	SitesText       string       `json:"sites" db:"sites_text"`
	Statuses        []SiteStatus `json:"statuses,omitempty" db:"statuses"`
	HasFailing      bool         `json:"has_failing,omitempty" db:"has_failing"`
	FetchError      string       `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt   int64        `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type Site struct {
	Title          string `json:"title"`
	URL            string `json:"url"`
	CheckURL       string `json:"check_url,omitempty"`
	ErrorURL       string `json:"error_url,omitempty"`
	IconName       string `json:"icon_name,omitempty"`
	AllowInsecure  bool   `json:"allow_insecure,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
	BasicAuthUser  string `json:"basic_auth_user,omitempty"`
	BasicAuthPass  string `json:"basic_auth_pass,omitempty"`
	AltStatusCodes []int  `json:"alt_status_codes,omitempty"`
}

type SiteStatus struct {
	ConfigIndex  int
	FinalURL     string
	StatusCode   int           `json:"status_code"`
	StatusText   string        `json:"status_text"`
	StatusStyle  string        `json:"status_style"`
	TimedOut     bool          `json:"timed_out"`
	ResponseTime time.Duration `json:"response_time"`
	Error        string        `json:"error"`
}
