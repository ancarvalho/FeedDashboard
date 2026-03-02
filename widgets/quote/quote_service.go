package quote

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"math/rand"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

type QuoteData struct {
	Quote         string    `json:"quote" db:"quote"`
	Author        string    `json:"author" db:"author"`
	LastFetchedAt int64     `json:"last_fetched_at" db:"last_fetched_at"`
	FetchError    string    `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

const QuoteWidgetTypeString = "quotes"

var QuoteMeta = models.WidgetServiceMeta{
	TypeString:            QuoteWidgetTypeString,
	DisplayName:           "Motivational Quote",
	Description:           "Displays an inspiring quote that refreshes periodically.",
	DataType:              reflect.TypeOf(QuoteData{}),
	ServiceFactory:        func() models.WidgetActor { return &QuoteService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "quote",

	StylesheetPath: fmt.Sprintf("%s/quote.css", "quote"),
}

func init() {
	models.RegisterWidgetType(QuoteMeta)
}

type QuoteService struct {
	app.BaseActor
	Data QuoteData
}

func (s *QuoteService) GetMeta() models.WidgetServiceMeta {
	return QuoteMeta
}

// --- Actor Implementation ---

func (s *QuoteService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, QuoteMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(QuoteData)
	}
	return nil
}

func (s *QuoteService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(QuoteData); ok {
			renderData = d
		}
	}
	return QuoteWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *QuoteService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *QuoteService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("widget_id", s.Config.ID).Msg("Fetching new quote...")

	quote, author := fetchRandomQuote()
	s.Data.Quote = quote
	s.Data.Author = author
	s.Data.LastFetchedAt = time.Now().Unix()
	s.Data.FetchError = ""

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func fetchRandomQuote() (string, string) {
	quotes := []struct{ Q, A string }{
		{"The only way to do great work is to love what you do.", "Steve Jobs"},
		{"Innovation distinguishes between a leader and a follower.", "Steve Jobs"},
		{"Strive not to be a success, but rather to be of value.", "Albert Einstein"},
		{"The future belongs to those who believe in the beauty of their dreams.", "Eleanor Roosevelt"},
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	selected := quotes[r.Intn(len(quotes))]
	return selected.Q, selected.A
}

func getConfigurationFields(currentData_any any) []models.FormField {
	return []models.FormField{}
}

func getInitialData() any {
	return QuoteData{}
}

var _ models.WidgetActor = (*QuoteService)(nil)
