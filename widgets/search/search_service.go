package search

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

const SearchWidgetTypeString = "search"

var searchEngines = map[string]string{
	"duckduckgo": "https://duckduckgo.com/?q={QUERY}",
	"google":     "https://www.google.com/search?q={QUERY}",
	"bing":       "https://www.bing.com/search?q={QUERY}",
	"perplexity": "https://www.perplexity.ai/search?q={QUERY}",
	"kagi":       "https://kagi.com/search?q={QUERY}",
	"startpage":  "https://www.startpage.com/search?q={QUERY}",
}

var SearchMeta = models.WidgetServiceMeta{
	TypeString:            SearchWidgetTypeString,
	DisplayName:           "Search",
	Description:           "A quick search bar with custom !bangs.",
	DataType:              reflect.TypeOf(SearchData{}),
	ServiceFactory:        func() models.WidgetActor { return &SearchService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    2,
	IconName:              "search",
	ScriptPath:            "search/search.js",
	StylesheetPath:        "search/search.css",
}

func init() { models.RegisterWidgetType(SearchMeta) }

type SearchService struct {
	app.BaseActor
	Data SearchData
}

func (s *SearchService) GetMeta() models.WidgetServiceMeta { return SearchMeta }

// --- Actor Implementation ---

func (s *SearchService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, SearchMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(SearchData)
	}
	return nil
}

func (s *SearchService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(SearchData); ok {
			renderData = d
		}
	}

	searchURL := renderData.SearchEngine
	if url, ok := searchEngines[renderData.SearchEngine]; ok {
		searchURL = url
	}
	return SearchWidgetTemplate(s.Config.ID, renderData, searchURL), nil
}

func (s *SearchService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func (s *SearchService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	formData["bangs_csv"] = utils.RemoveDuplicateWithLineAggregatedAsString(formData["bangs_csv"])
	_, err := updateDataFromForm(&s.Data, formData)
	if err != nil {
		return err
	}
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func updateDataFromForm(data *SearchData, formData map[string]string) (any, error) {
	data.SearchEngine = formData["search_engine"]
	data.Placeholder = formData["placeholder"]
	data.BangsCSV = formData["bangs_csv"]
	data.NewTab, _ = strconv.ParseBool(formData["new_tab"])
	data.Autofocus, _ = strconv.ParseBool(formData["autofocus"])

	var bangs []SearchBang
	lines := strings.Split(strings.ReplaceAll(data.BangsCSV, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, ",", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid format on line %d in !bangs definition", i+1)
		}
		shortcut := strings.TrimSpace(parts[0])
		if !strings.HasPrefix(shortcut, "!") {
			return nil, fmt.Errorf("shortcut '%s' on line %d must start with '!'", shortcut, i+1)
		}
		bangs = append(bangs, SearchBang{
			Shortcut: shortcut,
			Title:    strings.TrimSpace(parts[1]),
			URL:      strings.TrimSpace(parts[2]),
		})
	}
	data.Bangs = bangs

	return *data, nil
}

func getInitialData() any {
	return SearchData{
		SearchEngine: "duckduckgo",
		Placeholder:  "Search the web...",
		NewTab:       true,
		Autofocus:    false,
		BangsCSV:     "!g, Google, https://www.google.com/search?q={QUERY}\n!w, Wikipedia, https://en.wikipedia.org/wiki/Special:Search?search={QUERY}",
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(SearchData)

	engineOptions := []models.FormFieldOptionsItem{}
	for key, _ := range searchEngines {
		engineOptions = append(engineOptions, models.FormFieldOptionsItem{Value: key, Label: strings.Title(key)})
	}

	return []models.FormField{
		{
			Name: "search_engine", Label: "Default Search Engine", Type: "select",
			DefaultValue: d.SearchEngine, Options: engineOptions,
			ForceRefreshAfterChange: false,
		},
		{
			Name: "placeholder", Label: "Placeholder Text", Type: "text",
			DefaultValue:            d.Placeholder,
			ForceRefreshAfterChange: false,
		},
		{
			Name: "bangs_csv", Label: "!Bangs", Type: "textarea", Rows: 5,
			DefaultValue:            d.BangsCSV,
			HelpText:                "One per line. Format: !shortcut, Title, https://search.com?q={QUERY}",
			ForceRefreshAfterChange: false,
		},
		{Name: "new_tab", Label: "Open search results in a new tab", Type: "checkbox", DefaultValue: d.NewTab, ForceRefreshAfterChange: false},
		{Name: "autofocus", Label: "Autofocus on page load", Type: "checkbox", DefaultValue: d.Autofocus, HelpText: "Only one widget on a page should have this enabled.", ForceRefreshAfterChange: false},
	}
}

var _ models.WidgetActor = (*SearchService)(nil)
