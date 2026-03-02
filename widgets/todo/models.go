package todo

type ToDoItem struct {
	ID        string `json:"id"`
	Task      string `json:"task"`
	Completed bool   `json:"completed"`
}
type ToDoData struct {
	Title string     `json:"title" db:"title"`
	Items []ToDoItem `json:"items" db:"items"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
