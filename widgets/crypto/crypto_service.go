package crypto

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const CryptoWidgetTypeString = "crypto"
const maxPricePointsDefault = 30

var CryptoMeta = models.WidgetServiceMeta{
	TypeString:            CryptoWidgetTypeString,
	DisplayName:           "Crypto Tracker",
	Description:           "Monitors cryptocurrency prices from major exchanges.",
	DataType:              reflect.TypeOf(CryptoData{}),
	ServiceFactory:        func() models.WidgetActor { return &CryptoService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 5 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "currency-bitcoin",
	StylesheetPath:        "crypto/crypto.css",
}

func init() {
	models.RegisterWidgetType(CryptoMeta)
}

type CryptoService struct {
	app.BaseActor
	Data CryptoData
}

func (s *CryptoService) GetMeta() models.WidgetServiceMeta { return CryptoMeta }

// --- Actor Implementation ---

func (s *CryptoService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, CryptoMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(CryptoData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *CryptoService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(CryptoData); ok {
			renderData = d
		}
	}
	return CryptoWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *CryptoService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.SymbolsText = utils.RemoveDuplicateWithLineAggregatedAsString(formData["symbols_text"])
	s.Data.SortBy = formData["sort_by"]
	if v, err := strconv.Atoi(formData["max_price_points"]); err == nil {
		s.Data.MaxPricePoints = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *CryptoService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *CryptoService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	s.Logger.Debug().Str("action", payload.Action).Interface("params", payload.Params).Msg("Processing interaction")

	switch payload.Action {
	case "show_track_modal":
		symbol := payload.Params["symbol"]
		var foundCoin *CryptoInfo
		for _, coin := range s.Data.Coins {
			if coin.Symbol == symbol {
				foundCoin = &coin
				break
			}
		}
		if foundCoin == nil {
			return nil, fmt.Errorf("coin not found: %s", symbol)
		}

		comp := PriceTrackingModal(s.Config.ID, *foundCoin)
		return &models.InteractionResponse{
			Component:  comp,
			Event:      "openModal",
			ModalTitle: fmt.Sprintf("Track %s", foundCoin.BaseAsset),
		}, nil

	case "add_alert":
		symbol := payload.Params["symbol"]
		alertType := payload.Params["type"]
		frequency := payload.Params["frequency"]
		targetPrice, _ := strconv.ParseFloat(payload.Params["target_price"], 64)

		if targetPrice <= 0 {
			return nil, fmt.Errorf("invalid target price")
		}

		for i, coin := range s.Data.Coins {
			if coin.Symbol == symbol {
				newAlert := PriceAlert{
					ID:          utils.NewID(),
					Type:        alertType,
					TargetPrice: targetPrice,
					CreatedAt:   time.Now().Unix(),
					Frequency:   frequency,
				}
				s.Data.Coins[i].Alerts = append(s.Data.Coins[i].Alerts, newAlert)

				if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
					return nil, err
				}
				// Push update to the widget on the page to update indicators
				mainComp, _ := s.Render(ctx, nil, nil)
				s.PushUpdate(mainComp)

				// Re-render modal to show new alert
				comp := PriceTrackingModal(s.Config.ID, s.Data.Coins[i])
				return &models.InteractionResponse{
					Component:    comp,
					ToastMessage: "Alert added successfully!",
				}, nil
			}
		}
		return nil, fmt.Errorf("coin not found")

	case "remove_alert":
		symbol := payload.Params["symbol"]
		alertID := payload.Params["alert_id"]

		for i, coin := range s.Data.Coins {
			if coin.Symbol == symbol {
				var newAlerts []PriceAlert
				for _, a := range coin.Alerts {
					if a.ID != alertID {
						newAlerts = append(newAlerts, a)
					}
				}
				s.Data.Coins[i].Alerts = newAlerts

				if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
					return nil, err
				}

				// Push update to the widget on the page to update indicators
				mainComp, _ := s.Render(ctx, nil, nil)
				s.PushUpdate(mainComp)

				// Re-render modal
				comp := PriceTrackingModal(s.Config.ID, s.Data.Coins[i])
				return &models.InteractionResponse{
					Component:    comp,
					ToastMessage: "Alert removed.",
				}, nil
			}
		}
		return nil, fmt.Errorf("coin not found")
	}

	return s.BaseActor.ProcessInteraction(ctx, payload)
}

// --- Internal Logic ---

