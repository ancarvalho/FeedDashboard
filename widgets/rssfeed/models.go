package rssfeed


type RssFeedItemData struct {
	ChannelName string    `json:"channel_name"`
	ChannelURL  string    `json:"channel_url"`
	Title       string    `json:"title"`
	Link        string    `json:"link"`
	ImageURL    string    `json:"image_url"`
	Categories  []string  `json:"categories"`
	Description string    `json:"description"`
	PublishedAt int64     `json:"published_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type RssData struct {
	FeedURLs          string          `json:"feed_urls" db:"feed_urls"`
	Items             []RssFeedItemData `json:"items" db:"items"`
	Style             string            `json:"style" db:"style"`
	Limit             int               `json:"limit" db:"limit"`
	ShowMoreThreshold int               `json:"show_more_threshold" db:"show_more_threshold"`
	PreserveOrder     bool              `json:"preserve_order" db:"preserve_order"`
	SingleLineTitles  bool              `json:"single_line_titles" db:"single_line_titles"`
	ThumbnailHeight   float64           `json:"thumbnail_height" db:"thumbnail_height"`
	CardHeight        float64           `json:"card_height" db:"card_height"`
	LastFetched       int64             `json:"last_fetched" db:"last_fetched"`
	FetchError        string            `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
