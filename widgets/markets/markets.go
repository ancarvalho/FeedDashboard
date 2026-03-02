package markets

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const (
	MarketsWidgetTypeString = "markets"
)

var MarketsMeta = models.WidgetServiceMeta{
	TypeString:            MarketsWidgetTypeString,
	DisplayName:           "Markets",
	Description:           "Tracks stocks, currencies, and indices from Yahoo Finance.",
	DataType:              reflect.TypeOf(MarketsData{}),
	ServiceFactory:        func() models.WidgetActor { return &MarketsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         func() any { return getInitialData() },
	DefaultUpdateInterval: 1 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "chart-line",
	StylesheetPath:        "markets/markets.css",
}

func init() {
	models.RegisterWidgetType(MarketsMeta)
}

type MarketsService struct {
	app.BaseActor
	Data MarketsData
}

func (s *MarketsService) GetMeta() models.WidgetServiceMeta { return MarketsMeta }

func (s *MarketsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, MarketsMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData()
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *MarketsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(MarketsData); ok {
			renderData = d
		}
	}
	return MarketsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *MarketsService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *MarketsService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	s.Logger.Debug().Str("action", payload.Action).Interface("params", payload.Params).Msg("Processing interaction")

	switch payload.Action {
	case "show_track_modal":
		symbol := payload.Params["symbol"]
		var foundMarket *MarketInfo
		for _, m := range s.Data.Markets {
			if m.Symbol == symbol {
				foundMarket = &m
				break
			}
		}
		if foundMarket == nil {
			return nil, fmt.Errorf("market symbol not found: %s", symbol)
		}

		comp := PriceTrackingModal(s.Config.ID, *foundMarket)
		return &models.InteractionResponse{
			Component:  comp,
			Event:      "openModal",
			ModalTitle: fmt.Sprintf("Track %s", foundMarket.Symbol),
		}, nil

	case "add_alert":
		symbol := payload.Params["symbol"]
		alertType := payload.Params["type"]
		frequency := payload.Params["frequency"]
		targetPrice, _ := strconv.ParseFloat(payload.Params["target_price"], 64)

		if targetPrice <= 0 {
			return nil, fmt.Errorf("invalid target price")
		}

		for i, m := range s.Data.Markets {
			if m.Symbol == symbol {
				newAlert := PriceAlert{
					ID:          utils.NewID(),
					Type:        alertType,
					TargetPrice: targetPrice,
					CreatedAt:   time.Now().Unix(),
					Frequency:   frequency,
				}
				s.Data.Markets[i].Alerts = append(s.Data.Markets[i].Alerts, newAlert)

				if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
					return nil, err
				}
				// Push update to the widget on the page to update indicators
				mainComp, _ := s.Render(ctx, nil, nil)
				s.PushUpdate(mainComp)

				// Re-render modal to show new alert
				comp := PriceTrackingModal(s.Config.ID, s.Data.Markets[i])
				return &models.InteractionResponse{
					Component:    comp,
					ToastMessage: "Alert added successfully!",
				}, nil
			}
		}
		return nil, fmt.Errorf("market not found")

	case "remove_alert":
		symbol := payload.Params["symbol"]
		alertID := payload.Params["alert_id"]

		for i, m := range s.Data.Markets {
			if m.Symbol == symbol {
				var newAlerts []PriceAlert
				for _, a := range m.Alerts {
					if a.ID != alertID {
						newAlerts = append(newAlerts, a)
					}
				}
				s.Data.Markets[i].Alerts = newAlerts

				if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
					return nil, err
				}

				// Push update to the widget on the page to update indicators
				mainComp, _ := s.Render(ctx, nil, nil)
				s.PushUpdate(mainComp)

				// Re-render modal
				comp := PriceTrackingModal(s.Config.ID, s.Data.Markets[i])
				return &models.InteractionResponse{
					Component:    comp,
					ToastMessage: "Alert removed.",
				}, nil
			}
		}
		return nil, fmt.Errorf("market not found")
	}

	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func (s *MarketsService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.SymbolsCSV = utils.RemoveDuplicateWithLineAggregatedAsString(formData["symbols_csv"])
	s.Data.SortBy = formData["sort_by"]
	if v, err := strconv.Atoi(formData["chart_data_points"]); err == nil {
		s.Data.ChartDataPoints = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *MarketsService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Fetching markets data")
	symbols := strings.Split(s.Data.SymbolsCSV, "\n")
	for i, sym := range symbols {
		symbols[i] = strings.TrimSpace(sym)
	}

	oldMarketsMap := make(map[string]MarketInfo)
	for _, m := range s.Data.Markets {
		oldMarketsMap[m.Symbol] = m
	}

	markets, err := fetchMarketsDataFromYahoo(ctx, symbols, s.Data.ChartDataPoints)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	for i, m := range markets {
		if old, ok := oldMarketsMap[m.Symbol]; ok {
			m.Alerts = old.Alerts // Preserve alerts

			// Check Alerts
			var activeAlerts []PriceAlert
			alertsChanged := false
			nowMs := time.Now().Unix()

			for _, alert := range m.Alerts {
				triggered := false
				if alert.Type == "above" && m.Price >= alert.TargetPrice {
					triggered = true
				} else if alert.Type == "below" && m.Price <= alert.TargetPrice {
					triggered = true
				}

				canNotify := triggered
				if canNotify && alert.LastTriggered > 0 {
					last := time.Unix(alert.LastTriggered, 0)
					switch alert.Frequency {
					case "daily":
						canNotify = time.Since(last) >= 24*time.Hour
					case "weekly":
						canNotify = time.Since(last) >= 7*24*time.Hour
					case "monthly":
						canNotify = time.Since(last) >= 30*24*time.Hour
					case "once":
						canNotify = false
					default:
						canNotify = time.Since(last) > 1*time.Hour
					}
				}

				if canNotify {
					notifyID := alert.ID
					if alert.Frequency != "once" {
						now := time.Now()
						bucket := now.Unix()
						switch alert.Frequency {
						case "daily":
							bucket = now.Truncate(24 * time.Hour).Unix()
						case "weekly":
							bucket = now.Truncate(7 * time.Hour * 24).Unix()
						case "monthly":
							bucket = now.Truncate(30 * time.Hour * 24).Unix()
						}
						notifyID = fmt.Sprintf("%s-%d", alert.ID, bucket)
					}

					s.Notify(models.Notification{
						ID:      notifyID,
						Title:   fmt.Sprintf("Market Alert: %s", m.Symbol),
						Message: fmt.Sprintf("%s is now %s%v (Target: %s %v)", m.Symbol, m.Currency, m.Price, alert.Type, alert.TargetPrice),
						Type:    "info",
					})
					alert.LastTriggered = nowMs

					if alert.Frequency == "once" {
						alertsChanged = true
						continue
					}
					alertsChanged = true
				}
				activeAlerts = append(activeAlerts, alert)
			}
			m.Alerts = activeAlerts
			if alertsChanged {
				_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			}
		}
		markets[i] = m
	}

	switch s.Data.SortBy {
	case "change":
		sort.Slice(markets, func(i, j int) bool { return markets[i].PercentChange > markets[j].PercentChange })
	case "absolute-change":
		sort.Slice(markets, func(i, j int) bool { return math.Abs(markets[i].PercentChange) > math.Abs(markets[j].PercentChange) })
	}
	s.Data.Markets = markets
	s.Data.LastFetchedAt = time.Now().Unix()
	s.Data.FetchError = ""
	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getConfigurationFields(data_any any) []models.FormField {
	data, _ := data_any.(MarketsData)
	return []models.FormField{
		{Name: "symbols_csv", Label: "Symbols (one per line)", Type: "textarea", Rows: 4, Required: true, DefaultValue: data.SymbolsCSV, Placeholder: "AAPL\nGOOG"},
		{Name: "sort_by", Label: "Sort By", Type: "select", DefaultValue: data.SortBy, Options: []models.FormFieldOptionsItem{{Value: "default", Label: "Default"}, {Value: "change", Label: "Change"}, {Value: "absolute-change", Label: "Abs Change"}}},
		{Name: "chart_data_points", Label: "Chart data Points", Type: "number", DefaultValue: data.ChartDataPoints},
		{Name: "collapse_after", Label: "Collapse After", Type: "number", DefaultValue: data.CollapseAfter},
	}
}
func getInitialData() MarketsData {
	return MarketsData{SymbolsCSV: "AAPL\nGOOG\nBTC-USD\n^GSPC\nEURUSD=X", SortBy: "default", ChartDataPoints: 21, CollapseAfter: 5}
}

var _ models.WidgetActor = (*MarketsService)(nil)
