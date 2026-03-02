package streams


type StreamsData struct {
	ChannelsInput   string               `json:"channels_input" db:"channels_input"`
	TrackedChannels map[string]int64     `json:"tracked_channels" db:"tracked_channels"` // Key is group identifier (e.g. "twitch:lirik;kick:lirik")
	Limit           int                  `json:"limit" db:"limit"`
	CollapseAfter   int                  `json:"collapse_after" db:"collapse_after"`
	SortBy          string               `json:"sort_by" db:"sort_by"`
	Channels        []StreamerGroup      `json:"channels,omitempty" db:"channels"`
	FetchError      string               `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt   int64                `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type StreamerGroup struct {
	ID        string        `json:"id"` // Unique ID for the group (e.g., joined handles)
	Name      string        `json:"name"`
	AvatarUrl string        `json:"avatar_url"`
	IsLive    bool          `json:"is_live"`
	IsTracked bool          `json:"is_tracked"`
	Channels  []ChannelInfo `json:"channels"`

	// Aggregated metadata (prioritized)
	ProfileUrl         string    `json:"profile_url"`
	StreamUrl          string    `json:"stream_url"`
	StreamTitle        string    `json:"stream_title"`
	StreamThumbnailUrl string    `json:"stream_thumbnail_url"`
	Category           string    `json:"category"`
	CategorySlug       string    `json:"category_slug"`
	ViewersCount       int       `json:"viewers_count"`
	LiveSince          int64     `json:"live_since"`
}

type ChannelInfo struct {
	Platform           string    `json:"platform"`
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	ProfileUrl         string    `json:"profile_url"`
	AvatarUrl          string    `json:"avatar_url"`
	IsLive             bool      `json:"is_live"`
	StreamID           string    `json:"stream_id"`
	StreamTitle        string    `json:"stream_title"`
	StreamThumbnailUrl string    `json:"stream_thumbnail_url"`
	Category           string    `json:"category"`
	CategorySlug       string    `json:"category_slug"`
	ViewersCount       int       `json:"viewers_count"`
	LiveSince          int64     `json:"live_since"`
	IsTracked          bool      `json:"is_tracked"`
}
