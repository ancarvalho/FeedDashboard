package ossinsight


type OssInsightData struct {
	Period        string       `json:"period" db:"period"`
	Language      string       `json:"language" db:"language"`
	CollapseAfter int          `json:"collapse_after" db:"collapse_after"`
	Limit         int          `json:"limit" db:"limit"`
	Repositories  []Repository `json:"repositories,omitempty" db:"repositories"`
	LastFetchedAt int64        `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError    string       `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type Repository struct {
	RepoID            string `json:"repo_id"`
	RepoName          string `json:"repo_name"`
	PrimaryLanguage   string `json:"primary_language"`
	Description       string `json:"description"`
	Stars             int    `json:"stars"`
	Forks             int    `json:"forks"`
	ContributorLogins string `json:"contributor_logins"`
}
