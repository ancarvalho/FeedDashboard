package serverstats

type ServerStatsData struct {
	ServersText     string       `json:"servers_text" db:"servers_text"`
	Results         []ServerInfo `json:"results,omitempty"`
	FetchError      string       `json:"fetch_error,omitempty"`
	LastFetchedAt   int64        `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64        `json:"last_updated_time" db:"last_updated_time"`
}

type ServerConfig struct {
	Name              string
	Type              string
	URL               string
	Token             string
	TimeoutSeconds    int
	HideSwap          bool
	SystemInfoRequest *SystemInfoRequest
}

type ServerInfo struct {
	Name        string
	HideSwap    bool
	IsReachable bool
	Info        *SystemInfo
}
