package rssfeed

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

const RssWidgetTypeString = "rss_feed"

var RssFeedMeta = models.WidgetServiceMeta{
	TypeString:            RssWidgetTypeString,
	DisplayName:           "RSS Feed",
	Description:           "Displays items from one or more RSS/Atom feeds.",
	DataType:              reflect.TypeOf(RssData{}),
	ServiceFactory:        func() models.WidgetActor { return &RssFeedService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 30 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "tabler:rss",
	StylesheetPath:        "rssfeed/rssfeed.css",
}

func init() { models.RegisterWidgetType(RssFeedMeta) }

type RssFeedService struct {
	app.BaseActor
	Data RssData // Internal state
}

func (s *RssFeedService) GetMeta() models.WidgetServiceMeta { return RssFeedMeta }

// --- Actor Interface Implementation ---

func (s *RssFeedService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, RssFeedMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(RssData)
	}
	return nil
}

func (s *RssFeedService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	// If data is provided (legacy), use it. Otherwise use internal state.
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(RssData); ok {
			renderData = d
		}
	}
	return RssWidgetTemplate(s.Config.ID, s.Config.Type, renderData), nil
}

func (s *RssFeedService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.FeedURLs = utils.RemoveDuplicateWithLineAggregatedAsString(formData["feed_urls"])
	s.Data.Style = formData["style"]
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["show_more_threshold"]); err == nil {
		s.Data.ShowMoreThreshold = v
	}
	s.Data.PreserveOrder = formData["preserve_order"] == "true" || formData["preserve_order"] == "on"
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *RssFeedService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *RssFeedService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("widget_id", s.Config.ID).Msg("Fetching RSS feeds...")

	urls := strings.Split(s.Data.FeedURLs, "\n")
	items, err := fetchItemsFromFeeds(ctx, urls)
	if err != nil {
		s.Logger.Err(err).Str("widget_id", s.Config.ID).Msg("Failed to fetch RSS feeds")
		s.Data.FetchError = err.Error()
		// We don't PushError(err) here because we'll return it and BaseActor will handle it.
	} else {
		s.Data.FetchError = ""
	}

	if !s.Data.PreserveOrder && len(items) > 0 {
		sort.Slice(items, func(i, j int) bool { return items[i].PublishedAt > items[j].PublishedAt })
	}
	if s.Data.Limit > 0 && len(items) > s.Data.Limit {
		items = items[:s.Data.Limit]
	}

	// Only update items if we actually got something new or it was a success.
	// This preserves "before fetched data" on complete lookup/network failure.
	if err == nil || len(items) > 0 {
		s.Data.Items = items
	}
	
	s.Data.LastFetched = time.Now().Unix()
	s.SetLastFetchTime(s.Data.LastFetched)

	if saveErr := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); saveErr != nil {
		return 0, fmt.Errorf("failed to save data: %w", saveErr)
	}

	// Render and Push Update
	component, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(component)

	// Return the original fetch error to the actor loop for retry/circuit breaker logic
	return 0, err
}

// --- Helpers ---

func getInitialData() any {
	return RssData{FeedURLs: "https://news.ycombinator.com/rss",  Style: "list", Limit: 15, PreserveOrder: false, ShowMoreThreshold: 10}
}
func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(RssData)
	if d.Limit == 0 {
		d.Limit = 15
	}
	if d.Style == "" {
		d.Style = "list"
	}
	return []models.FormField{
		{
			Name:                    "feed_urls",
			Label:                   "Feed URLs (one per line)",
			Type:                    "textarea",
			Rows:                    4,
			Required:                true,
			Placeholder:             "https://example.com/rss\nhttps://another.dev/feed.xml",
			DefaultValue:            d.FeedURLs,
			ForceRefreshAfterChange: true,
		},
		{
			Name:         "style",
			Label:        "Display Style",
			Type:         "select",
			DefaultValue: d.Style,
			Options: []models.FormFieldOptionsItem{
				{Value: "list", Label: "Simple List"},
				{Value: "detailed-list", Label: "Detailed List"},
			},
		},
		{Name: "limit", Label: "Item Fetch Limit", Type: "number", DefaultValue: d.Limit, Min: p(1), HelpText: "Max items to fetch from feeds."},
		{Name: "show_more_threshold", Label: "Collapse After # Posts", Type: "number", DefaultValue: d.ShowMoreThreshold, HelpText: "Shows a 'More' button after this many posts. Set to 0 to disable."},
		{Name: "preserve_order", Label: "Preserve original feed order", Type: "checkbox", DefaultValue: d.PreserveOrder},
	}
}
func p(f float64) *float64 { return &f }

var _ models.WidgetActor = (*RssFeedService)(nil)
