package changedetection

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

const ChangeDetectionWidgetTypeString = "change_detection"

var ChangeDetectionMeta = models.WidgetServiceMeta{
	TypeString:            ChangeDetectionWidgetTypeString,
	DisplayName:           "Change Detection",
	Description:           "Monitors websites for changes using a changedetection.io instance.",
	DataType:              reflect.TypeOf(ChangeDetectionData{}),
	ServiceFactory:        func() models.WidgetActor { return &ChangeDetectionService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Hour,
	DefaultGridColSpan:    2,
	ScriptPath:            "changedetection/change_detection.js",
	StylesheetPath:        "changedetection/change_detection.css",
	IconName:              "cloud-search",
}

func init() {
	models.RegisterWidgetType(ChangeDetectionMeta)
}

type ChangeDetectionService struct {
	app.BaseActor
	Data ChangeDetectionData
}

func (s *ChangeDetectionService) GetMeta() models.WidgetServiceMeta { return ChangeDetectionMeta }

// --- Actor Implementation ---

func (s *ChangeDetectionService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ChangeDetectionMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ChangeDetectionData)
	}
	return nil
}

func (s *ChangeDetectionService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(ChangeDetectionData); ok {
			renderData = d
		}
	}
	return ChangeDetectionWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *ChangeDetectionService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.InstanceURL = formData["instance_url"]
	s.Data.Token = formData["token"]
	s.Data.WatchUUIDs = utils.RemoveDuplicateWithLineAggregatedAsString(formData["watch_uuids"])
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *ChangeDetectionService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *ChangeDetectionService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("instance", s.Data.InstanceURL).Msg("Fetching changes from changedetection.io")

	uuids := strings.Split(s.Data.WatchUUIDs, "\n")
	if len(uuids) == 1 && uuids[0] == "" {
		fetchedUUIDs, err := fetchWatchUUIDs(ctx, s.Data.InstanceURL, s.Data.Token)
		if err != nil {
			s.Data.FetchError = err.Error()
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			return 0, err
		}
		uuids = fetchedUUIDs
	}

	watches, err := fetchWatches(ctx, s.Data.InstanceURL, uuids, s.Data.Token)
	if err != nil {
		s.Data.FetchError = err.Error()
		// Return partial data if available
		if len(watches) > 0 {
			s.Data.Watches = watches
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			// Still return err to log it
			return 0, err
		}
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data.FetchError = ""
	if len(watches) > s.Data.Limit {
		s.Data.Watches = watches[:s.Data.Limit]
	} else {
		s.Data.Watches = watches
	}
	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return ChangeDetectionData{
		InstanceURL:   "https://www.changedetection.io",
		Limit:         10,
		CollapseAfter: 5,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(ChangeDetectionData)
	return []models.FormField{
		{Name: "instance_url", Label: "Instance URL", Type: "url", Required: true, DefaultValue: d.InstanceURL},
		{Name: "token", Label: "API Token", Type: "password", DefaultValue: d.Token, HelpText: "Required for private instances."},
		{Name: "watch_uuids", Label: "Watch UUIDs (one per line)", Type: "textarea", Rows: 4, DefaultValue: d.WatchUUIDs, HelpText: "Leave blank to fetch all watches from the instance."},
		{Name: "limit", Label: "Display Limit", Type: "number", DefaultValue: d.Limit},
		{Name: "collapse_after", Label: "Collapse After # Items", Type: "number", DefaultValue: d.CollapseAfter},
	}
}

var _ models.WidgetActor = (*ChangeDetectionService)(nil)
