package epicgames

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const EpicGamesWidgetTypeString = "epic_games"

var EpicGamesMeta = models.WidgetServiceMeta{
	TypeString:            EpicGamesWidgetTypeString,
	DisplayName:           "Epic Games Free Games",
	Description:           "Shows the current and upcoming free games on the Epic Games Store.",
	DataType:              reflect.TypeOf(EpicGamesData{}),
	ServiceFactory:        func() models.WidgetActor { return &EpicGamesService{} },
	ConfigFieldsFn:        func(any) []models.FormField { return nil },
	InitialDataFn:         func() any { return EpicGamesData{} },
	DefaultUpdateInterval: 24 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "gift",
	StylesheetPath:        "epicgames/epicgames.css",
}

func init() {
	models.RegisterWidgetType(EpicGamesMeta)
}

type EpicGamesService struct {
	app.BaseActor
	Data EpicGamesData
}

func (s *EpicGamesService) GetMeta() models.WidgetServiceMeta { return EpicGamesMeta }

// --- Actor Implementation ---

func (s *EpicGamesService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, EpicGamesMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData()
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *EpicGamesService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(EpicGamesData); ok {
			renderData = d
		}
	}
	return EpicGamesWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *EpicGamesService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *EpicGamesService) refresh(ctx context.Context) (time.Duration, error) {
	newData, err := fetchFreeGames(ctx)
	if err != nil {
		s.Logger.Err(err).Msg("Failed to fetch Epic Games free games")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data = newData

	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() EpicGamesData {
	return EpicGamesData{}
}

var _ models.WidgetActor = (*EpicGamesService)(nil)
