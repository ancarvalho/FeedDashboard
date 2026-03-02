package twitch


type TwitchData struct {
	ExcludeGames  string `json:"exclude_games" db:"exclude_games"`
	Limit         int    `json:"limit" db:"limit"`
	CollapseAfter int    `json:"collapse_after" db:"collapse_after"`
	SortBy        string `json:"sort_by" db:"sort_by"`
	Categories []CategoryInfo `json:"categories,omitempty" db:"categories"`
	LastFetchedAt int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError    string    `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type CategoryInfo struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	AvatarUrl    string `json:"avatar_url"`
	ViewersCount int    `json:"viewers_count"`
	IsNew        bool   `json:"is_new"`
	Tags         []struct {
		Name string `json:"name"`
	} `json:"tags"`
}
