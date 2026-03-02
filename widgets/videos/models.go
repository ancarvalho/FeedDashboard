package videos


type VideosData struct {
	Style             string               `json:"style" db:"style"`
	ChannelsCSV       string               `json:"channels_csv" db:"channels_csv"`
	PlaylistsCSV      string               `json:"playlists_csv" db:"playlists_csv"`
	TrackedChannels   map[string]int64     `json:"tracked_channels" db:"tracked_channels"`
	Limit             int                  `json:"limit" db:"limit"`
	CollapseAfter     int                  `json:"collapse_after" db:"collapse_after"`
	CollapseAfterRows int                  `json:"collapse_after_rows" db:"collapse_after_rows"`
	IncludeShorts     bool                 `json:"include_shorts" db:"include_shorts"`
	Videos            []VideoInfo          `json:"videos,omitempty" db:"videos"`
	FetchError        string               `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type VideoInfo struct {
	ThumbnailUrl string
	Title        string
	Url          string
	Author       string
	AuthorUrl    string
	TimePosted   int64
	IsTracked    bool
}
