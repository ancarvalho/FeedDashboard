package search

type SearchBang struct {
	Shortcut string `json:"shortcut"`
	Title    string `json:"title"`
	URL      string `json:"url"`
}

type SearchData struct {
	SearchEngine string       `json:"search_engine" db:"search_engine"`
	Placeholder  string       `json:"placeholder" db:"placeholder"`
	Bangs        []SearchBang `json:"bangs" db:"bangs"`
	BangsCSV     string       `json:"bangs_csv" db:"bangs_csv"`
	NewTab       bool         `json:"new_tab" db:"new_tab"`
	Autofocus    bool         `json:"autofocus" db:"autofocus"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
