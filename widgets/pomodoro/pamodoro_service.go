package pomodoro

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const (
	PomodoroWidgetTypeString = "pomodoro"
)

var PomodoroMeta = models.WidgetServiceMeta{
	TypeString:            PomodoroWidgetTypeString,
	DisplayName:           "Pomodoro Timer",
	Description:           "A timer to break down work into focused intervals.",
	DataType:              reflect.TypeOf(PomodoroData{}),
	ServiceFactory:        func() models.WidgetActor { return &PomodoroService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    1,
	IconName:              "hourglass-empty",
	ScriptPath:            "pomodoro/pomodoro.js",
	StylesheetPath:        "pomodoro/pomodoro.css",
}

func init() { models.RegisterWidgetType(PomodoroMeta) }

type PomodoroService struct {
	app.BaseActor
	Data PomodoroData
}

func (s *PomodoroService) GetMeta() models.WidgetServiceMeta { return PomodoroMeta }

// --- Actor Implementation ---

func (s *PomodoroService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, PomodoroMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(PomodoroData)
	}
	return nil
}

func (s *PomodoroService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(PomodoroData); ok {
			renderData = d
		}
	}
	return PomodoroWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *PomodoroService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	// No-op for pomodoro
	return 0, nil
}

func getInitialData() any {
	return PomodoroData{
		FocusDuration:          25,
		ShortBreakDuration:     5,
		LongBreakDuration:      15,
		SessionsUntilLongBreak: 4,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	var d PomodoroData
	if data, ok := data_any.(PomodoroData); ok {
		d = data
	} else {
		d = getInitialData().(PomodoroData)
	}
	return []models.FormField{
		{Name: "focus_duration", Label: "Focus Time (minutes)", Type: "number", DefaultValue: d.FocusDuration, Min: p(1)},
		{Name: "short_break_duration", Label: "Short Break (minutes)", Type: "number", DefaultValue: d.ShortBreakDuration, Min: p(1)},
		{Name: "long_break_duration", Label: "Long Break (minutes)", Type: "number", DefaultValue: d.LongBreakDuration, Min: p(1)},
		{Name: "sessions_until_long_break", Label: "Sessions for Long Break", Type: "number", DefaultValue: d.SessionsUntilLongBreak, Min: p(1), HelpText: "Number of focus sessions before a long break."},
	}
}
func p(f float64) *float64 { return &f }

var _ models.WidgetActor = (*PomodoroService)(nil)
