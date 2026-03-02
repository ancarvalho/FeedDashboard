package calendar

import (
	"FeedDashboard/app"
	"FeedDashboard/models"
	"FeedDashboard/utils"
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/a-h/templ"
)

type CalendarEventData struct {
	ID          string `json:"id"`
	Date        string `json:"date"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	IsAllDay    bool   `json:"is_all_day"`
	StartTime   string `json:"start_time,omitempty"`
	EndTime     string `json:"end_time,omitempty"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type CalendarData struct {
	DisplayedMonth int                 `json:"displayed_month" db:"displayed_month"`
	DisplayedYear  int                 `json:"displayed_year" db:"displayed_year"`
	Events         []CalendarEventData `json:"events" db:"events"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

const (
	CalendarWidgetTypeString = "calendar"
)

var CalendarMeta = models.WidgetServiceMeta{
	TypeString:            CalendarWidgetTypeString,
	DisplayName:           "Calendar",
	Description:           "A monthly calendar to view and manage events.",
	DataType:              reflect.TypeOf(CalendarData{}),
	ServiceFactory:        func() models.WidgetActor { return &CalendarService{} },
	ConfigFieldsFn:        func(any) []models.FormField { return []models.FormField{} },
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    1,
	IconName:              "calendar-event",
	StylesheetPath:        "calendar/calendar.css",
}

func init() { models.RegisterWidgetType(CalendarMeta) }

type CalendarService struct {
	app.BaseActor
	Data CalendarData
}

func (s *CalendarService) GetMeta() models.WidgetServiceMeta { return CalendarMeta }

// --- Actor Implementation ---

func (s *CalendarService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, CalendarMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(CalendarData)
	}
	return nil
}

func (s *CalendarService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(CalendarData); ok {
			renderData = d
		}
	}
	return CalendarWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *CalendarService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

func (s *CalendarService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "prev_month", "next_month", "today":
		currentTime := time.Date(s.Data.DisplayedYear, time.Month(s.Data.DisplayedMonth), 1, 0, 0, 0, 0, time.UTC)
		if payload.Action == "prev_month" {
			currentTime = currentTime.AddDate(0, -1, 0)
		} else if payload.Action == "next_month" {
			currentTime = currentTime.AddDate(0, 1, 0)
		} else {
			currentTime = time.Now().UTC()
		}
		s.Data.DisplayedYear = currentTime.Year()
		s.Data.DisplayedMonth = int(currentTime.Month())

		if err := s.saveAndSortEvents(ctx, &s.Data); err != nil {
			return nil, err
		}
		comp, _ := s.Render(ctx, nil, nil)
		return &models.InteractionResponse{Component: comp}, nil

	case "get_event_form":
		date := payload.Params["date"]
		eventID := payload.Params["eventID"]
		var event CalendarEventData
		event.Date = date
		found := false
		if eventID != "" {
			for _, e := range s.Data.Events {
				if e.ID == eventID {
					event = e
					found = true
					break
				}
			}
			if !found {
				return nil, errors.New("event not found")
			}
		}

		title := "Add New Event"
		if found {
			title = "Edit Event"
		}
		return &models.InteractionResponse{
			Component:    EventForm(s.Config.ID, event),
			Event:        "openModal",
			EventPayload: title,
		}, nil

	case "view_day_events":
		date := payload.Params["date"]
		var eventsForDay []CalendarEventData
		for _, e := range s.Data.Events {
			if e.Date == date {
				eventsForDay = append(eventsForDay, e)
			}
		}
		return &models.InteractionResponse{
			Component:    DayEventsView(s.Config.ID, date, eventsForDay),
			Event:        "openModal",
			EventPayload: "Events for " + date,
		}, nil

	case "save_event":
		event := CalendarEventData{
			ID:          payload.Params["id"],
			Date:        payload.Params["date"],
			Title:       strings.TrimSpace(payload.Params["title"]),
			Description: strings.TrimSpace(payload.Params["description"]),
		}
		if event.Title == "" {
			return nil, errors.New("title cannot be empty")
		}

		if event.ID == "" {
			event.ID = utils.NewID()
			s.Data.Events = append(s.Data.Events, event)
		} else {
			found := false
			for i, e := range s.Data.Events {
				if e.ID == event.ID {
					s.Data.Events[i] = event
					found = true
					break
				}
			}
			if !found {
				return nil, errors.New("event to update not found")
			}
		}

		if err := s.saveAndSortEvents(ctx, &s.Data); err != nil {
			return nil, err
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		return &models.InteractionResponse{
			ToastMessage: "Event Saved",
			Event:        "closeModal",
		}, nil

	case "delete_event":
		eventID := payload.Params["eventID"]
		if eventID == "" {
			return nil, errors.New("event ID is required for deletion")
		}

		found := false
		var newEvents []CalendarEventData
		for _, e := range s.Data.Events {
			if e.ID == eventID {
				found = true
			} else {
				newEvents = append(newEvents, e)
			}
		}
		if !found {
			return nil, errors.New("event to delete not found")
		}
		s.Data.Events = newEvents
		if err := s.saveAndSortEvents(ctx, &s.Data); err != nil {
			return nil, err
		}

		// Re-render the day events view instead of closing modal
		date := payload.Params["date"]
		var eventsForDay []CalendarEventData
		for _, e := range s.Data.Events {
			if e.Date == date {
				eventsForDay = append(eventsForDay, e)
			}
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		return &models.InteractionResponse{
			Component:    DayEventsView(s.Config.ID, date, eventsForDay),
			ToastMessage: "Event deleted",
		}, nil

	default:
		return nil, fmt.Errorf("unhandled interaction: %s", payload.Action)
	}
}

func (s *CalendarService) saveAndSortEvents(ctx context.Context, calData *CalendarData) error {
	sort.Slice(calData.Events, func(i, j int) bool { return calData.Events[i].Date < calData.Events[j].Date })
	// Use generated save
	configID := s.Config.SpecificConfigID

	return calData.Save(ctx, s.Store, configID)
}

func getInitialData() any {
	now := time.Now().UTC()
	return CalendarData{
		DisplayedMonth: int(now.Month()),
		DisplayedYear:  now.Year(),
		Events:         []CalendarEventData{},
	}
}

var _ models.WidgetActor = (*CalendarService)(nil)
