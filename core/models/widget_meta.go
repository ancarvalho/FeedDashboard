package models

import (
	"reflect"
	"sort"
	"time"
)

type WidgetCustomAction struct {
	Icon         string
	Title        string
	Action       string
	Params       map[string]string
	Class        string
	ShowInView   bool
	ShowInEdit   bool
	DisplayOrder uint
}

type WidgetServiceMeta struct {
	TypeString            string
	DisplayName           string
	Description           string
	DataType              reflect.Type
	ServiceFactory        func() WidgetActor
	ConfigFieldsFn        func(currentData_any any) []FormField
	InitialDataFn         func() any
	DefaultUpdateInterval time.Duration
	DefaultGridColSpan    uint8
	IconName              string
	ScriptPath            string `json:"script_path,omitempty"`
	StylesheetPath        string `json:"stylesheet_path,omitempty"`
	IsLayout              bool   `json:"is_layout,omitempty"`
	CustomActions         []WidgetCustomAction
	DisabledActions       []string // "collapse", "fullscreen", "refresh", "configure", "delete"
	DisabledActionsMap    map[string]bool
}

var widgetRegistry = make(map[string]WidgetServiceMeta)

func RegisterWidgetType(meta WidgetServiceMeta) {
	if meta.DisabledActionsMap == nil {
		meta.DisabledActionsMap = make(map[string]bool)
		for _, action := range meta.DisabledActions {
			meta.DisabledActionsMap[action] = true
		}
	}
	widgetRegistry[meta.TypeString] = meta
}

func GetWidgetMeta(typeString string) (WidgetServiceMeta, bool) {
	meta, exists := widgetRegistry[typeString]
	return meta, exists
}

func GetAllWidgetMetas() []WidgetServiceMeta {
	metas := make([]WidgetServiceMeta, 0, len(widgetRegistry))
	for _, meta := range widgetRegistry {
		metas = append(metas, meta)
	}

	sort.Slice(metas, func(i, j int) bool {
		return metas[i].DisplayName < metas[j].DisplayName
	})

	return metas
}
