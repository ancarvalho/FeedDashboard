package epicgames


type EpicGamesData struct {
	CurrentGames  []GameInfo `json:"current_games" db:"current_games"`
	UpcomingGames []GameInfo `json:"upcoming_games" db:"upcoming_games"`
	FetchError    string     `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt int64      `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type GameInfo struct {
	Title        string `json:"title"`
	ImageURL     string `json:"image_url"`
	URL          string `json:"url"`
	StartDate    int64  `json:"start_date"`
	EndDate      int64  `json:"end_date"`
	IsFreeNow    bool   `json:"is_free_now"`
	IsComingSoon bool   `json:"is_coming_soon"`
}
