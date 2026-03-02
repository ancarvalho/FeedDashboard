package repository


type RepositoryData struct {
	RepositoryIdentifier string `json:"repository_identifier" db:"repository_identifier"`
	GithubToken          string `json:"github_token" db:"github_token"`
	GitlabToken          string `json:"gitlab_token" db:"gitlab_token"`
	PullRequestsLimit    int    `json:"pull_requests_limit" db:"pull_requests_limit"`
	IssuesLimit          int    `json:"issues_limit" db:"issues_limit"`
	CommitsLimit         int    `json:"commits_limit" db:"commits_limit"`
	Source           string   `json:"source,omitempty" db:"source"`
	Path             string   `json:"path,omitempty" db:"path"`
	Stars            int      `json:"stars,omitempty" db:"stars"`
	Forks            int      `json:"forks,omitempty" db:"forks"`
	OpenPullRequests int      `json:"open_pull_requests,omitempty" db:"open_pull_requests"`
	PullRequests     []Ticket `json:"pull_requests,omitempty" db:"pull_requests"`
	OpenIssues       int      `json:"open_issues,omitempty" db:"open_issues"`
	Issues           []Ticket `json:"issues,omitempty" db:"issues"`
	Commits          []Commit `json:"commits,omitempty" db:"commits"`
	FetchError       string   `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt    int64    `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type Ticket struct {
	Number    int    `json:"number"`
	CreatedAt int64  `json:"created_at"`
	Title     string `json:"title"`
}

type Commit struct {
	Sha       string `json:"sha"`
	Author    string `json:"author"`
	CreatedAt int64  `json:"created_at"`
	Message   string `json:"message"`
}
