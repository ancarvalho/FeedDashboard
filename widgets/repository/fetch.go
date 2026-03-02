package repository

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func fetchRepositoryDetails(ctx context.Context, data RepositoryData) (RepositoryData, error) {
	source, path, err := parseIdentifier(data.RepositoryIdentifier)
	if err != nil {
		return data, err
	}
	data.Source = source
	data.Path = path

	switch source {
	case "github":
		return fetchGithubRepoDetails(ctx, data)
	case "gitlab":
		return fetchGitlabRepoDetails(ctx, data)
	default:
		return data, fmt.Errorf("unsupported provider: %s", source)
	}
}

type githubRepoResponse struct {
	Name  string `json:"full_name"`
	Stars int    `json:"stargazers_count"`
	Forks int    `json:"forks_count"`
}
type githubTicketsResponse struct {
	Count   int `json:"total_count"`
	Tickets []struct {
		Number    int    `json:"number"`
		CreatedAt string `json:"created_at"`
		Title     string `json:"title"`
	} `json:"items"`
}
type githubCommitResponse struct {
	Sha    string `json:"sha"`
	Commit struct {
		Author struct {
			Name string `json:"name"`
			Date string `json:"date"`
		} `json:"author"`
		Message string `json:"message"`
	} `json:"commit"`
}

