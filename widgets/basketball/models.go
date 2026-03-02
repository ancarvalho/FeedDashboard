package basketball


type BasketballData struct {
	LeagueIDs       string    `json:"league_ids" db:"league_ids"`
	FavoriteTeams   string    `json:"favorite_teams" db:"favorite_teams"`
	CurrentDate     string    `json:"current_date" db:"current_date"`
	CollapseAfter   int       `json:"collapse_after" db:"collapse_after"`
	IsLiveMode      bool      `json:"is_live_mode" db:"is_live_mode"`
	LastFetchedDate string   `json:"last_fetched_date" db:"last_fetched_date"`
	MatchesByLeague []League `json:"matches_by_league,omitempty" db:"matches_by_league"`
	LastFetchedAt   int64    `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError      string   `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64    `json:"last_updated_time" db:"last_updated_time"`
}

type League struct {
	Name    string  `json:"name"`
	LogoURL string  `json:"logo_url"`
	Matches []Match `json:"matches"`
}

type Match struct {
	ID         string           `json:"id"`
	Date       int64            `json:"date"`
	Status     Status           `json:"status"`
	Venue      string           `json:"venue"`
	HomeTeam   Team             `json:"home_team"`
	AwayTeam   Team             `json:"away_team"`
	Commentary []CommentaryItem `json:"commentary,omitempty"`
	Odds       string           `json:"odds,omitempty"`
	IsFavorite bool             `json:"is_favorite"`
}

type CommentaryItem struct {
	Text  string `json:"text"`
	Clock string `json:"clock"`
}

type Team struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Location   string   `json:"location"`
	Abbrev     string   `json:"abbrev"`
	Logo       string   `json:"logo"`
	Score      string   `json:"score"`
	IsWinner   bool     `json:"is_winner"`
	Linescores []string `json:"linescores,omitempty"`
	Stats      []Stat   `json:"stats,omitempty"`
}

type Stat struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Status struct {
	State        string `json:"state"`
	DisplayClock string `json:"display_clock"`
	Period       int    `json:"period"`
	ShortDetail  string `json:"short_detail"`
	Completed    bool   `json:"completed"`
}
