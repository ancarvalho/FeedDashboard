package cs_matches


type CsMatchesData struct {
	LastFetchedAt int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError    string    `json:"fetch_error,omitempty" db:"fetch_error"`
	Matches       []Match   `json:"matches" db:"matches"`

	// Config
	Type          string `json:"type" db:"type"` // "upcoming" or "recent"
	Limit         int    `json:"limit" db:"limit"`
	Tiers         string `json:"tiers" db:"tiers"`         // e.g. "1,2,3"
	TierType      string `json:"tier_type" db:"tier_type"` // e.g. "onlinestage"
	DisplayLimit  int    `json:"display_limit" db:"display_limit"`
	FavoriteTeams string `json:"favorite_teams" db:"favorite_teams"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type Match struct {
	ID         string    `json:"id"`
	Team1      Team      `json:"team1"`
	Team2      Team      `json:"team2"`
	Status     string    `json:"status"` // "Live", "Upcoming", "Finished"
	Time       int64     `json:"time"`
	Tournament string    `json:"tournament"`
	BestOf     string    `json:"best_of"`
	Streams    []Stream  `json:"streams"`
	IsFavorite bool      `json:"is_favorite"`
}

type Stream struct {
	URL      string `json:"url"`
	Provider string `json:"provider"` // twitch, youtube, kick, etc.
}

type Team struct {
	Name  string `json:"name"`
	Logo  string `json:"logo"`
	Score string `json:"score"`
}
