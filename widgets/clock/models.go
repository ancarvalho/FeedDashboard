package clock

type AlarmItem struct {
	ID      string `json:"id" db:"id"`
	Time    string `json:"time" db:"time"`
	Label   string `json:"label" db:"label"`
	Enabled bool   `json:"enabled" db:"enabled"`
}

type ClockData struct {
	Timezone string      `json:"timezone" db:"timezone"`
	Format   string      `json:"format" db:"format"`
	Alarms   []AlarmItem `json:"alarms" db:"alarms"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
