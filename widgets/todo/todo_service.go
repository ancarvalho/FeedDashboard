package todo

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

const (
	ToDoWidgetTypeString = "to_do"
)

var ToDoMeta = models.WidgetServiceMeta{
	TypeString:            ToDoWidgetTypeString,
	DisplayName:           "To-Do List",
	Description:           "A simple checklist for your tasks.",
	DataType:              reflect.TypeOf(ToDoData{}),
	ServiceFactory:        func() models.WidgetActor { return &ToDoService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    1,
	IconName:              "file-pencil",
	ScriptPath:            fmt.Sprintf("%s/todo.js", "todo"),
	StylesheetPath:        fmt.Sprintf("%s/todos.css", "todo"),
	DisabledActions:       []string{"collapse", "fullscreen"},
}

func init() { models.RegisterWidgetType(ToDoMeta) }

type ToDoService struct {
	app.BaseActor
	Data ToDoData
}

func (s *ToDoService) GetMeta() models.WidgetServiceMeta { return ToDoMeta }

// --- Actor Implementation ---

func (s *ToDoService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ToDoMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ToDoData)
	}
	return nil
}

func (s *ToDoService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(ToDoData); ok {
			renderData = d
		}
	}
	return ToDoWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *ToDoService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	// No-op for todo
	return 0, nil
}

func (s *ToDoService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	var userActionSucceeded bool = false

	switch payload.Action {
	case "add_item":
		task := strings.TrimSpace(payload.Params["task"])
		if task == "" {
			return nil, nil
		}
		newItem := ToDoItem{ID: utils.NewID(), Task: task, Completed: false}
		s.Data.Items = append(s.Data.Items, newItem)
		userActionSucceeded = true
	case "toggle_item":
		itemID := payload.Params["itemID"]
		found := false
		for i, item := range s.Data.Items {
			if item.ID == itemID {
				s.Data.Items[i].Completed = !s.Data.Items[i].Completed
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("item not found")
		}
		userActionSucceeded = true
	case "delete_item":
		itemID := payload.Params["itemID"]
		var remainingItems []ToDoItem
		for _, item := range s.Data.Items {
			if item.ID != itemID {
				remainingItems = append(remainingItems, item)
			}
		}
		if len(remainingItems) < len(s.Data.Items) {
			userActionSucceeded = true
		}
		s.Data.Items = remainingItems
	case "delete_completed":
		var activeItems []ToDoItem
		for _, item := range s.Data.Items {
			if !item.Completed {
				activeItems = append(activeItems, item)
			}
		}
		if len(activeItems) < len(s.Data.Items) {
			userActionSucceeded = true
		}
		s.Data.Items = activeItems
	}

	if userActionSucceeded {
		sort.SliceStable(s.Data.Items, func(i, j int) bool {
			return !s.Data.Items[i].Completed && s.Data.Items[j].Completed
		})

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		// Push update to UI via notifier
		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
	}
	return nil, nil
}

func getInitialData() any { return ToDoData{Title: "To-Do List", Items: []ToDoItem{ToDoItem{ID: "buy_bitcoin", Task: "Buy Bitcoin"}}} }

func getConfigurationFields(data_any any) []models.FormField {
	var d ToDoData
	if data, ok := data_any.(ToDoData); ok {
		d = data
	} else {
		d = getInitialData().(ToDoData)
	}
	return []models.FormField{{Name: "title", Label: "List Title", Type: "text", DefaultValue: d.Title}}
}

var _ models.WidgetActor = (*ToDoService)(nil)
