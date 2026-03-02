package releases

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

type releaseSource string

const (
	releaseSourceCodeberg  releaseSource = "codeberg"
	releaseSourceGithub    releaseSource = "github"
	releaseSourceGitlab    releaseSource = "gitlab"
	releaseSourceDockerHub releaseSource = "dockerhub"
)

func (rs releaseSource) getUrl() string {
	switch rs {
	case releaseSourceCodeberg:
		return "codeberg.org"
	case releaseSourceGithub:
		return "github.com"
	case releaseSourceGitlab:
		return "gitlab.com"
	case releaseSourceDockerHub:
		return "hub.docker.com"
	default:
		return ""
	}
}

type appRelease struct {
	Source       releaseSource
	Name         string
	Version      string
	NotesUrl     string
	TimeReleased int64
	Downvotes    int
}

type releaseRequest struct {
	IncludePreleases bool
	Repository       string
	source           releaseSource
	token            *string
}

func parseRepositoryLine(line string) (*releaseRequest, error) {
	req := &releaseRequest{}
	parts := strings.SplitN(line, ":", 2)

	if len(parts) == 1 {
		req.source = releaseSourceGithub
		req.Repository = parts[0]
	} else {
		req.Repository = parts[1]
		switch parts[0] {
		case string(releaseSourceGithub):
			req.source = releaseSourceGithub
		case string(releaseSourceGitlab):
			req.source = releaseSourceGitlab
		case string(releaseSourceDockerHub):
			req.source = releaseSourceDockerHub
		case string(releaseSourceCodeberg):
			req.source = releaseSourceCodeberg
		default:
			return nil, fmt.Errorf("invalid source: %s", parts[0])
		}
	}

	if strings.TrimSpace(req.Repository) == "" {
		return nil, errors.New("repository path cannot be empty")
	}

	return req, nil
}

func fetchLatestReleases(requests []*releaseRequest) ([]appRelease, error) {
	processor := func(ctx context.Context, idx int, req *releaseRequest) (appRelease, error) {
		release, err := fetchLatestReleaseTask(ctx, req)
		if err != nil {
			return appRelease{}, err
		}
		return *release, nil
	}
	results, errs := utils.NewParallelManager[*releaseRequest, appRelease]().
		WithInputs(requests).
		WithProcessor(processor).
		WithMaxWorkers(10).
		Execute(context.Background())

	var releases []appRelease
	var fetchErrors []string
	for i, err := range errs {
		if err != nil {
			slog.Warn("Failed to fetch release", "repo", requests[i].Repository, "error", err)
			fetchErrors = append(fetchErrors, err.Error())
		} else {
			releases = append(releases, results[i])
		}
	}
	sort.Slice(releases, func(i, j int) bool {
		return releases[i].TimeReleased > releases[j].TimeReleased
	})
	if len(fetchErrors) > 0 {
		if len(releases) == 0 {
			return nil, errors.New(strings.Join(fetchErrors, "; "))
		}
		return releases, fmt.Errorf("partial content: %s", strings.Join(fetchErrors, "; "))
	}
	return releases, nil
}

func fetchLatestReleaseTask(ctx context.Context, request *releaseRequest) (*appRelease, error) {
	switch request.source {
	case releaseSourceGithub:
		return fetchLatestGithubRelease(ctx, request)
	case releaseSourceDockerHub:
		return fetchLatestDockerHubRelease(ctx, request)
	case releaseSourceGitlab:
		return fetchLatestGitLabRelease(ctx, request)
	case releaseSourceCodeberg:
		return fetchLatestCodebergRelease(ctx, request)
	}
	return nil, errors.New("unsupported source")
}

type githubReleaseResponseJson struct {
	TagName     string `json:"tag_name"`
	PublishedAt string `json:"published_at"`
	HtmlUrl     string `json:"html_url"`
	Reactions   struct {
		Downvotes int `json:"-1"`
	} `json:"reactions"`
}

