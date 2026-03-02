package clock

import (
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/utils"
	"context"
	"reflect"
	"sort"
	"time"

	"github.com/a-h/templ"
)

const (
	ClockWidgetTypeString = "clock"
	DefaultTimezone       = "Local"
	DefaultFormat         = "12h_seconds"
)

var ClockMeta = models.WidgetServiceMeta{
	TypeString:            ClockWidgetTypeString,
	DisplayName:           "Time Hub",
	Description:           "A clock with an integrated timer and persistent alarms.",
	DataType:              reflect.TypeOf(ClockData{}),
	ServiceFactory:        func() models.WidgetActor { return &ClockService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "clock",
	ScriptPath:            "clock/clock.js",
	StylesheetPath:        "clock/clock.css",
}

func init() {
	models.RegisterWidgetType(ClockMeta)
}

type ClockService struct {
	app.BaseActor
	Data ClockData
}

func (s *ClockService) GetMeta() models.WidgetServiceMeta { return ClockMeta }

// --- Actor Implementation ---

func (s *ClockService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ClockMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ClockData)
	}
	return nil
}

func (s *ClockService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(ClockData); ok {
			renderData = d
		}
	}
	return ClockWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *ClockService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func (s *ClockService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	userActionSucceeded := false

	switch payload.Action {
	case "add_alarm":
		timeVal := payload.Params["time"]
		label := payload.Params["label"]
		if timeVal == "" {
			return &models.InteractionResponse{ToastMessage: "Time is required"}, nil
		}
		newAlarm := AlarmItem{
			ID:      utils.NewID(),
			Time:    timeVal,
			Label:   label,
			Enabled: true,
		}
		s.Data.Alarms = append(s.Data.Alarms, newAlarm)
		userActionSucceeded = true

	case "delete_alarm":
		alarmID := payload.Params["alarm_id"]
		if alarmID == "" {
			return &models.InteractionResponse{ToastMessage: "alarm_id is required"}, nil
		}
		var newAlarms []AlarmItem
		for _, a := range s.Data.Alarms {
			if a.ID != alarmID {
				newAlarms = append(newAlarms, a)
			}
		}
		s.Data.Alarms = newAlarms
		userActionSucceeded = true

	case "toggle_alarm":
		alarmID := payload.Params["alarm_id"]
		if alarmID == "" {
			return &models.InteractionResponse{ToastMessage: "alarm_id is required"}, nil
		}
		for i, a := range s.Data.Alarms {
			if a.ID == alarmID {
				s.Data.Alarms[i].Enabled = !s.Data.Alarms[i].Enabled
				break
			}
		}
		userActionSucceeded = true
	}

	if userActionSucceeded {
		sort.Slice(s.Data.Alarms, func(i, j int) bool {
			return s.Data.Alarms[i].Time < s.Data.Alarms[j].Time
		})

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
	}

	return nil, nil
}

func getInitialData() any {
	return ClockData{
		Timezone: DefaultTimezone,
		Format:   DefaultFormat,
		Alarms:   []AlarmItem{},
	}
}

func getConfigurationFields(currentData_any any) []models.FormField {
	var currentCD ClockData
	if cd, ok := currentData_any.(ClockData); ok {
		currentCD = cd
	} else {
		currentCD = getInitialData().(ClockData)
	}

	timezoneOptions := []models.FormFieldOptionsItem{
		{Value: DefaultTimezone, Label: "Browser Local Time"}, {Value: "UTC", Label: "UTC"},
		{Value: "America/New_York", Label: "New York (ET)"}, {Value: "America/Chicago", Label: "Chicago (CT)"},
		{Value: "America/Denver", Label: "Denver (MT)"}, {Value: "America/Los_Angeles", Label: "Los Angeles (PT)"},
		{Value: "Europe/London", Label: "London (GMT/BST)"}, {Value: "Europe/Paris", Label: "Paris (CET/CEST)"},
		{Value: "Asia/Tokyo", Label: "Tokyo (JST)"},
	}

	formatOptions := []models.FormFieldOptionsItem{
		{Value: "12h_seconds", Label: "12-hour with seconds"}, {Value: "12h_no_seconds", Label: "12-hour without seconds"},
		{Value: "24h_seconds", Label: "24-hour with seconds"}, {Value: "24h_no_seconds", Label: "24-hour without seconds"},
	}

	return []models.FormField{
		{
			Name:                    "timezone",
			Label:                   "Timezone",
			Type:                    "select",
			Options:                 timezoneOptions,
			DefaultValue:            currentCD.Timezone,
			ForceRefreshAfterChange: false,
		},
		{
			Name:                    "format",
			Label:                   "Display Format",
			Type:                    "select",
			Options:                 formatOptions,
			DefaultValue:            currentCD.Format,
			ForceRefreshAfterChange: false,
		},
	}
}

var _ models.WidgetActor = (*ClockService)(nil)
