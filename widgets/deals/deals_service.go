package deals

// NO_GENERATE_STORAGE
// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const DealsWidgetTypeString = "deals"

var DealsMeta = models.WidgetServiceMeta{
	TypeString:            DealsWidgetTypeString,
	DisplayName:           "Deals",
	Description:           "Displays the latest deals from Pelando or Promobit.",
	DataType:              reflect.TypeOf(DealsData{}),
	ServiceFactory:        func() models.WidgetActor { return &DealsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 15 * time.Minute,
	DefaultGridColSpan:    2,
	IconName:              "tag",
	ScriptPath:            "deals/deals.js",
	StylesheetPath:        "deals/deals.css",
}

func init() {
	models.RegisterWidgetType(DealsMeta)
}

type DealsService struct {
	app.BaseActor
	Data DealsData

	trackedMap map[string]int64
}

func (s *DealsService) GetMeta() models.WidgetServiceMeta { return DealsMeta }

func (s *DealsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, DealsMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(DealsData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	s.updateTrackedKeywords()
	return nil
}

func (s *DealsService) updateTrackedKeywords() {
	if s.Data.TrackedKeywords == nil {
		s.Data.TrackedKeywords = make(map[string]int64)
	}
	s.trackedMap = s.Data.TrackedKeywords
}

func (s *DealsService) EnsureStorage(ctx context.Context) error {
	return s.Data.EnsureTable(ctx, s.Store)
}

func (s *DealsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(DealsData); ok {
			renderData = d
		}
	}
	return DealsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *DealsService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *DealsService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "show_tracking_manager":
		return &models.InteractionResponse{
			Component:  TrackingManagerModal(s.Config.ID, s.Data.TrackedKeywords),
			ModalTitle: "Manage Tracked Keywords",
			Event:      "openModal",
		}, nil

	case "add_tracked_keyword":
		keyword := strings.TrimSpace(payload.Params["item"])
		if keyword == "" {
			return nil, nil
		}
		if s.Data.TrackedKeywords == nil {
			s.Data.TrackedKeywords = make(map[string]int64)
		}
		s.Data.TrackedKeywords[strings.ToLower(keyword)] = time.Now().Unix()
		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}
		s.updateTrackedKeywords()
		return &models.InteractionResponse{
			Component:    TrackingManagerModal(s.Config.ID, s.Data.TrackedKeywords),
			ToastMessage: "Keyword added to tracking",
		}, nil

	case "remove_tracked_keyword":
		keyword := payload.Params["item"]
		delete(s.Data.TrackedKeywords, keyword)
		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}
		s.updateTrackedKeywords()
		return &models.InteractionResponse{
			Component:    TrackingManagerModal(s.Config.ID, s.Data.TrackedKeywords),
			ToastMessage: "Keyword removed",
		}, nil
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func (s *DealsService) refresh(ctx context.Context) (time.Duration, error) {
	fetchedDeals, err := fetchDeals(ctx, s.Data.Provider, s.Data.FetchLimit)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}
	existingIDs := make(map[string]bool)
	for _, d := range s.Data.Deals {
		existingIDs[d.ID] = true
	}
	var newDeals []DealInfo
	for i := range fetchedDeals {
		d := &fetchedDeals[i]
		d.IsTracked = false

		var favTime int64
		if len(s.trackedMap) > 0 {
			titleLower := strings.ToLower(d.Title)
			for k, t := range s.trackedMap {
				if strings.Contains(titleLower, k) {
					d.IsTracked = true
					favTime = t
					break
				}
			}
		}

		if !existingIDs[d.ID] {
			newDeals = append(newDeals, *d)
			// Only notify if tracked and posted after tracking was enabled
			if d.IsTracked && (d.PostedAt == 0 || d.PostedAt > favTime) {
				s.Notify(models.Notification{
					ID:       "deal-" + d.ID,
					Title:    "New Tracked Deal Found!",
					Message:  fmt.Sprintf("%s at %s for %.2f", d.Title, d.StoreName, d.Price),
					Type:     "deal_match",
					Severity: "success",
					Link:     d.SourceUrl,
				})
			}
		}
	}
	newDealsCount := len(newDeals)
	s.Data.Deals = fetchedDeals
	s.Data.LastFetchedAt = time.Now().Unix()
	s.Data.FetchError = ""
	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	if newDealsCount > 0 && len(existingIDs) > 0 {
		event := utils.NewEventPayload()
		target := "#deals-list-" + s.Config.ID
		if s.Data.Style == "horizontal-carousel" {
			target = "#deals-carousel-" + s.Config.ID
		}
		html := ""
		for _, d := range newDeals {
			var buf strings.Builder
			if s.Data.Style == "horizontal-carousel" {
				_ = CarouselItem(d).Render(ctx, &buf)
			} else {
				_ = DealItem(s.Config.ID, d, 0).Render(ctx, &buf) // index 0 for afterbegin new items
			}
			html += buf.String()
		}
		event.AddOBBSwap("afterbegin", target, html)
		s.BroadcastToAll(event.ToMap())
	} else {
		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
	}
	return 0, nil
}

func getInitialData() any {
	return DealsData{Provider: "pelando", FetchLimit: 30, DisplayLimit: 30, Style: "horizontal-carousel", TrackedKeywords: make(map[string]int64)}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(DealsData)
	return []models.FormField{
		{Name: "provider", Label: "Deal Provider", Type: "select", DefaultValue: d.Provider, Options: []models.FormFieldOptionsItem{{Value: "pelando", Label: "Pelando"}, {Value: "promobit", Label: "Promobit"}}, ForceRefreshAfterChange: true},
		{Name: "style", Label: "Display Style", Type: "select", DefaultValue: d.Style, Options: []models.FormFieldOptionsItem{{Value: "vertical-list", Label: "Vertical List"}, {Value: "horizontal-carousel", Label: "Horizontal Carousel"}}},
		{Name: "fetch_limit", Label: "Deals to Fetch", Type: "number", DefaultValue: d.FetchLimit, ForceRefreshAfterChange: true},
		{Name: "display_limit", Label: "Display Limit", Type: "number", DefaultValue: d.DisplayLimit},
	}
}

func (s *DealsService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.Provider = formData["provider"]
	s.Data.Style = formData["style"]
	if v, err := strconv.ParseInt(formData["fetch_limit"], 10, 64); err == nil {
		s.Data.FetchLimit = int(v)
	}
	if v, err := strconv.ParseInt(formData["display_limit"], 10, 64); err == nil {
		s.Data.DisplayLimit = int(v)
	}

	s.updateTrackedKeywords()
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

var _ models.WidgetActor = (*DealsService)(nil)
