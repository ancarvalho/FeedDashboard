package dnsstats

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const DnsStatsWidgetTypeString = "dns_stats"

var DnsStatsMeta = models.WidgetServiceMeta{
	TypeString:            DnsStatsWidgetTypeString,
	DisplayName:           "DNS Stats",
	Description:           "Displays DNS query statistics from AdGuard Home or Pi-hole.",
	DataType:              reflect.TypeOf(DnsStatsData{}),
	ServiceFactory:        func() models.WidgetActor { return &DnsStatsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 5 * time.Minute,
	DefaultGridColSpan:    2,
	IconName:              "world-www",
	StylesheetPath:        "dnsstats/dnsstats.css",
}

func init() {
	models.RegisterWidgetType(DnsStatsMeta)
}

type DnsStatsService struct {
	app.BaseActor
	Data DnsStatsData
}

func (s *DnsStatsService) GetMeta() models.WidgetServiceMeta { return DnsStatsMeta }

// --- Actor Implementation ---

func (s *DnsStatsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, DnsStatsMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(DnsStatsData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *DnsStatsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(DnsStatsData); ok {
			renderData = d
		}
	}
	return DnsStatsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *DnsStatsService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *DnsStatsService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Fetching DNS stats")

	stats, err := fetchDnsStats(ctx, s.Data.Provider, s.Data.URL, s.Data.Username, s.Data.Password)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.Stats = stats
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
	return DnsStatsData{
		Provider: "adguard",
		URL:      "http://localhost:80",
		Username: "admin", // Default username
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(DnsStatsData)
	return []models.FormField{
		{
			Name:         "provider",
			Label:        "Provider",
			Type:         "select",
			DefaultValue: d.Provider,
			Options: []models.FormFieldOptionsItem{
				{Value: "adguard", Label: "AdGuard Home"},
				{Value: "pihole", Label: "Pi-hole"},
			},
		},
		{Name: "url", Label: "URL", Type: "url", Required: true, DefaultValue: d.URL, Placeholder: "http://192.168.1.100"},
		{Name: "username", Label: "Username", Type: "text", DefaultValue: d.Username, HelpText: "Username for AdGuard Home."},
		{Name: "password", Label: "Password / API Token", Type: "password", DefaultValue: d.Password},
	}
}

var _ models.WidgetActor = (*DnsStatsService)(nil)
