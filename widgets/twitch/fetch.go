package twitch

import (
	"context"
	"FeedDashboard/utils"
	"net/http"

	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	twitchGqlEndpoint      = "https://gql.twitch.tv/gql"
	twitchGqlClientId      = "kimne78kx3ncx6brgo4mv6wki5h1ko"
	twitchGqlClientVersion = "959efafc-ea7c-4fa7-a349-0661b6997f05"
)

type topGamesResponse struct {
	Data struct {
		DirectoriesWithTags struct {
			Edges []struct {
				Node apiCategoryInfo `json:"node"`
			} `json:"edges"`
		} `json:"directoriesWithTags"`
	} `json:"data"`
}

type apiCategoryInfo struct {
	Slug         string `json:"name"`
	DisplayName  string `json:"displayName"`
	AvatarUrl    string `json:"avatarURL"`
	ViewersCount int    `json:"viewersCount"`
	Tags         []struct {
		Name string `json:"tagName"`
	} `json:"tags"`
	GameReleaseDate string `json:"originalReleaseDate"`
}

func fetchTopGames(ctx context.Context, data TwitchData) ([]CategoryInfo, error) {
	exclude := strings.Split(data.ExcludeGames, ",")
	limit := data.Limit + len(exclude)
	body := fmt.Sprintf(`[{"operationName":"BrowsePage_AllDirectories","variables":{"limit":%d,"options":{"sort":"VIEWER_COUNT","tags":[]}},"extensions":{"persistedQuery":{"version":1,"sha256Hash":"2f67f71ba89f3c0ed26a141ec00da1defecb2303595f5cda4298169549783d9e"}}}]`, limit)

	req, err := http.NewRequest("POST", twitchGqlEndpoint, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Add("client-id", twitchGqlClientId)
	req.Header.Add("client-version", twitchGqlClientVersion)
	req.Header.Add("origin", "https://www.twitch.tv")
	req.Header.Add("referrer", "https://www.twitch.tv")

	decoder := func(index int, resp *http.Response) ([]topGamesResponse, error) {
		var apiResp []topGamesResponse
		err := json.NewDecoder(resp.Body).Decode(&apiResp)
		return apiResp, err
	}

	transformer := func(index int, decoded []topGamesResponse) ([]CategoryInfo, error) {
		if len(decoded) == 0 {
			return nil, fmt.Errorf("no categories found in API response")
		}

		edges := decoded[0].Data.DirectoriesWithTags.Edges
		categories := make([]CategoryInfo, 0, len(edges))
		for _, edge := range edges {
			if slices.Contains(exclude, edge.Node.Slug) {
				continue
			}

			apiCat := edge.Node
			cat := CategoryInfo{
				Slug:         utils.Slugify(apiCat.Slug),
				Name:         apiCat.DisplayName,
				AvatarUrl:    strings.Replace(apiCat.AvatarUrl, "285x380", "144x192", 1),
				ViewersCount: apiCat.ViewersCount,
			}

			if len(apiCat.Tags) > 2 {
				apiCat.Tags = apiCat.Tags[:2]
			}
			for _, tag := range apiCat.Tags {
				cat.Tags = append(cat.Tags, struct {
					Name string "json:\"name\""
				}{Name: tag.Name})
			}

			if releaseDate, err := time.Parse("2006-01-02T15:04:05Z", apiCat.GameReleaseDate); err == nil {
				if time.Since(releaseDate) < 14*24*time.Hour {
					cat.IsNew = true
				}
			}
			categories = append(categories, cat)
		}

		if len(categories) > data.Limit {
			categories = categories[:data.Limit]
		}
		return categories, nil
	}

	return utils.
		NewParallelRequestManager[[]topGamesResponse, []CategoryInfo]().
		WithRequest(req).
		WithDecoder(decoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}
