package reddit

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const RedditWidgetTypeString = "reddit"

var RedditMeta = models.WidgetServiceMeta{
	TypeString:            RedditWidgetTypeString,
	DisplayName:           "Reddit",
	Description:           "Displays posts from a specified subreddit.",
	DataType:              reflect.TypeOf(RedditData{}),
	ServiceFactory:        func() models.WidgetActor { return &RedditService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 30 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "brand-reddit",
	StylesheetPath:        "reddit/reddit.css",
}

func init() {
	models.RegisterWidgetType(RedditMeta)
}

type RedditService struct {
	app.BaseActor
	Data RedditData
}

func (s *RedditService) GetMeta() models.WidgetServiceMeta {
	return RedditMeta
}

// --- Actor Implementation ---

func (s *RedditService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, RedditMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(RedditData)
	}
	return nil
}

func (s *RedditService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(RedditData); ok {
			renderData = d
		}
	}
	return RedditWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *RedditService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *RedditService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("subreddit", s.Data.Subreddit).Msg("Fetching new Reddit posts")

	updatedData, err := fetchSubredditPosts(ctx, s.Data)
	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data = *updatedData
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
	return RedditData{
		Subreddit: "technology",
		SortBy:         "hot",
		TopPeriod:      "day",
		Limit:          15,
		ShowThumbnails: true,
		CollapseAfter:  5,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(RedditData)
	return []models.FormField{
		{Name: "subreddit", Label: "Subreddit", Type: "text", Required: true, Placeholder: "e.g., golang", DefaultValue: d.Subreddit, ForceRefreshAfterChange: true},
		{Name: "sort_by", Label: "Sort By", Type: "select", DefaultValue: d.SortBy, Options: []models.FormFieldOptionsItem{
			{Value: "hot", Label: "Hot"}, {Value: "new", Label: "New"}, {Value: "top", Label: "Top"},
		}, ForceRefreshAfterChange: true},
		{Name: "top_period", Label: "Top Period", Type: "select", DefaultValue: d.TopPeriod, Options: []models.FormFieldOptionsItem{
			{Value: "day", Label: "Today"}, {Value: "week", Label: "This Week"}, {Value: "month", Label: "This Month"}, {Value: "year", Label: "This Year"}, {Value: "all", Label: "All Time"},
		}, HelpText: "Only applies if 'Sort By' is 'Top'."},
		{Name: "limit", Label: "Post Limit", Type: "number", DefaultValue: d.Limit},
		{Name: "collapse_after", Label: "Collapse After # Posts", Type: "number", DefaultValue: d.CollapseAfter, HelpText: "Shows a 'More' button after this many posts. Set to 0 to disable."},
		{Name: "show_thumbnails", Label: "Show Thumbnails", Type: "checkbox", DefaultValue: d.ShowThumbnails},
	}
}

var _ models.WidgetActor = (*RedditService)(nil)
