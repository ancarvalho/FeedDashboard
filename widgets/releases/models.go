package releases


type ReleasesData struct {
	RepositoriesText string `json:"repositories_text" db:"repositories_text"`
	GithubToken      string `json:"github_token" db:"github_token"`
	GitlabToken      string `json:"gitlab_token" db:"gitlab_token"`
	Limit            int    `json:"limit" db:"limit"`
	CollapseAfter    int    `json:"collapse_after" db:"collapse_after"`
	ShowSourceIcon   bool   `json:"show_source_icon" db:"show_source_icon"`

	Releases   []ReleaseInfo `json:"releases,omitempty" db:"releases"`
	FetchError string        `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type ReleaseInfo struct {
	Source        string    `json:"source"`
	SourceIconURL string    `json:"source_icon_url"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	NotesUrl      string    `json:"notes_url"`
	TimeReleased  int64     `json:"time_released"`
	Downvotes     int       `json:"downvotes"`
}
