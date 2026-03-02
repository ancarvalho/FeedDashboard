package gasprice

import (
	"context"
	"errors"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const GasPriceWidgetTypeString = "gas_price"

var GasPriceMeta = models.WidgetServiceMeta{
	TypeString:            GasPriceWidgetTypeString,
	DisplayName:           "Gas Prices",
	Description:           "Displays current network gas fees for various blockchains.",
	DataType:              reflect.TypeOf(GasPriceData{}),
	ServiceFactory:        func() models.WidgetActor { return &GasPriceService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 5 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "gas-station",
	StylesheetPath:        "gasprice/gasprice.css",
}

func init() {
	models.RegisterWidgetType(GasPriceMeta)
}

type GasPriceService struct {
	app.BaseActor
	Data GasPriceData
}

func (s *GasPriceService) GetMeta() models.WidgetServiceMeta { return GasPriceMeta }

// --- Actor Implementation ---

func (s *GasPriceService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, GasPriceMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(GasPriceData)
	}
	return nil
}

func (s *GasPriceService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(GasPriceData); ok {
			renderData = d
		}
	}
	return GasPriceWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *GasPriceService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *GasPriceService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Fetching gas prices")

	networks := strings.Split(s.Data.NetworksCSV, ",")
	if len(networks) == 0 {
		s.Data.FetchError = "No networks configured"
		return 0, errors.New("no networks configured")
	}

	prices, err := fetchAllGasPrices(ctx, networks)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.Prices = prices
	s.Data.FetchError = ""

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return GasPriceData{
		NetworksCSV: "ethereum,solana,bitcoin",
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(GasPriceData)
	return []models.FormField{
		{
			Name:                    "networks_csv",
			Label:                   "Blockchains to Display",
			Type:                    "textarea",
			DefaultValue:            d.NetworksCSV,
			Required:                true,
			HelpText:                "Comma-separated list. Supported: ethereum, solana, bitcoin.",
			ForceRefreshAfterChange: true,
		},
	}
}

var _ models.WidgetActor = (*GasPriceService)(nil)
