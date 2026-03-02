package bookmarks

import (
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/utils"
	"context"
	"fmt"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const (
	BookmarksWidgetTypeString = "bookmarks"
)

var BookmarksMeta = models.WidgetServiceMeta{
	TypeString:            BookmarksWidgetTypeString,
	DisplayName:           "Bookmarks",
	Description:           "A quick-access list of your favorite websites.",
	DataType:              reflect.TypeOf(BookmarksData{}),
	ServiceFactory:        func() models.WidgetActor { return &BookmarksService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    1,
	IconName:              "bookmarks",
	ScriptPath:            fmt.Sprintf("%s/bookmarks.js", "bookmarks"),
	StylesheetPath:        fmt.Sprintf("%s/bookmarks.css", "bookmarks"),
}

func init() { models.RegisterWidgetType(BookmarksMeta) }

type BookmarksService struct {
	app.BaseActor
	Data BookmarksData
}

func (s *BookmarksService) GetMeta() models.WidgetServiceMeta { return BookmarksMeta }

// --- Actor Implementation ---

func (s *BookmarksService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, BookmarksMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(BookmarksData)
	}
	return nil
}

func (s *BookmarksService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(BookmarksData); ok {
			renderData = d
		}
	}
	cfg := &s.Config
	return BookmarksWidgetTemplate(cfg.ID, renderData), nil
}

func (s *BookmarksService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

func (s *BookmarksService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	userActionSucceeded := false

	switch payload.Action {
	case "add_bookmark":
		title := strings.TrimSpace(payload.Params["title"])
		rawURL := strings.TrimSpace(payload.Params["url"])

		if title == "" || rawURL == "" {
			return &models.InteractionResponse{ToastMessage: "Title and URL are required."}, nil
		}

		var finalURL string
		if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
			finalURL = "https://" + rawURL
		} else {
			finalURL = rawURL
		}

		parsedURL, err := url.Parse(finalURL)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			return &models.InteractionResponse{ToastMessage: "The provided URL is invalid."}, nil
		}

		newItem := BookmarkItem{ID: utils.NewID(), Title: title, URL: parsedURL.String(), FaviconURL: faviconParser(parsedURL.Host)}
		s.Data.Items = append(s.Data.Items, newItem)
		userActionSucceeded = true
	case "delete_bookmark":
		itemID := payload.Params["bookmarkID"]
		var newItems []BookmarkItem
		for _, item := range s.Data.Items {
			if item.ID != itemID {
				newItems = append(newItems, item)
			}
		}
		if len(newItems) < len(s.Data.Items) {
			userActionSucceeded = true
		}
		s.Data.Items = newItems
	}

	if userActionSucceeded {
		sort.Slice(s.Data.Items, func(i, j int) bool {
			return strings.ToLower(s.Data.Items[i].Title) < strings.ToLower(s.Data.Items[j].Title)
		})

		// Persistence
		configID := s.Config.SpecificConfigID
		if err := s.Data.Save(ctx, s.Store, configID); err != nil {
			return nil, err
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
	}

	return nil, nil
}

func faviconParser(parsedURL string) string {
	duckDuckGoServiceURL := fmt.Sprintf("https://icons.duckduckgo.com/ip3/%s.ico", parsedURL)
	return duckDuckGoServiceURL
}

func getInitialData() any { return BookmarksData{Title: "Bookmarks", Items: []BookmarkItem{}} }

func getConfigurationFields(data_any any) []models.FormField {
	var d BookmarksData
	if data, ok := data_any.(BookmarksData); ok {
		d = data
	} else {
		d = getInitialData().(BookmarksData)
	}
	return []models.FormField{{Name: "title", Label: "List Title", Type: "text", DefaultValue: d.Title, HelpText: "Leave blank to hide the title."}}
}

var _ models.WidgetActor = (*BookmarksService)(nil)
