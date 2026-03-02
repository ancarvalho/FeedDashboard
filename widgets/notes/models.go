package notes


type NoteItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	UpdatedAt int64  `json:"updated_at"`
}
type NotesData struct {
	Title        string     `json:"title" db:"title"`
	Notes        []NoteItem `json:"notes" db:"notes"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
