package docker


type DockerData struct {
	SockPath             string          `json:"sock_path" db:"sock_path"`
	HideByDefault        bool            `json:"hide_by_default" db:"hide_by_default"`
	RunningOnly          bool            `json:"running_only" db:"running_only"`
	FormatContainerNames bool            `json:"format_container_names" db:"format_container_names"`
	Containers           []ContainerInfo `json:"containers,omitempty" db:"containers"`
	FetchError           string          `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt        int64           `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type ContainerInfo struct {
	Name        string
	URL         string
	SameTab     bool
	Image       string
	State       string
	StateText   string
	StateIcon   string
	Description string
	IconURL     string
	IconInvert  bool
	Children    []ContainerInfo
}