func fetchLatestGithubRelease(ctx context.Context, request *releaseRequest) (*appRelease, error) {
	var requestURL string
	if !request.IncludePreleases {
		requestURL = fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", request.Repository)
	} else {
		requestURL = fmt.Sprintf("https://api.github.com/repos/%s/releases", request.Repository)
	}

	headers := http.Header{}
	if request.token != nil {
		headers.Add("Authorization", "Bearer "+(*request.token))
	}

	if !request.IncludePreleases {
		decoder := func(idx int, resp *http.Response) (githubReleaseResponseJson, error) {
			var r githubReleaseResponseJson
			err := json.NewDecoder(resp.Body).Decode(&r)
			return r, err
		}
		response, err := utils.NewParallelRequestManager[githubReleaseResponseJson, githubReleaseResponseJson]().
			WithURL(requestURL).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
		if err != nil {
			return nil, err
		}
		return githubReleaseToAppRelease(request.Repository, response), nil
	}

	decoder := func(idx int, resp *http.Response) ([]githubReleaseResponseJson, error) {
		var r []githubReleaseResponseJson
		err := json.NewDecoder(resp.Body).Decode(&r)
		return r, err
	}
	responses, err := utils.NewParallelRequestManager[[]githubReleaseResponseJson, []githubReleaseResponseJson]().
		WithURL(requestURL).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return nil, err
	}
	if len(responses) == 0 {
		return nil, fmt.Errorf("no releases found for repository %s", request.Repository)
	}
	return githubReleaseToAppRelease(request.Repository, responses[0]), nil
}

func githubReleaseToAppRelease(repo string, gr githubReleaseResponseJson) *appRelease {
	return &appRelease{
		Source:       releaseSourceGithub,
		Name:         repo,
		Version:      normalizeVersionFormat(gr.TagName),
		NotesUrl:     gr.HtmlUrl,
		TimeReleased: parseRFC3339Time(gr.PublishedAt),
		Downvotes:    gr.Reactions.Downvotes,
	}
}

type dockerHubRepositoryTagsResponse struct {
	Results []dockerHubRepositoryTagResponse `json:"results"`
}
type dockerHubRepositoryTagResponse struct {
	Name       string `json:"name"`
	LastPushed string `json:"tag_last_pushed"`
}

func fetchLatestDockerHubRelease(ctx context.Context, request *releaseRequest) (*appRelease, error) {
	nameParts := strings.Split(request.Repository, "/")
	if len(nameParts) > 2 {
		return nil, fmt.Errorf("invalid repository name: %s", request.Repository)
	} else if len(nameParts) == 1 {
		nameParts = []string{"library", nameParts[0]}
	}

	tagParts := strings.SplitN(nameParts[1], ":", 2)
	var requestURL string
	if len(tagParts) == 2 {
		requestURL = fmt.Sprintf("https://hub.docker.com/v2/namespaces/%s/repositories/%s/tags/%s", nameParts[0], tagParts[0], tagParts[1])
	} else {
		requestURL = fmt.Sprintf("https://hub.docker.com/v2/namespaces/%s/repositories/%s/tags", nameParts[0], nameParts[1])
	}

	if len(tagParts) == 1 {
		decoder := func(idx int, resp *http.Response) (dockerHubRepositoryTagsResponse, error) {
			var r dockerHubRepositoryTagsResponse
			err := json.NewDecoder(resp.Body).Decode(&r)
			return r, err
		}
		response, err := utils.NewParallelRequestManager[dockerHubRepositoryTagsResponse, dockerHubRepositoryTagsResponse]().
			WithURL(requestURL).WithDecoder(decoder).ExecuteSingle(ctx)
		if err != nil {
			return nil, err
		}
		if len(response.Results) == 0 {
			return nil, fmt.Errorf("no tags found for repository: %s", request.Repository)
		}
		return dockerTagToAppRelease(nameParts, tagParts, &response.Results[0])
	}

	decoder := func(idx int, resp *http.Response) (dockerHubRepositoryTagResponse, error) {
		var r dockerHubRepositoryTagResponse
		err := json.NewDecoder(resp.Body).Decode(&r)
		return r, err
	}
	tag, err := utils.NewParallelRequestManager[dockerHubRepositoryTagResponse, dockerHubRepositoryTagResponse]().
		WithURL(requestURL).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return nil, err
	}
	return dockerTagToAppRelease(nameParts, tagParts, &tag)
}

