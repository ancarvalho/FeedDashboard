package aircraft

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const AircraftWidgetTypeString = "aircraft"

var AircraftMeta = models.WidgetServiceMeta{
	TypeString:            AircraftWidgetTypeString,
	DisplayName:           "Aircraft Tracker",
	Description:           "Tracks nearby aircraft using OpenSky Network.",
	DataType:              reflect.TypeOf(AircraftData{}),
	ServiceFactory:        func() models.WidgetActor { return &AircraftService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 2 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "plane",
	StylesheetPath:        "aircraft/aircraft.css",
}

func init() {
	models.RegisterWidgetType(AircraftMeta)
}

type AircraftService struct {
	app.BaseActor
	Data AircraftData
}

func (s *AircraftService) GetMeta() models.WidgetServiceMeta {
	return AircraftMeta
}

// --- Actor Implementation ---

func (s *AircraftService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, AircraftMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(AircraftData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetched)
	}
	return nil
}

func (s *AircraftService) Render(ctx context.Context, data_any any, childWidgets []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(AircraftData); ok {
			renderData = d
		}
	}
	return AircraftWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *AircraftService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *AircraftService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Fetching nearby aircraft data")

	latMin, lonMin, latMax, lonMax := calculateBoundingBox(s.Data.CenterLat, s.Data.CenterLon, float64(s.Data.RadiusKM))

	aircraft, err := fetchAircraftData(ctx, latMin, lonMin, latMax, lonMax, s.Data.SortBy)
	if err != nil {
		s.Data.FetchError = err.Error()
		s.Logger.Err(err).Msg("Failed to fetch aircraft")
		// Save error state
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.Aircraft = aircraft
	s.Data.FetchError = ""
	s.Data.LastFetched = time.Now().Unix()
	s.SetLastFetchTime(s.Data.LastFetched)

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return AircraftData{
		CenterLat:     47.3769,
		CenterLon:     8.5417,
		RadiusKM:      150,
		CollapseAfter: 5,
		Units:         "metric",
		SortBy:        "altitude",
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(AircraftData)
	step := 0.0001
	return []models.FormField{
		{Name: "center_lat", Label: "Center Latitude", Type: "number", Required: true, DefaultValue: d.CenterLat, Placeholder: "e.g., 47.3769", ForceRefreshAfterChange: true, Step: &step},
		{Name: "center_lon", Label: "Center Longitude", Type: "number", Required: true, DefaultValue: d.CenterLon, Placeholder: "e.g., 8.5417", ForceRefreshAfterChange: true, Step: &step},
		{Name: "radius_km", Label: "Search Radius (km)", Type: "number", Required: true, DefaultValue: d.RadiusKM, HelpText: "The distance from the center point to search for aircraft.", ForceRefreshAfterChange: true},
		{Name: "collapse_after", Label: "Collapse After", Type: "number", Required: true, DefaultValue: d.CollapseAfter, HelpText: "Number of aircraft to show before collapsing the list. Set to 0 to show all.", ForceRefreshAfterChange: false},
		{Name: "units", Label: "Units", Type: "select", DefaultValue: d.Units, Options: []models.FormFieldOptionsItem{
			{Value: "metric", Label: "Metric (km/h, meters)"},
			{Value: "imperial", Label: "Imperial (mph, feet)"},
		}},
		{Name: "sort_by", Label: "Sort By", Type: "select", DefaultValue: d.SortBy, Options: []models.FormFieldOptionsItem{
			{Value: "altitude", Label: "Altitude (High to Low)"},
			{Value: "velocity", Label: "Speed (Fast to Slow)"},
		}},
	}
}

var _ models.WidgetActor = (*AircraftService)(nil)
