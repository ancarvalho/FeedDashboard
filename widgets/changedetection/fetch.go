package changedetection

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
)

type apiUUIDsResponse map[string]interface{}

type apiWatchDetailsResponse struct {
	Title        string `json:"title"`
	URL          string `json:"url"`
	LastChanged  int64  `json:"last_changed"`
	DateCreated  int64  `json:"date_created"`
}

var defaultHTTPClient = &http.Client{Timeout: 30 * time.Second}

func fetchWatchUUIDs(ctx context.Context, instanceURL, token string) ([]string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/api/v1/watch", instanceURL), nil)
	if token != "" {
		req.Header.Add("x-api-key", token)
	}

	decoder := func(index int, resp *http.Response) (apiUUIDsResponse, error) {
		var r apiUUIDsResponse
		err := json.NewDecoder(resp.Body).Decode(&r)
		return r, err
	}

	transformer := func(index int, decoded apiUUIDsResponse) ([]string, error) {
		uuids := make([]string, 0, len(decoded))
		for uuid := range decoded {
			uuids = append(uuids, uuid)
		}
		return uuids, nil
	}

	return utils.NewParallelRequestManager[apiUUIDsResponse, []string]().
		WithRequest(req).
		WithDecoder(decoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}

func fetchWatches(ctx context.Context, instanceURL string, uuids []string, token string) ([]ChangeDetectionWatch, error) {
	if len(uuids) == 0 {
		return []ChangeDetectionWatch{}, nil
	}

	requests := make([]*http.Request, len(uuids))
	for i, uuid := range uuids {
		req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/api/v1/watch/%s", instanceURL, uuid), nil)
		if token != "" {
			req.Header.Add("x-api-key", token)
		}
		requests[i] = req
	}

	processor := func(ctx context.Context, index int, req *http.Request) (apiWatchDetailsResponse, error) {
		var decoded apiWatchDetailsResponse
		resp, err := defaultHTTPClient.Do(req)
		if err != nil {
			return decoded, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return decoded, fmt.Errorf("bad status: %s", resp.Status)
		}
		err = json.NewDecoder(resp.Body).Decode(&decoded)
		return decoded, err
	}

	responses, errs := utils.NewParallelManager[*http.Request, apiWatchDetailsResponse]().
		WithInputs(requests).
		WithProcessor(processor).
		WithMaxWorkers(15).
		Execute(ctx)

	var watches []ChangeDetectionWatch
	var failedCount int
	for i, resp := range responses {
		if errs[i] != nil {
			failedCount++
			slog.Error("Failed to fetch change detection watch", "url", requests[i].URL, "error", errs[i])
			continue
		}

		watch := ChangeDetectionWatch{
			URL:     resp.URL,
		}

		watch.LastChanged = resp.LastChanged
		if resp.LastChanged == 0 {
			watch.LastChanged = resp.DateCreated
		}

		if resp.Title != "" {
			watch.Title = resp.Title
		} else {
			cleanURL := strings.TrimPrefix(resp.URL, "http://")
			cleanURL = strings.TrimPrefix(cleanURL, "https://")
			cleanURL = strings.TrimPrefix(cleanURL, "www.")
			watch.Title = strings.Trim(cleanURL, "/")
		}

		watches = append(watches, watch)
	}

	sort.Slice(watches, func(i, j int) bool {
		return watches[i].LastChanged > watches[j].LastChanged
	})

	if failedCount > 0 && len(watches) == 0 {
		return nil, fmt.Errorf("failed to fetch all %d watches", failedCount)
	}

	return watches, nil
}
