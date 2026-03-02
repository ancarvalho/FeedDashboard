package weather

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const (
	WeatherWidgetTypeString = "weather"
)

var WeatherMeta = models.WidgetServiceMeta{
	TypeString:            WeatherWidgetTypeString,
	DisplayName:           "Weather",
	Description:           "Shows the current and upcoming weather for a location.",
	DataType:              reflect.TypeOf(WeatherData{}),
	ServiceFactory:        func() models.WidgetActor { return &WeatherService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         func() any { return getInitialData() },
	DefaultUpdateInterval: 2 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "cloud",
	StylesheetPath:        fmt.Sprintf("%s/weather.css", "weather"),
	IsLayout:              false,
}

func init() {
	models.RegisterWidgetType(WeatherMeta)
}

type WeatherService struct {
	app.BaseActor
	Data WeatherData
}

func (s *WeatherService) GetMeta() models.WidgetServiceMeta {
	return WeatherMeta
}

// --- Actor Implementation ---

func (s *WeatherService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, WeatherMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData()
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *WeatherService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(WeatherData); ok {
			renderData = d
		}
	}
	return WeatherWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *WeatherService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *WeatherService) refresh(ctx context.Context) (time.Duration, error) {
	if s.Data.Timezone == "" {
		s.Logger.Warn().Str("widget_id", s.Config.ID).Msg("Weather widget has no timezone, attempting to re-geocode")
		place, err := fetchOpenMeteoPlaceFromName(ctx, s.Data.Location)
		if err != nil {
			s.Data.FetchError = "Location data is missing, please re-save widget settings."
			s.PushError(err) // Should I push error update?
			// Save error state
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			return 0, err
		} else {
			s.Data.Latitude = place.Latitude
			s.Data.Longitude = place.Longitude
			s.Data.Timezone = place.Timezone
		}
	}

	loc, err := time.LoadLocation(s.Data.Timezone)
	if err != nil {
		s.Data.FetchError = fmt.Sprintf("invalid timezone: %s", s.Data.Timezone)
	} else {
		placeFromDB := &PlaceInfo{
			Timezone:  s.Data.Timezone,
			Latitude:  s.Data.Latitude,
			Longitude: s.Data.Longitude,
			location:  loc,
		}

		weather, err := fetchWeatherForOpenMeteoPlace(ctx, placeFromDB, s.Data.Units)
		if err != nil {
			s.Data.FetchError = err.Error()
		} else {
			geoPlace, _ := fetchOpenMeteoPlaceFromName(ctx, s.Data.Location)
			if geoPlace != nil {
				s.Data.Place = geoPlace
			}
			s.Data.Weather = weather
			s.Data.FetchError = ""
		}
	}

	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getConfigurationFields(data_any any) []models.FormField {
	data, _ := data_any.(WeatherData)
	if data.Units == "" {
		data.Units = "metric"
	}
	if data.HourFormat == "" {
		data.HourFormat = "12h"
	}

	return []models.FormField{
		{Name: "location", Label: "Location", Type: "text", Required: true, DefaultValue: data.Location, Placeholder: "e.g., London, UK", ForceRefreshAfterChange: true},
		{Name: "units", Label: "Units", Type: "select", DefaultValue: data.Units, Options: []models.FormFieldOptionsItem{
			{Value: "metric", Label: "Celsius"}, {Value: "imperial", Label: "Fahrenheit"},
		}},
		{Name: "hour_format", Label: "Hour Format", Type: "select", DefaultValue: data.HourFormat, Options: []models.FormFieldOptionsItem{
			{Value: "12h", Label: "12-hour"}, {Value: "24h", Label: "24-hour"},
		}},
		{Name: "show_area_name", Label: "Show State/Province", Type: "checkbox", DefaultValue: data.ShowAreaName},
		{Name: "hide_location", Label: "Hide Location Name", Type: "checkbox", DefaultValue: data.HideLocation},
	}
}

func getInitialData() WeatherData {
	return WeatherData{Location: "London", Units: "metric", HourFormat: "12h"}
}

var _ models.WidgetActor = (*WeatherService)(nil)