func dockerTagToAppRelease(nameParts, tagParts []string, tag *dockerHubRepositoryTagResponse) (*appRelease, error) {
	var repo, displayName, notesURL string
	if len(tagParts) == 1 {
		repo = nameParts[1]
	} else {
		repo = tagParts[0]
	}
	if nameParts[0] == "library" {
		displayName = repo
		notesURL = fmt.Sprintf("https://hub.docker.com/_/%s/tags?name=%s", repo, tag.Name)
	} else {
		displayName = nameParts[0] + "/" + repo
		notesURL = fmt.Sprintf("https://hub.docker.com/r/%s/tags?name=%s", displayName, tag.Name)
	}
	return &appRelease{
		Source:       releaseSourceDockerHub,
		NotesUrl:     notesURL,
		Name:         displayName,
		Version:      tag.Name,
		TimeReleased: parseRFC3339Time(tag.LastPushed),
	}, nil
}

type gitlabReleaseResponseJson struct {
	TagName    string `json:"tag_name"`
	ReleasedAt string `json:"released_at"`
	Links      struct {
		Self string `json:"self"`
	} `json:"_links"`
}

func fetchLatestGitLabRelease(ctx context.Context, request *releaseRequest) (*appRelease, error) {
	requestURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/releases/permalink/latest", url.QueryEscape(request.Repository))
	headers := http.Header{}
	if request.token != nil {
		headers.Add("PRIVATE-TOKEN", *request.token)
	}
	decoder := func(idx int, resp *http.Response) (gitlabReleaseResponseJson, error) {
		var r gitlabReleaseResponseJson
		err := json.NewDecoder(resp.Body).Decode(&r)
		return r, err
	}
	response, err := utils.NewParallelRequestManager[gitlabReleaseResponseJson, gitlabReleaseResponseJson]().
		WithURL(requestURL).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return nil, err
	}
	return &appRelease{
		Source:       releaseSourceGitlab,
		Name:         request.Repository,
		Version:      normalizeVersionFormat(response.TagName),
		NotesUrl:     response.Links.Self,
		TimeReleased: parseRFC3339Time(response.ReleasedAt),
	}, nil
}

type codebergReleaseResponseJson struct {
	TagName     string `json:"tag_name"`
	PublishedAt string `json:"published_at"`
	HtmlUrl     string `json:"html_url"`
}

func fetchLatestCodebergRelease(ctx context.Context, request *releaseRequest) (*appRelease, error) {
	requestURL := fmt.Sprintf("https://codeberg.org/api/v1/repos/%s/releases/latest", request.Repository)
	decoder := func(idx int, resp *http.Response) (codebergReleaseResponseJson, error) {
		var r codebergReleaseResponseJson
		err := json.NewDecoder(resp.Body).Decode(&r)
		return r, err
	}
	response, err := utils.NewParallelRequestManager[codebergReleaseResponseJson, codebergReleaseResponseJson]().
		WithURL(requestURL).WithDecoder(decoder).ExecuteSingle(ctx)
	if err != nil {
		return nil, err
	}
	return &appRelease{
		Source:       releaseSourceCodeberg,
		Name:         request.Repository,
		Version:      normalizeVersionFormat(response.TagName),
		NotesUrl:     response.HtmlUrl,
		TimeReleased: parseRFC3339Time(response.PublishedAt),
	}, nil
}

var versionRegex = regexp.MustCompile(`[0-9]{1,4}\.[0-9]{1,4}\.?[0-9]{0,4}`)

func normalizeVersionFormat(version string) string {
	if match := versionRegex.FindString(version); match != "" {
		return "v" + match
	}
	return version
}

func parseRFC3339Time(timeStr string) int64 {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return 0
	}
	return t.Unix()
}
