package repository

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const RepositoryWidgetTypeString = "repository"

var RepositoryMeta = models.WidgetServiceMeta{
	TypeString:            RepositoryWidgetTypeString,
	DisplayName:           "Repository",
	Description:           "Displays a summary of a GitHub or Gitlab repository's activity.",
	DataType:              reflect.TypeOf(RepositoryData{}),
	ServiceFactory:        func() models.WidgetActor { return &RepositoryService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 *60,
	DefaultGridColSpan:    1,
	IconName:              "brand-git",
	StylesheetPath:        "repository/repository.css",
}

func init() {
	models.RegisterWidgetType(RepositoryMeta)
}

type RepositoryService struct {
	app.BaseActor
	Data RepositoryData
}

func (s *RepositoryService) GetMeta() models.WidgetServiceMeta { return RepositoryMeta }

// --- Actor Implementation ---

func (s *RepositoryService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, RepositoryMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(RepositoryData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *RepositoryService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(RepositoryData); ok {
			renderData = d
		}
	}
	return RepositoryWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *RepositoryService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *RepositoryService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("repo", s.Data.RepositoryIdentifier).Msg("Fetching repository details")

	fetchedData, err := fetchRepositoryDetails(ctx, s.Data)
	if err != nil {
		s.Logger.Warn().Err(err).Str("repo", s.Data.RepositoryIdentifier).Msg("Error fetching repository details")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	s.Data = fetchedData
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()
	s.SetLastFetchTime(s.Data.LastFetchedAt)

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return RepositoryData{
		PullRequestsLimit:    3,
		IssuesLimit:          3,
		CommitsLimit:         5,
		RepositoryIdentifier: "github:bitcoin/bitcoin",
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(RepositoryData)
	return []models.FormField{
		{
			Name:         "repository_identifier",
			Label:        "Repository",
			Type:         "text",
			Required:     true,
			DefaultValue: d.RepositoryIdentifier,
			Placeholder:  "github:owner/repo or gitlab:owner/repo",
			HelpText:     "Default provider is GitHub if not specified.",
		},
		{
			Name:         "github_token",
			Label:        "GitHub API Token (Optional)",
			Type:         "password",
			DefaultValue: d.GithubToken,
		},
		{
			Name:         "gitlab_token",
			Label:        "GitLab API Token (Optional)",
			Type:         "password",
			DefaultValue: d.GitlabToken,
		},
		{Name: "pull_requests_limit", Label: "Open PRs/MRs to show", Type: "number", DefaultValue: d.PullRequestsLimit},
		{Name: "issues_limit", Label: "Open Issues to show", Type: "number", DefaultValue: d.IssuesLimit},
		{Name: "commits_limit", Label: "Recent Commits to show", Type: "number", DefaultValue: d.CommitsLimit},
	}
}

var _ models.WidgetActor = (*RepositoryService)(nil)
