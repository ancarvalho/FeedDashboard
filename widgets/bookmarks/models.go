package bookmarks

type BookmarkItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	FaviconURL string `json:"favicon_url"`
}
type BookmarksData struct {
	Title string         `json:"title" db:"title"`
	Items []BookmarkItem `json:"items" db:"items"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
