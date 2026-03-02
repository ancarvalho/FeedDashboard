package steamspecials

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const SteamSpecialsWidgetTypeString = "steam_specials"

var SteamSpecialsMeta = models.WidgetServiceMeta{
	TypeString:            SteamSpecialsWidgetTypeString,
	DisplayName:           "Steam Specials",
	Description:           "Displays the current special deals from the Steam store.",
	DataType:              reflect.TypeOf(SteamSpecialsData{}),
	ServiceFactory:        func() models.WidgetActor { return &SteamSpecialsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 4 * time.Hour,
	DefaultGridColSpan:    2,
	IconName:              "brand-steam",
	StylesheetPath:        "steamspecials/steam_specials.css",
}

func init() {
	models.RegisterWidgetType(SteamSpecialsMeta)
}

type SteamSpecialsService struct {
	app.BaseActor
	Data SteamSpecialsData

	trackedMap map[string]int64
}

func (s *SteamSpecialsService) GetMeta() models.WidgetServiceMeta { return SteamSpecialsMeta }

func (s *SteamSpecialsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, SteamSpecialsMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(SteamSpecialsData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	s.updateTrackedMap()
	return nil
}

func (s *SteamSpecialsService) updateTrackedMap() {
	if s.Data.TrackedGames == nil {
		s.Data.TrackedGames = make(map[string]int64)
	}
	s.trackedMap = s.Data.TrackedGames
}

func (s *SteamSpecialsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(SteamSpecialsData); ok {
			renderData = d
		}
	}
	return SteamSpecialsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *SteamSpecialsService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *SteamSpecialsService) refresh(ctx context.Context) (time.Duration, error) {
	fetchedData, err := fetchSteamSpecials(ctx, s.Data.CountryCode)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()
	for _, g := range fetchedData {
		nameLower := strings.ToLower(g.Name)
		idStr := fmt.Sprintf("%d", g.ID)

		favTime, trackedByName := s.trackedMap[nameLower]
		if !trackedByName {
			favTime, trackedByName = s.trackedMap[idStr]
		}

		if trackedByName {
			isNewInLocal := true
			for _, old := range s.Data.Items {
				if old.ID == g.ID {
					isNewInLocal = false
					break
				}
			}

			if isNewInLocal && time.Now().Unix() > favTime {
				notifyID := fmt.Sprintf("steam:%d:%d", g.ID, g.DiscountExpiresAt)
				s.Notify(models.Notification{
					ID:       notifyID,
					Title:    "Game on Sale: " + g.Name,
					Message:  fmt.Sprintf("%d%% OFF! Final Price: %s %s. Ends %s", g.DiscountPercent, g.FinalPrice, g.Currency, time.Unix(g.DiscountExpiresAt, 0).Format("Jan 02")),
					Type:     "steam_sale",
					Severity: "success",
					Link:     g.URL,
				})
			}
		}
	}
	sort.Slice(fetchedData, func(i, j int) bool { return fetchedData[i].DiscountPercent > fetchedData[j].DiscountPercent })
	if len(fetchedData) > s.Data.Limit {
		s.Data.Items = fetchedData[:s.Data.Limit]
	} else {
		s.Data.Items = fetchedData
	}
	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func (s *SteamSpecialsService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "show_tracking_manager":
		return &models.InteractionResponse{
			Component:  TrackingManagerModal(s.Config.ID, s.Data.TrackedGames),
			ModalTitle: "Manage Tracked Games",
			Event:      "openModal",
		}, nil

	case "add_tracked_game":
		game := strings.TrimSpace(payload.Params["item"])
		if game == "" {
			return nil, nil
		}
		if s.Data.TrackedGames == nil {
			s.Data.TrackedGames = make(map[string]int64)
		}
		s.Data.TrackedGames[strings.ToLower(game)] = time.Now().Unix()
		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}
		s.updateTrackedMap()
		return &models.InteractionResponse{
			Component:    TrackingManagerModal(s.Config.ID, s.Data.TrackedGames),
			ToastMessage: "Game added to tracking",
		}, nil

	case "remove_tracked_game":
		game := payload.Params["item"]
		delete(s.Data.TrackedGames, game)
		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}
		s.updateTrackedMap()
		return &models.InteractionResponse{
			Component:    TrackingManagerModal(s.Config.ID, s.Data.TrackedGames),
			ToastMessage: "Game removed",
		}, nil
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func getInitialData() any {
	return SteamSpecialsData{CountryCode: "us", Limit: 12, Style: "grid", TrackedGames: make(map[string]int64)}
}

func (s *SteamSpecialsService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.Style = formData["style"]
	s.Data.CountryCode = formData["country_code"]
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	s.updateTrackedMap()
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(SteamSpecialsData)
	return []models.FormField{
		{Name: "style", Label: "Display Style", Type: "select", DefaultValue: d.Style, Options: []models.FormFieldOptionsItem{{Value: "grid", Label: "Grid"}, {Value: "horizontal-cards", Label: "Horizontal Cards"}}},
		{Name: "country_code", Label: "Steam Store Country Code", Type: "text", DefaultValue: d.CountryCode, HelpText: "e.g., us, gb, br, de.", Required: true},
		{Name: "limit", Label: "Number of Games to Display", Type: "number", DefaultValue: d.Limit},
	}
}

func fetchSteamSpecials(ctx context.Context, countryCode string) ([]GameInfo, error) {
	requestURL := fmt.Sprintf("https://store.steampowered.com/api/featuredcategories?cc=%s", countryCode)
	decoder := func(index int, resp *http.Response) (apiResponse, error) {
		var apiResp apiResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return apiResp, fmt.Errorf("failed to decode: %w", err)
		}
		return apiResp, nil
	}
	transformer := func(index int, decoded apiResponse) ([]GameInfo, error) {
		if len(decoded.Specials.Items) == 0 {
			return nil, errors.New("no offers found")
		}
		games := make([]GameInfo, 0, len(decoded.Specials.Items))
		for _, item := range decoded.Specials.Items {
			games = append(games, GameInfo{
				ID:                item.ID,
				Name:              item.Name,
				URL:               fmt.Sprintf("https://store.steampowered.com/app/%d", item.ID),
				ImageURL:          item.LargeCapsuleImage,
				DiscountPercent:   item.DiscountPercent,
				OriginalPrice:     formatPrice(item.OriginalPrice, item.Currency),
				FinalPrice:        formatPrice(item.FinalPrice, item.Currency),
				Currency:          item.Currency,
				DiscountExpiresAt: item.DiscountExpiration,
				WindowsAvailable:  item.WindowsAvailable,
				MacAvailable:      item.MacAvailable,
				LinuxAvailable:    item.LinuxAvailable,
			})
		}
		return games, nil
	}
	return utils.NewParallelRequestManager[apiResponse, []GameInfo]().WithURL(requestURL).WithDecoder(decoder).WithTransformer(transformer).ExecuteSingle(ctx)
}

func formatPrice(price int, currency string) string { return fmt.Sprintf("%.2f", float64(price)/100.0) }

var _ models.WidgetActor = (*SteamSpecialsService)(nil)