func fetchGithubRepoDetails(ctx context.Context, data RepositoryData) (RepositoryData, error) {
	headers := http.Header{}
	if data.GithubToken != "" {
		headers.Add("Authorization", "Bearer "+data.GithubToken)
	}

	type githubJob struct {
		name string
		url  string
	}
	var jobs []githubJob
	jobs = append(jobs, githubJob{name: "repo", url: fmt.Sprintf("https://api.github.com/repos/%s", data.Path)})
	if data.PullRequestsLimit > 0 {
		jobs = append(jobs, githubJob{name: "prs", url: fmt.Sprintf("https://api.github.com/search/issues?q=is:pr+is:open+repo:%s&per_page=%d", data.Path, data.PullRequestsLimit)})
	}
	if data.IssuesLimit > 0 {
		jobs = append(jobs, githubJob{name: "issues", url: fmt.Sprintf("https://api.github.com/search/issues?q=is:issue+is:open+repo:%s&per_page=%d", data.Path, data.IssuesLimit)})
	}
	if data.CommitsLimit > 0 {
		jobs = append(jobs, githubJob{name: "commits", url: fmt.Sprintf("https://api.github.com/repos/%s/commits?per_page=%d", data.Path, data.CommitsLimit)})
	}

	var repoResponse githubRepoResponse
	var repoErr error
	var prsResponse githubTicketsResponse
	var prsErr error
	var issuesResponse githubTicketsResponse
	var issuesErr error
	var commitsResponse []githubCommitResponse
	var commitsErr error

	processor := func(ctx context.Context, index int, job githubJob) (struct{}, error) {
		switch job.name {
		case "repo":
			decoder := func(idx int, r *http.Response) (githubRepoResponse, error) {
				var d githubRepoResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			repoResponse, repoErr = utils.NewParallelRequestManager[githubRepoResponse, githubRepoResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, repoErr
		case "prs":
			decoder := func(idx int, r *http.Response) (githubTicketsResponse, error) {
				var d githubTicketsResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			prsResponse, prsErr = utils.NewParallelRequestManager[githubTicketsResponse, githubTicketsResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, prsErr
		case "issues":
			decoder := func(idx int, r *http.Response) (githubTicketsResponse, error) {
				var d githubTicketsResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			issuesResponse, issuesErr = utils.NewParallelRequestManager[githubTicketsResponse, githubTicketsResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, issuesErr
		case "commits":
			decoder := func(idx int, r *http.Response) ([]githubCommitResponse, error) {
				var d []githubCommitResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			commitsResponse, commitsErr = utils.NewParallelRequestManager[[]githubCommitResponse, []githubCommitResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, commitsErr
		}
		return struct{}{}, nil
	}

	_, _ = utils.NewParallelManager[githubJob, struct{}]().
		WithInputs(jobs).
		WithProcessor(processor).
		Execute(ctx)

	if repoErr != nil {
		return data, fmt.Errorf("could not get github repository details: %w", repoErr)
	}

	var allErrors []string
	if prsErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("prs: %v", prsErr))
	}
	if issuesErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("issues: %v", issuesErr))
	}
	if commitsErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("commits: %v", commitsErr))
	}

	data.Stars = repoResponse.Stars
	data.Forks = repoResponse.Forks
	data.OpenPullRequests = prsResponse.Count
	data.OpenIssues = issuesResponse.Count

	data.PullRequests = make([]Ticket, len(prsResponse.Tickets))
	for i, t := range prsResponse.Tickets {
		data.PullRequests[i] = Ticket{Number: t.Number, CreatedAt: parseRFC3339Time(t.CreatedAt), Title: t.Title}
	}

	data.Issues = make([]Ticket, len(issuesResponse.Tickets))
	for i, t := range issuesResponse.Tickets {
		data.Issues[i] = Ticket{Number: t.Number, CreatedAt: parseRFC3339Time(t.CreatedAt), Title: t.Title}
	}

	data.Commits = make([]Commit, len(commitsResponse))
	for i, c := range commitsResponse {
		data.Commits[i] = Commit{Sha: c.Sha, Author: c.Commit.Author.Name, CreatedAt: parseRFC3339Time(c.Commit.Author.Date), Message: strings.SplitN(c.Commit.Message, "\n", 2)[0]}
	}

	if len(allErrors) > 0 {
		return data, errors.New(strings.Join(allErrors, "; "))
	}

	return data, nil
}

type gitlabProjectResponse struct {
	Path  string `json:"path_with_namespace"`
	Stars int    `json:"star_count"`
	Forks int    `json:"forks_count"`
}
type gitlabMRResponse struct {
	IID       int    `json:"iid"`
	CreatedAt string `json:"created_at"`
	Title     string `json:"title"`
}
type gitlabCommitResponse struct {
	ID         string `json:"id"`
	AuthorName string `json:"author_name"`
	CreatedAt  string `json:"created_at"`
	Title      string `json:"title"`
}

func fetchGitlabRepoDetails(ctx context.Context, data RepositoryData) (RepositoryData, error) {
	headers := http.Header{}
	if data.GitlabToken != "" {
		headers.Add("PRIVATE-TOKEN", data.GitlabToken)
	}

	encodedPath := url.PathEscape(data.Path)

	type gitlabJob struct {
		name string
		url  string
	}
	var jobs []gitlabJob
	jobs = append(jobs, gitlabJob{name: "project", url: fmt.Sprintf("https://gitlab.com/api/v4/projects/%s", encodedPath)})
	if data.PullRequestsLimit > 0 {
		jobs = append(jobs, gitlabJob{name: "mrs", url: fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/merge_requests?state=opened&per_page=%d", encodedPath, data.PullRequestsLimit)})
	}
	if data.IssuesLimit > 0 {
		jobs = append(jobs, gitlabJob{name: "issues", url: fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/issues?state=opened&per_page=%d", encodedPath, data.IssuesLimit)})
	}
	if data.CommitsLimit > 0 {
		jobs = append(jobs, gitlabJob{name: "commits", url: fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/commits?per_page=%d", encodedPath, data.CommitsLimit)})
	}

	var projectResponse gitlabProjectResponse
	var projectErr error
	var mrsResponse []gitlabMRResponse
	var mrsErr error
	var issuesResponse []gitlabMRResponse
	var issuesErr error
	var commitsResponse []gitlabCommitResponse
	var commitsErr error

	processor := func(ctx context.Context, index int, job gitlabJob) (struct{}, error) {
		switch job.name {
		case "project":
			decoder := func(idx int, r *http.Response) (gitlabProjectResponse, error) {
				var d gitlabProjectResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			projectResponse, projectErr = utils.NewParallelRequestManager[gitlabProjectResponse, gitlabProjectResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, projectErr
		case "mrs":
			decoder := func(idx int, r *http.Response) ([]gitlabMRResponse, error) {
				var d []gitlabMRResponse
				total := r.Header.Get("X-Total")
				data.OpenPullRequests, _ = strconv.Atoi(total)
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			mrsResponse, mrsErr = utils.NewParallelRequestManager[[]gitlabMRResponse, []gitlabMRResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, mrsErr
		case "issues":
			decoder := func(idx int, r *http.Response) ([]gitlabMRResponse, error) {
				var d []gitlabMRResponse
				total := r.Header.Get("X-Total")
				data.OpenIssues, _ = strconv.Atoi(total)
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			issuesResponse, issuesErr = utils.NewParallelRequestManager[[]gitlabMRResponse, []gitlabMRResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, issuesErr
		case "commits":
			decoder := func(idx int, r *http.Response) ([]gitlabCommitResponse, error) {
				var d []gitlabCommitResponse
				return d, json.NewDecoder(r.Body).Decode(&d)
			}
			commitsResponse, commitsErr = utils.NewParallelRequestManager[[]gitlabCommitResponse, []gitlabCommitResponse]().
				WithURL(job.url).WithHeaders(headers).WithDecoder(decoder).ExecuteSingle(ctx)
			return struct{}{}, commitsErr
		}
		return struct{}{}, nil
	}

	_, _ = utils.NewParallelManager[gitlabJob, struct{}]().
		WithInputs(jobs).
		WithProcessor(processor).
		Execute(ctx)

	if projectErr != nil {
		return data, fmt.Errorf("could not get gitlab project details: %w", projectErr)
	}

	var allErrors []string
	if mrsErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("mrs: %v", mrsErr))
	}
	if issuesErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("issues: %v", issuesErr))
	}
	if commitsErr != nil {
		allErrors = append(allErrors, fmt.Sprintf("commits: %v", commitsErr))
	}

	data.Stars = projectResponse.Stars
	data.Forks = projectResponse.Forks

	data.PullRequests = make([]Ticket, len(mrsResponse))
	for i, mr := range mrsResponse {
		data.PullRequests[i] = Ticket{Number: mr.IID, CreatedAt: parseRFC3339Time(mr.CreatedAt), Title: mr.Title}
	}

	data.Issues = make([]Ticket, len(issuesResponse))
	for i, issue := range issuesResponse {
		data.Issues[i] = Ticket{Number: issue.IID, CreatedAt: parseRFC3339Time(issue.CreatedAt), Title: issue.Title}
	}

	data.Commits = make([]Commit, len(commitsResponse))
	for i, c := range commitsResponse {
		data.Commits[i] = Commit{Sha: c.ID, Author: c.AuthorName, CreatedAt: parseRFC3339Time(c.CreatedAt), Message: c.Title}
	}

	if len(allErrors) > 0 {
		return data, errors.New(strings.Join(allErrors, "; "))
	}

	return data, nil
}

func parseIdentifier(identifier string) (source, path string, err error) {
	parts := strings.SplitN(identifier, ":", 2)
	if len(parts) == 1 {
		return "github", parts[0], nil
	}
	source, path = parts[0], parts[1]
	if source != "github" && source != "gitlab" {
		return "", "", fmt.Errorf("invalid provider: %s", source)
	}
	if path == "" {
		return "", "", errors.New("repository path cannot be empty")
	}
	return source, path, nil
}

func parseRFC3339Time(timeStr string) int64 {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return 0
	}
	return t.Unix()
}
