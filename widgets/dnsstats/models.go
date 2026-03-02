package dnsstats


type DnsStatsData struct {
	Provider       string    `json:"provider" db:"service"` // Mapped to 'service' column
	URL            string    `json:"url" db:"url"`
	Token          string    `json:"token" db:"token"`
	Username       string    `json:"username" db:"username"`
	Password       string    `json:"password" db:"password"`
	HourFormat     string    `json:"hour_format" db:"hour_format"`
	HideGraph      bool      `json:"hide_graph" db:"hide_graph"`
	HideTopDomains bool      `json:"hide_top_domains" db:"hide_top_domains"`

	TimeLabels      []string  `json:"time_labels" db:"time_labels"`
	Stats           *DnsStats `json:"stats,omitempty" db:"stats"`
	LastFetchedAt   int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError      string    `json:"fetch_error,omitempty" db:"fetch_error"`
	piholeSessionID string    `json:"-" db:"-"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type DnsStats struct {
	TotalQueries      int
	BlockedQueries    int
	BlockedPercent    int
	ResponseTime      int
	DomainsBlocked    int
	Series            []DnsStatsSeries
	TopBlockedDomains []DnsStatsBlockedDomain
}

type DnsStatsSeries struct {
	Queries        int
	Blocked        int
	PercentTotal   int
	PercentBlocked int
}

type DnsStatsBlockedDomain struct {
	Domain         string
	PercentBlocked int
}
