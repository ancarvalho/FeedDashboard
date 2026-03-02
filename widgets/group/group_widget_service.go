package group

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const GroupWidgetTypeString = "group"

var GroupMeta = models.WidgetServiceMeta{
	TypeString:         GroupWidgetTypeString,
	DisplayName:        "Group",
	Description:        "A container to group widgets in tabs or a stack.",
	IconName:           "category-plus",
	DataType:           reflect.TypeOf(GroupWidgetData{}),
	ServiceFactory:     func() models.WidgetActor { return &GroupService{} },
	ConfigFieldsFn:     getConfigurationFields,
	InitialDataFn:      getInitialData,
	DefaultGridColSpan: 2,
	IsLayout:           true,
	ScriptPath:         "group/group.js",
	StylesheetPath:     "group/group.css",
}

func init() {
	models.RegisterWidgetType(GroupMeta)
}

type GroupService struct {
	app.BaseActor
	Data GroupWidgetData
}

func (s *GroupService) GetMeta() models.WidgetServiceMeta { return GroupMeta }

// --- Actor Implementation ---

func (s *GroupService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, GroupMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(GroupWidgetData)
	}
	return nil
}

func (s *GroupService) Render(ctx context.Context, data_any any, childWidgets []templ.Component) (templ.Component, error) {
	groupData := s.Data
	if data_any != nil {
		if d, ok := data_any.(GroupWidgetData); ok {
			groupData = d
		}
	}

	config := &s.Config

	// We need child configs for the template
	childConfigs, err := s.Store.GetWidgetConfigsByExistingParentID(ctx, config.ID)
	if err != nil {
		return nil, err
	}

	return GroupWidgetTemplate(config.ID, config.GridColumnSpan, groupData, childConfigs, childWidgets), nil
}

func (s *GroupService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

func getInitialData() any {
	return GroupWidgetData{DisplayMode: "stacked"}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(GroupWidgetData)
	return []models.FormField{
		{
			Name:         "display_mode",
			Label:        "Display Mode",
			Type:         "select",
			DefaultValue: d.DisplayMode,
			Options: []models.FormFieldOptionsItem{
				{Value: "tabs", Label: "Tabs"},
				{Value: "stacked", Label: "Stacked"},
			},
		},
	}
}

var _ models.WidgetActor = (*GroupService)(nil)
