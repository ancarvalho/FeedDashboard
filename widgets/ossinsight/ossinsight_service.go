package ossinsight

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const OssInsightWidgetTypeString = "oss_insight"

var OssInsightMeta = models.WidgetServiceMeta{
	TypeString:            OssInsightWidgetTypeString,
	DisplayName:           "Trending Repositories",
	Description:           "Displays trending repositories from Github by OSS Insight.",
	DataType:              reflect.TypeOf(OssInsightData{}),
	ServiceFactory:        func() models.WidgetActor { return &OssInsightService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 12 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "trending-up",
	StylesheetPath:        "ossinsight/ossinsight.css",
}

func init() {
	models.RegisterWidgetType(OssInsightMeta)
}

type OssInsightService struct {
	app.BaseActor
	Data OssInsightData
}

func (s *OssInsightService) GetMeta() models.WidgetServiceMeta {
	return OssInsightMeta
}

// --- Actor Implementation ---

func (s *OssInsightService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, OssInsightMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(OssInsightData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *OssInsightService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(OssInsightData); ok {
			renderData = d
		}
	}
	return OssInsightWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *OssInsightService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *OssInsightService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Str("period", s.Data.Period).Str("language", s.Data.Language).Msg("Fetching OSS Insight trends")

	repos, err := fetchDataFromApi(ctx, s.Data)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.Repositories = repos
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return OssInsightData{
		Period:        "past_24_hours",
		Limit:         10,
		CollapseAfter: 5,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(OssInsightData)
	return []models.FormField{
		{
			Name: "period", Label: "Time Period", Type: "select", DefaultValue: d.Period,
			Options: []models.FormFieldOptionsItem{
				{Value: "past_24_hours", Label: "Past 24 Hours"},
				{Value: "past_7_days", Label: "Past 7 Days"},
				{Value: "past_28_days", Label: "Past 28 Days"},
			},
		},
		{
			Name: "language", Label: "Language (Optional)", Type: "text", DefaultValue: d.Language,
			Placeholder: "e.g., go, rust, python",
		},
		{
			Name: "limit", Label: "Number of Repositories", Type: "number", DefaultValue: d.Limit,
			Min: p(1), Max: p(50),
		},
		{Name: "collapse_after", Label: "Collapse After # Repos", Type: "number", DefaultValue: d.CollapseAfter, HelpText: "Shows a 'More' button after this many posts. Set to 0 to disable."},
	}
}

func p(f float64) *float64 { return &f }

var _ models.WidgetActor = (*OssInsightService)(nil)
