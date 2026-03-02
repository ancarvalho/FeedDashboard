package twitch

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"reflect"
	"strconv"
	"time"

	"github.com/a-h/templ"
)

const TwitchWidgetTypeString = "twitch"

var TwitchMeta = models.WidgetServiceMeta{
	TypeString:            TwitchWidgetTypeString,
	DisplayName:           "Twitch Categories",
	Description:           "Tracks live channels or top games on Twitch.",
	DataType:              reflect.TypeOf(TwitchData{}),
	ServiceFactory:        func() models.WidgetActor { return &TwitchService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "brand-twitch",
	StylesheetPath:        "twitch/twitch.css",
}

func init() { models.RegisterWidgetType(TwitchMeta) }

type TwitchService struct {
	app.BaseActor
	Data TwitchData
}

func (s *TwitchService) GetMeta() models.WidgetServiceMeta { return TwitchMeta }

func (s *TwitchService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, TwitchMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(TwitchData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *TwitchService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(TwitchData); ok {
			renderData = d
		}
	}
	return TwitchWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *TwitchService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.ExcludeGames = utils.RemoveDuplicateWithLineAggregatedAsString(formData["exclude_games"])
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *TwitchService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *TwitchService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Msg("Fetching new Twitch data")
	var err error
	s.Data.Categories, err = fetchTopGames(ctx, s.Data)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()
	s.SetLastFetchTime(s.Data.LastFetchedAt)
	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return TwitchData{Limit: 10, CollapseAfter: 5, SortBy: "viewers"}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(TwitchData)
	return []models.FormField{
		{Name: "exclude_games", Label: "Exclude Games (one per line)", Type: "textarea", Rows: 4, DefaultValue: d.ExcludeGames, ForceRefreshAfterChange: true},
		{Name: "limit", Label: "Item Limit", Type: "number", DefaultValue: d.Limit},
		{Name: "collapse_after", Label: "Collapse After", Type: "number", DefaultValue: d.CollapseAfter},
	}
}

var _ models.WidgetActor = (*TwitchService)(nil)
