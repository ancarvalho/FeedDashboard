package releases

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

const ReleasesWidgetTypeString = "releases"

var ReleasesMeta = models.WidgetServiceMeta{
	TypeString:            ReleasesWidgetTypeString,
	DisplayName:           "Releases",
	Description:           "Tracks new releases from GitHub, GitLab, and more.",
	DataType:              reflect.TypeOf(ReleasesData{}),
	ServiceFactory:        func() models.WidgetActor { return &ReleasesService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 2 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "tag",
	StylesheetPath:        "releases/releases.css",
}

func init() {
	models.RegisterWidgetType(ReleasesMeta)
}

type ReleasesService struct {
	app.BaseActor
	Data ReleasesData
}

func (s *ReleasesService) GetMeta() models.WidgetServiceMeta { return ReleasesMeta }

func (s *ReleasesService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ReleasesMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ReleasesData)
	}
	return nil
}

func (s *ReleasesService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(ReleasesData); ok {
			renderData = d
		}
	}
	return ReleasesWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *ReleasesService) UpdateConfig(ctx context.Context, config models.WidgetConfig) error {
	s.Config = config
	return nil
}

func (s *ReleasesService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.RepositoriesText = utils.RemoveDuplicateWithLineAggregatedAsString(formData["repositories_text"])
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	s.Data.GithubToken = formData["github_token"]
	s.Data.GitlabToken = formData["gitlab_token"]
	s.Data.ShowSourceIcon = formData["show_source_icon"] == "true" || formData["show_source_icon"] == "on"
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *ReleasesService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *ReleasesService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("widget_id", s.Config.ID).Msg("Fetching latest releases")
	lines := strings.Split(s.Data.RepositoriesText, "\n")
	repos := make([]*releaseRequest, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		req, err := parseRepositoryLine(trimmed)
		if err != nil {
			continue
		}
		if req.source == releaseSourceGithub && s.Data.GithubToken != "" {
			req.token = &s.Data.GithubToken
		} else if req.source == releaseSourceGitlab && s.Data.GitlabToken != "" {
			req.token = &s.Data.GitlabToken
		}
		repos = append(repos, req)
	}
	releases, err := fetchLatestReleases(repos)
	if err != nil {
		s.Logger.Warn().Err(err).Str("widget_id", s.Config.ID).Msg("Partial or full error fetching releases")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
	} else {
		s.Data.FetchError = ""
	}
	if len(releases) > s.Data.Limit {
		releases = releases[:s.Data.Limit]
	}
	s.Data.Releases = make([]ReleaseInfo, len(releases))
	for i, r := range releases {
		s.Data.Releases[i] = ReleaseInfo{
			Source:        string(r.Source),
			SourceIconURL: fmt.Sprintf("https://icons.duckduckgo.com/ip3/%s.ico", r.Source.getUrl()),
			Name:          r.Name, Version: r.Version, NotesUrl: r.NotesUrl, TimeReleased: r.TimeReleased, Downvotes: r.Downvotes,
		}
	}
	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return ReleasesData{Limit: 10, CollapseAfter: 5, ShowSourceIcon: true, RepositoriesText: "github:gorilla/mux\ngitlab:gitlab-org/gitlab"}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(ReleasesData)
	return []models.FormField{
		{
			Name:         "repositories_text",
			Label:        "Repositories (one per line)",
			Type:         "textarea",
			Rows:         8,
			Required:     true,
			DefaultValue: d.RepositoriesText,
			HelpText:     "Format: [source:]owner/repo. Default source is github.",
		},
		{Name: "limit", Label: "Fetch Limit", Type: "number", DefaultValue: d.Limit},
		{Name: "collapse_after", Label: "Collapse After", Type: "number", DefaultValue: d.CollapseAfter, HelpText: "Shows a 'More' button after this many items. -1 to disable."},
		{Name: "github_token", Label: "GitHub API Token (Optional)", Type: "password", DefaultValue: d.GithubToken, HelpText: "For private repos or to increase rate limits."},
		{Name: "gitlab_token", Label: "GitLab API Token (Optional)", Type: "password", DefaultValue: d.GitlabToken},
		{Name: "show_source_icon", Label: "Show Source Icon", Type: "checkbox", DefaultValue: d.ShowSourceIcon},
	}
}

var _ models.WidgetActor = (*ReleasesService)(nil)
