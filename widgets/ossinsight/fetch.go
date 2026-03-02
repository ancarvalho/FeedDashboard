package ossinsight

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"net/http"
	"net/url"
	"strconv"
)

type apiResponse struct {
	Data struct {
		Rows []json.RawMessage `json:"rows"`
	} `json:"data"`
}

func fetchDataFromApi(ctx context.Context, data OssInsightData) ([]Repository, error) {
	requestURL := "https://api.ossinsight.io/v1/trends/repos/"
	query := url.Values{}
	if data.Period != "" {
		query.Set("period", data.Period)
	}
	if data.Language != "" {
		query.Set("language", data.Language)
	}
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	jsonDecoder := func(index int, resp *http.Response) (apiResponse, error) {
		var apiResp apiResponse
		err := json.NewDecoder(resp.Body).Decode(&apiResp)
		return apiResp, err
	}

	transformer := func(index int, apiResp apiResponse) ([]Repository, error) {
		repos := make([]Repository, 0, len(apiResp.Data.Rows))
		for _, row := range apiResp.Data.Rows {
			var r struct {
				RepoID            string `json:"repo_id"`
				RepoName          string `json:"repo_name"`
				PrimaryLanguage   string `json:"primary_language"`
				Description       string `json:"description"`
				Stars             string `json:"stars"`
				Forks             string `json:"forks"`
				ContributorLogins string `json:"contributor_logins"`
			}
			if err := json.Unmarshal(row, &r); err != nil {
				continue
			}

			stars, _ := strconv.Atoi(r.Stars)
			forks, _ := strconv.Atoi(r.Forks)

			repos = append(repos, Repository{
				RepoID:            r.RepoID,
				RepoName:          r.RepoName,
				PrimaryLanguage:   r.PrimaryLanguage,
				Description:       r.Description,
				Stars:             stars,
				Forks:             forks,
				ContributorLogins: r.ContributorLogins,
			})
		}

		if data.Limit > 0 && len(repos) > data.Limit {
			return repos[:data.Limit], nil
		}
		return repos, nil
	}

	return utils.NewParallelRequestManager[apiResponse, []Repository]().
		WithURL(requestURL).
		WithDecoder(jsonDecoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}
