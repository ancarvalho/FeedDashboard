package zonelayout

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"time"

	"github.com/a-h/templ"
)

const ZoneLayoutWidgetTypeString = "zone_layout"

var ZoneLayoutMeta = models.WidgetServiceMeta{
	TypeString:         ZoneLayoutWidgetTypeString,
	DisplayName:        "Zone Layout",
	Description:        "A vertical column that can contain other widgets.",
	IconName:           "device-ipad-horizontal",
	DataType:           nil,
	ServiceFactory:     func() models.WidgetActor { return &ZoneLayoutService{} },
	ConfigFieldsFn:     func(any) []models.FormField { return nil },
	InitialDataFn:      func() any { return nil },
	DefaultGridColSpan: 1,
	IsLayout:           true,
	StylesheetPath:     "zonelayout/zone.css",
}

func init() {
	models.RegisterWidgetType(ZoneLayoutMeta)
}

type ZoneLayoutService struct {
	app.BaseActor
}

func (s *ZoneLayoutService) GetMeta() models.WidgetServiceMeta {
	return ZoneLayoutMeta
}

// --- Actor Implementation ---

func (s *ZoneLayoutService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ZoneLayoutMeta, store, notifier)

	return nil
}

func (s *ZoneLayoutService) Render(ctx context.Context, data_any any, childWidgets []templ.Component) (templ.Component, error) {
	return ZoneLayoutWidgetTemplate(s.Config.ID, s.Config.GridColumnSpan, childWidgets), nil
}

func (s *ZoneLayoutService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

var _ models.WidgetActor = (*ZoneLayoutService)(nil)
