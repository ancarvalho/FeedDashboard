package notes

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
	NotesWidgetTypeString = "notes"
)

var NotesMeta = models.WidgetServiceMeta{
	TypeString:            NotesWidgetTypeString,
	DisplayName:           "Notes",
	Description:           "A space for your thoughts and notes.",
	DataType:              reflect.TypeOf(NotesData{}),
	ServiceFactory:        func() models.WidgetActor { return &NotesService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 0,
	DefaultGridColSpan:    1,
	IconName:              "notes",
	StylesheetPath:        "notes/notes.css",
	ScriptPath:            "notes/notes.js",
}

func init() { models.RegisterWidgetType(NotesMeta) }

type NotesService struct {
	app.BaseActor
	Data NotesData
}

func (s *NotesService) GetMeta() models.WidgetServiceMeta { return NotesMeta }

// --- Actor Implementation ---

func (s *NotesService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, NotesMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(NotesData)
	}
	return nil
}

func (s *NotesService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(NotesData); ok {
			renderData = d
		}
	}
	return NotesWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *NotesService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

func (s *NotesService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	var userActionSucceeded bool = false
	var toast string
	switch payload.Action {
	case "save_note":
		noteID := payload.Params["noteID"]
		title := strings.TrimSpace(payload.Params["title"])
		content := strings.TrimSpace(payload.Params["content"])
		if title == "" {
			return nil, fmt.Errorf("note title cannot be empty")
		}
		if noteID == "" || strings.HasPrefix(noteID, "new-") {
			newNote := NoteItem{ID: utils.NewID(), Title: title, Content: content, UpdatedAt: time.Now().Unix()}
			s.Data.Notes = append(s.Data.Notes, newNote)
		} else {
			found := false
			for i, note := range s.Data.Notes {
				if note.ID == noteID {
					s.Data.Notes[i].Title = title
					s.Data.Notes[i].Content = content
					s.Data.Notes[i].UpdatedAt = time.Now().Unix()
					found = true
					break
				}
			}
			if !found {
				return nil, errors.New("note not found")
			}
		}
		userActionSucceeded = true
		toast = "Note saved!"
	case "delete_note":
		noteID := payload.Params["noteID"]
		if noteID == "" {
			return nil, fmt.Errorf("note ID is required for deletion")
		}
		var newNotes []NoteItem
		for _, note := range s.Data.Notes {
			if note.ID != noteID {
				newNotes = append(newNotes, note)
			}
		}
		if len(newNotes) < len(s.Data.Notes) {
			userActionSucceeded = true
			toast = "Note deleted."
		}
		s.Data.Notes = newNotes
	}

	if userActionSucceeded {
		sort.Slice(s.Data.Notes, func(i, j int) bool { return s.Data.Notes[i].UpdatedAt > s.Data.Notes[j].UpdatedAt })

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)
		return &models.InteractionResponse{ToastMessage: toast}, nil
	}
	return nil, nil
}

func getInitialData() any {
	return NotesData{
		Title: "My Notes",
		Notes: []NoteItem{},
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	var d NotesData
	if data, ok := data_any.(NotesData); ok {
		d = data
	} else {
		d = getInitialData().(NotesData)
	}
	return []models.FormField{
		{
			Name:         "title",
			Label:        "Notes Title",
			Type:         "text",
			DefaultValue: d.Title,
			HelpText:     "The title for your notes collection. Leave blank to hide the title.",
		},
	}
}

var _ models.WidgetActor = (*NotesService)(nil)
