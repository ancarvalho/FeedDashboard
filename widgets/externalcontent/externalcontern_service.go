package externalcontent

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
	"github.com/microcosm-cc/bluemonday"
)

type ExternalContentData struct {
	URL                    string    `json:"url" db:"url"`
	DisplayMode            string    `json:"display_mode" db:"display_mode"`
	LastFetchedContent     string    `json:"last_fetched_content" db:"last_fetched_content"`
	ETag                   string    `json:"etag" db:"etag"`
	LastModified           string    `json:"last_modified" db:"last_modified"`
	CustomCSS              string    `json:"custom_css" db:"custom_css"`
	CustomJS               string    `json:"custom_js" db:"custom_js"`
	ResponseBodyLimitBytes int64     `json:"response_body_limit_bytes" db:"response_body_limit_bytes"`
	IframeHeight           int       `json:"iframe_height" db:"iframe_height"`
	LastFetchedAt          int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError             string    `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

const (
	ExternalContentWidgetTypeString = "external_content"
)

var (
	standardSanitizer        = createEnhancedSanitizerPolicy()
	scriptStrippingSanitizer = createScriptStrippingPolicy()
)

func createEnhancedSanitizerPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").Globally()
	p.AllowAttrs("src").OnElements("img")
	p.AllowURLSchemes("https")
	p.AddTargetBlankToFullyQualifiedLinks(true)
	p.AllowDataAttributes()
	return p
}

func createScriptStrippingPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements(
		"a", "abbr", "acronym", "address", "area", "article", "aside",
		"b", "bdi", "bdo", "big", "blockquote", "body", "br", "button",
		"caption", "center", "cite", "code", "col", "colgroup",
		"data", "datalist", "dd", "del", "details", "dfn", "dialog", "div", "dl", "dt",
		"em", "embed",
		"fieldset", "figcaption", "figure", "footer", "form",
		"h1", "h2", "h3", "h4", "h5", "h6", "head", "header", "hr", "html",
		"i", "iframe", "img", "input", "ins",
		"label", "legend", "li", "link",
		"main", "map", "mark", "menu", "menuitem", "meta", "meter",
		"nav", "noscript",
		"object", "ol", "optgroup", "option", "output",
		"p", "param", "picture", "pre", "progress",
		"q",
		"s", "samp", "section", "select", "small", "source", "span", "strike", "strong", "style", "sub", "summary", "sup",
		"table", "tbody", "td", "template", "textarea", "tfoot", "th", "thead", "time", "title", "tr", "track", "tt",
		"u", "ul",
		"var", "video",
	)
	p.AllowAttrs("class", "id", "style", "title", "lang", "dir").Globally()
	p.AllowAttrs("href", "target", "rel").OnElements("a")
	p.AllowAttrs("src", "alt", "width", "height", "srcset", "sizes", "data-src").OnElements("img")
	p.AllowAttrs("media", "srcset", "data-srcset", "type").OnElements("source")
	p.AllowDataAttributes()
	p.AllowAttrs("action", "method", "enctype", "name", "value", "type", "placeholder", "required", "checked", "disabled", "for", "selected", "rows", "cols").OnElements("form", "input", "textarea", "select", "option", "label", "button")
	p.AllowAttrs("colspan", "rowspan", "scope").OnElements("td", "th")
	p.AllowURLSchemes("http", "https", "data", "mailto")

	return p
}

var ExternalContentMeta = models.WidgetServiceMeta{
	TypeString:            ExternalContentWidgetTypeString,
	DisplayName:           "External Content",
	Description:           "Embeds content from an external URL (iframe or sanitized HTML).",
	DataType:              reflect.TypeOf(ExternalContentData{}),
	ServiceFactory:        func() models.WidgetActor { return &ExternalContentService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 30 * time.Minute,
	DefaultGridColSpan:    2,
	IconName:              "link",
	StylesheetPath:        "externalcontent/externalcontent.css",
}

func getInitialData() any {
	return ExternalContentData{
		DisplayMode:            "iframe",
		ResponseBodyLimitBytes: 1024 * 100,
		IframeHeight:           400,
	}
}

func init() {
	models.RegisterWidgetType(ExternalContentMeta)
}

type ExternalContentService struct {
	app.BaseActor
	Data ExternalContentData
}

func (s *ExternalContentService) GetMeta() models.WidgetServiceMeta {
	return ExternalContentMeta
}

// --- Actor Implementation ---

func (s *ExternalContentService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ExternalContentMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ExternalContentData)
	}
	return nil
}

func (s *ExternalContentService) Render(ctx context.Context, specificData_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if specificData_any != nil {
		if d, ok := specificData_any.(ExternalContentData); ok {
			renderData = d
		}
	}

	hasContent := renderData.LastFetchedAt > 0 && renderData.FetchError == ""
	return ExternalContentWidgetTemplate(s.Config.ID, renderData, hasContent), nil
}

func (s *ExternalContentService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *ExternalContentService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("url", s.Data.URL).Msg("Fetching external content")

	fetchedData, err := fetchAndProcessContent(ctx, s.Data)

	s.Data.LastFetchedAt = time.Now().Unix()

	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.FetchError = ""
	if fetchedData.SanitizedHTML != "" {
		s.Data.LastFetchedContent = fetchedData.SanitizedHTML
	}
	s.Data.ETag = fetchedData.ETag
	s.Data.LastModified = fetchedData.LastModified

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getConfigurationFields(currentData_any any) []models.FormField {
	var d ExternalContentData
	if data, ok := currentData_any.(ExternalContentData); ok {
		d = data
	} else {
		d = getInitialData().(ExternalContentData)
	}
	if d.IframeHeight <= 0 {
		d.IframeHeight = 400
	}

	return []models.FormField{
		{Name: "url", Label: "Content URL", Type: "url", Required: true, Placeholder: "https://example.com", DefaultValue: d.URL, HelpText: "The URL of the content to embed.", ForceRefreshAfterChange: true},
		{Name: "display_mode", Label: "Display Mode", Type: "select", DefaultValue: d.DisplayMode, Options: []models.FormFieldOptionsItem{
			{Value: "iframe", Label: "IFrame (Secure & Isolated, remove scripts)"},
			{Value: "sanitize", Label: "Sanitized HTML (Safe, preserves basic formatting)"},
			{Value: "strip_scripts", Label: "Strip Scripts Only (Less secure, preserves styles)"},
		}, HelpText: "IFrame is recommended for untrusted sites.", ForceRefreshAfterChange: true},
		{Name: "response_body_limit_bytes", Label: "Content Limit (bytes)", Type: "number", DefaultValue: d.ResponseBodyLimitBytes, HelpText: "Max size of content to fetch."},
		{Name: "iframe_height", Label: "IFrame Height (pixels)", Type: "number", DefaultValue: d.IframeHeight, HelpText: "Only applies when Display Mode is 'IFrame'.", Min: p(100), Step: p(10)},
		{Name: "custom_css", Label: "Custom CSS", Type: "textarea", Rows: 4, DefaultValue: d.CustomCSS, HelpText: "CSS is scoped and applied to the content."},
		{Name: "custom_js", Label: "Custom JS (Use with extreme caution!)", Type: "textarea", Rows: 4, DefaultValue: d.CustomJS, HelpText: "This script will be executed. It can affect the whole page. Only use with content you trust completely."},
	}
}

func p(f float64) *float64 { return &f }

var _ models.WidgetActor = (*ExternalContentService)(nil)