func (s *CryptoService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Fetching multi-source crypto data")

	oldCoinsMap := make(map[string]CryptoInfo)
	for _, coin := range s.Data.Coins {
		oldCoinsMap[coin.Symbol] = coin
	}

	requests, err := parseSymbolText(s.Data.SymbolsText)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	newCoins, err := fetchAllCryptoData(ctx, requests)
	if err != nil {
		s.Logger.Warn().Err(err).Str("widget_id", s.Config.ID).Msg("Partial or full failure fetching crypto data")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.FetchError = ""

	for i, newCoin := range newCoins {
		newCoin.IconURL = fmt.Sprintf("https://cdn.jsdelivr.net/npm/cryptocurrency-icons@0.18.1/svg/color/%s.svg", strings.ToLower(newCoin.BaseAsset))

		if oldCoin, ok := oldCoinsMap[newCoin.Symbol]; ok {
			newCoin.PricePoints = oldCoin.PricePoints
			newCoin.Alerts = oldCoin.Alerts // Preserve alerts

			// Check Alerts
			var activeAlerts []PriceAlert
			alertsChanged := false
			nowMs := time.Now().Unix()

			for _, alert := range oldCoin.Alerts {
				triggered := false
				if alert.Type == "above" && newCoin.Price >= alert.TargetPrice {
					triggered = true
				} else if alert.Type == "below" && newCoin.Price <= alert.TargetPrice {
					triggered = true
				}

				// Throttle/Trigger logic based on frequency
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
						canNotify = false // Should have been deleted or only notify once
					default:
						// Default to hourly throttle for any unknown recurring types
						canNotify = time.Since(last) > 1*time.Hour
					}
				}

				if canNotify {
					notifyID := alert.ID
					if alert.Frequency != "once" {
						// Use frequency-specific bucket in ID to allow re-notifying after interval
						now := time.Now()
						bucket := now.Unix()
						switch alert.Frequency {
						case "daily":
							bucket = now.Truncate(24 * time.Hour).Unix()
						case "weekly":
							bucket = now.Truncate(7 * 24 * time.Hour).Unix()
						case "monthly":
							bucket = now.Truncate(30 * 24 * time.Hour).Unix()
						}
						notifyID = fmt.Sprintf("%s-%d", alert.ID, bucket)
					}

					s.Notify(models.Notification{
						ID:      notifyID,
						Title:   fmt.Sprintf("Price Alert: %s", newCoin.BaseAsset),
						Message: fmt.Sprintf("%s is now %s (Target: %s %v)", newCoin.BaseAsset, formatCryptoPrice(newCoin.Price), alert.Type, alert.TargetPrice),
						Type:    "info",
					})
					alert.LastTriggered = nowMs

					if alert.Frequency == "once" {
						alertsChanged = true
						continue // One-time alert finished
					}
					alertsChanged = true
				}
				activeAlerts = append(activeAlerts, alert)
			}
			newCoin.Alerts = activeAlerts
			if alertsChanged {
				_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			}
		}
		newCoin.PricePoints = append(newCoin.PricePoints, newCoin.Price)
		if len(newCoin.PricePoints) > s.Data.MaxPricePoints {
			newCoin.PricePoints = newCoin.PricePoints[len(newCoin.PricePoints)-s.Data.MaxPricePoints:]
		}
		newCoin.ChartSVG = utils.GenerateSparklineSVG(newCoin.PricePoints, 104, 40)
		newCoins[i] = newCoin
	}
	s.Data.Coins = newCoins

	switch s.Data.SortBy {
	case "change_desc":
		sort.Slice(s.Data.Coins, func(i, j int) bool { return s.Data.Coins[i].Change24h > s.Data.Coins[j].Change24h })
	case "change_asc":
		sort.Slice(s.Data.Coins, func(i, j int) bool { return s.Data.Coins[i].Change24h < s.Data.Coins[j].Change24h })
	case "volume":
		sort.Slice(s.Data.Coins, func(i, j int) bool { return s.Data.Coins[i].Volume24h > s.Data.Coins[j].Volume24h })
	case "alphabetical":
		sort.Slice(s.Data.Coins, func(i, j int) bool { return s.Data.Coins[i].Symbol < s.Data.Coins[j].Symbol })
	}

	s.Data.LastFetchedAt = time.Now().Unix()
	s.SetLastFetchTime(s.Data.LastFetchedAt)

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return CryptoData{
		SymbolsText:    "binance:BTCUSDT\ncoinbase:ETH-USD\nbybit:SOLUSDT",
		SortBy:         "default",
		MaxPricePoints: maxPricePointsDefault,
		CollapseAfter:  5,
		LastFetchedAt:  0,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(CryptoData)
	return []models.FormField{
		{
			Name:                    "symbols_text",
			Label:                   "Symbols (one per line)",
			Type:                    "textarea",
			Rows:                    5,
			Required:                true,
			DefaultValue:            d.SymbolsText,
			HelpText:                "Format: source:SYMBOL (e.g., binance:BTCUSDT, coinbase:ETH-USD, bybit:SOLUSDT)",
			ForceRefreshAfterChange: true,
		},
		{Name: "max_price_points", Label: "Chart History Points", Type: "number", DefaultValue: d.MaxPricePoints, HelpText: "Number of data points to show in the chart."},
		{
			Name:         "sort_by",
			Label:        "Sort By",
			Type:         "select",
			DefaultValue: d.SortBy,
			Options: []models.FormFieldOptionsItem{
				{Value: "default", Label: "Default (API Order)"},
				{Value: "alphabetical", Label: "Alphabetical"},
				{Value: "change_desc", Label: "24h Change (High to Low)"},
				{Value: "change_asc", Label: "24h Change (Low to High)"},
				{Value: "volume", Label: "24h Volume"},
			},
		},
		{
			Name:         "collapse_after",
			Label:        "Collapse After # Items",
			Type:         "number",
			DefaultValue: d.CollapseAfter,
			HelpText:     "Shows a 'More' button after this many items. 0 to disable.",
		},
	}
}

var _ models.WidgetActor = (*CryptoService)(nil)
