package docker

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const DockerWidgetTypeString = "docker"

var DockerMeta = models.WidgetServiceMeta{
	TypeString:            DockerWidgetTypeString,
	DisplayName:           "Docker Containers",
	Description:           "Monitors and displays the status of your Docker containers.",
	DataType:              reflect.TypeOf(DockerData{}),
	ServiceFactory:        func() models.WidgetActor { return &DockerService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "brand-docker",
	StylesheetPath:        "docker/docker.css",
}

func init() {
	models.RegisterWidgetType(DockerMeta)
}

type DockerService struct {
	app.BaseActor
	Data DockerData
}

func (s *DockerService) GetMeta() models.WidgetServiceMeta { return DockerMeta }

// --- Actor Implementation ---

func (s *DockerService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, DockerMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(DockerData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *DockerService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(DockerData); ok {
			renderData = d
		}
	}
	return DockerWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *DockerService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *DockerService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("sock_path", s.Data.SockPath).Msg("Fetching Docker containers")

	containers, err := fetchDockerContainers(
		s.Data.SockPath,
		s.Data.HideByDefault,
		s.Data.RunningOnly,
		s.Data.FormatContainerNames,
	)

	if err != nil {
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	containers.sortByStateIconThenTitle()
	s.Data.Containers = containers
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return DockerData{
		SockPath:             "/var/run/docker.sock",
		RunningOnly:          false,
		HideByDefault:        false,
		FormatContainerNames: true,
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(DockerData)
	return []models.FormField{
		{
			Name:         "sock_path",
			Label:        "Docker Socket Path",
			Type:         "text",
			DefaultValue: d.SockPath,
			HelpText:     "The path to the docker.sock file.",
		},
		{
			Name:         "running_only",
			Label:        "Show Running Containers Only",
			Type:         "checkbox",
			DefaultValue: d.RunningOnly,
		},
		{
			Name:         "hide_by_default",
			Label:        "Hide Containers by Default",
			Type:         "checkbox",
			DefaultValue: d.HideByDefault,
			HelpText:     "Only show containers with the 'glance.hide=false' label.",
		},
		{
			Name:         "format_container_names",
			Label:        "Format Container Names",
			Type:         "checkbox",
			DefaultValue: d.FormatContainerNames,
			HelpText:     "Automatically capitalize and replace hyphens/underscores with spaces.",
		},
	}
}

var _ models.WidgetActor = (*DockerService)(nil)
var _ models.WidgetActor = (*DockerService)(nil)
