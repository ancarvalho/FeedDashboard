package reddit

import (
	"context"
	"FeedDashboard/utils"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strconv"
)

type apiResponse struct {
	Data struct {
		Children []struct {
			Data struct {
				Title     string  `json:"title"`
				Upvotes   int     `json:"ups"`
				Url       string  `json:"url"`
				Time      float64 `json:"created_utc"`
				Domain    string  `json:"domain"`
				Permalink string  `json:"permalink"`
				Stickied  bool    `json:"stickied"`
				IsSelf    bool    `json:"is_self"`
				Thumbnail string  `json:"thumbnail"`
			} `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

func fetchSubredditPosts(ctx context.Context, data RedditData) (*RedditData, error) {
	baseURL := "https://www.reddit.com"
	query := url.Values{}
	query.Set("limit", strconv.Itoa(data.Limit))

	if data.SortBy == "top" {
		query.Set("t", data.TopPeriod)
	}
	requestURL := fmt.Sprintf("%s/r/%s/%s.json?%s", baseURL, data.Subreddit, data.SortBy, query.Encode())

	jsonDecoder := func(index int, resp *http.Response) (apiResponse, error) {
		var apiResp apiResponse
		err := json.NewDecoder(resp.Body).Decode(&apiResp)
		return apiResp, err
	}

	transformer := func(index int, apiResp apiResponse) (*RedditData, error) {
		if len(apiResp.Data.Children) == 0 {
			return nil, fmt.Errorf("no posts found in r/%s", data.Subreddit)
		}

		posts := make([]PostInfo, 0, len(apiResp.Data.Children))
		for _, child := range apiResp.Data.Children {
			postData := child.Data
			if postData.Stickied {
				continue
			}

			post := PostInfo{
				Title:           html.UnescapeString(postData.Title),
				DiscussionUrl:   "https://www.reddit.com" + postData.Permalink,
				TargetUrlDomain: postData.Domain,
				Score:           postData.Upvotes,
				TimePosted:      int64(postData.Time),
			}

			if postData.Thumbnail != "" && postData.Thumbnail != "self" && postData.Thumbnail != "default" && postData.Thumbnail != "nsfw" {
				post.ThumbnailUrl = html.UnescapeString(postData.Thumbnail)
			}

			if !postData.IsSelf {
				post.TargetUrl = postData.Url
			}
			posts = append(posts, post)
		}

		data.Posts = posts
		return &data, nil
	}

	updatedData, err := utils.
		NewParallelRequestManager[apiResponse, *RedditData]().
		WithURL(requestURL).
		SetDefaultHeaders().
		WithDecoder(jsonDecoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)

	if err != nil {
		return nil, err
	}
	return updatedData, nil
}
