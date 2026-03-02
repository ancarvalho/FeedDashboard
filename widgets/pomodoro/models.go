package pomodoro

type PomodoroData struct {
	FocusDuration          int `json:"focus_duration" db:"focus_duration"`
	ShortBreakDuration     int `json:"short_break_duration" db:"short_break_duration"`
	LongBreakDuration      int `json:"long_break_duration" db:"long_break_duration"`
	SessionsUntilLongBreak int `json:"sessions_until_long_break" db:"sessions_until_long_break"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}
