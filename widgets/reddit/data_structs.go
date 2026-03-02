package reddit


type RedditData struct {
	Subreddit      string     `json:"subreddit" db:"subreddit"`
	SortBy         string     `json:"sort_by" db:"sort_by"`
	TopPeriod      string     `json:"top_period" db:"top_period"`
	Limit          int        `json:"limit" db:"limit"`
	ShowThumbnails bool       `json:"show_thumbnails" db:"show_thumbnails"`
	CollapseAfter  int        `json:"collapse_after" db:"collapse_after"`
	Posts          []PostInfo `json:"posts,omitempty" db:"posts"`

	LastFetchedAt int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError    string    `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type PostInfo struct {
	Title           string    `json:"title"`
	DiscussionUrl   string    `json:"discussion_url"`
	TargetUrl       string    `json:"target_url"`
	TargetUrlDomain string    `json:"target_url_domain"`
	ThumbnailUrl    string    `json:"thumbnail_url"`
	Score           int       `json:"score"`
	TimePosted      int64     `json:"time_posted"`
}
