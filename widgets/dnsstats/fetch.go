package dnsstats

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

const (
	dnsStatsHoursSpan   = 24
	dnsStatsBars        = 8
	dnsStatsHoursPerBar = dnsStatsHoursSpan / dnsStatsBars
)

var (
	defaultHTTPClient = &http.Client{Timeout: 10 * time.Second}

	defaultInsecureHTTPClient = &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	errPartialContent = errors.New("partial content was returned")
)

func fetchDnsStats(ctx context.Context, provider, url, username, password string) (*DnsStats, error) {
	switch provider {
	case "adguard":
		return fetchAdguardStats(url, username, password, true)
	case "pihole":
		// Try V6 first, if fails (e.g. auth error or not found), try V5?
		// Or just try V6 then V5.
		// V6 requires sessionID. V5 requires token.
		// Password field likely holds token for V5 or password for V6.

		// Logic:
		// If password looks like a token (long hex string?), maybe V5?
		// But V6 uses password to get session ID.

		// Let's try V5 first as it is more common legacy.
		// Wait, V6 is new.

		// Check `fetchPihole5Stats`.
		v5stats, v5err := fetchPihole5Stats(url, password, true)
		if v5err == nil {
			return v5stats, nil
		}

		// Try V6
		// For now, just V5 support or stateless V6.
		v6stats, _, v6err := fetchPiholeV6Stats(url, password, "", true, true)
		return v6stats, v6err
		// If V6 returns new session ID, it is lost. Efficient? No. But works.

	case "technitium":
		return fetchTechnitiumStats(url, password, true)
	}
	return nil, fmt.Errorf("unknown provider: %s", provider)
}

func ternary[T any](cond bool, vtrue, vfalse T) T {
	if cond {
		return vtrue
	}
	return vfalse
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func decodeJsonFromRequest[T any](client *http.Client, request *http.Request) (T, error) {
	var responseJson T
	response, err := client.Do(request)
	if err != nil {
		return responseJson, err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return responseJson, fmt.Errorf("request failed with status %s", response.Status)
	}

	err = json.NewDecoder(response.Body).Decode(&responseJson)
	return responseJson, err
}

func makeDNSWidgetTimeLabels(format string) []string {
	now := time.Now()
	var labels []string = make([]string, 8)
	for h := dnsStatsHoursSpan; h > 0; h -= dnsStatsHoursPerBar {
		labels[7-(h/3-1)] = strings.ToLower(now.Add(-time.Duration(h) * time.Hour).Format(format))
	}
	return labels
}

type adguardStatsResponse struct {
	TotalQueries      int              `json:"num_dns_queries"`
	QueriesSeries     []int            `json:"dns_queries"`
	BlockedQueries    int              `json:"num_blocked_filtering"`
	BlockedSeries     []int            `json:"blocked_filtering"`
	ResponseTime      float64          `json:"avg_processing_time"`
	TopBlockedDomains []map[string]int `json:"top_blocked_domains"`
}

func fetchAdguardStats(instanceURL, username, password string, includeGraph bool) (*DnsStats, error) {
	requestURL := strings.TrimRight(instanceURL, "/") + "/control/stats"
	request, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, err
	}

	request.SetBasicAuth(username, password)

	client := defaultHTTPClient
	responseJson, err := decodeJsonFromRequest[adguardStatsResponse](client, request)
	if err != nil {
		return nil, err
	}

	topBlockedDomainsCount := min(len(responseJson.TopBlockedDomains), 5)
	stats := &DnsStats{
		TotalQueries:      responseJson.TotalQueries,
		BlockedQueries:    responseJson.BlockedQueries,
		ResponseTime:      int(responseJson.ResponseTime),
		TopBlockedDomains: make([]DnsStatsBlockedDomain, 0, topBlockedDomainsCount),
		Series:            make([]DnsStatsSeries, 8),
	}
	if stats.TotalQueries > 0 {
		stats.BlockedPercent = int(float64(responseJson.BlockedQueries) / float64(responseJson.TotalQueries) * 100)
	}

	for i := 0; i < topBlockedDomainsCount; i++ {
		domainMap := responseJson.TopBlockedDomains[i]
		var domainName string
		var domainCount int
		for k, v := range domainMap {
			domainName = k
			domainCount = v
			break
		}
		if domainName == "" {
			continue
		}
		item := DnsStatsBlockedDomain{Domain: domainName}
		if stats.BlockedQueries > 0 {
			item.PercentBlocked = int(float64(domainCount) / float64(stats.BlockedQueries) * 100)
		}
		stats.TopBlockedDomains = append(stats.TopBlockedDomains, item)
	}

	if !includeGraph {
		return stats, nil
	}

	queriesSeries := responseJson.QueriesSeries
	blockedSeries := responseJson.BlockedSeries
	if len(queriesSeries) < dnsStatsHoursSpan {
		queriesSeries = append(make([]int, dnsStatsHoursSpan-len(queriesSeries)), queriesSeries...)
	} else if len(queriesSeries) > dnsStatsHoursSpan {
		queriesSeries = queriesSeries[len(queriesSeries)-dnsStatsHoursSpan:]
	}
	if len(blockedSeries) < dnsStatsHoursSpan {
		blockedSeries = append(make([]int, dnsStatsHoursSpan-len(blockedSeries)), blockedSeries...)
	} else if len(blockedSeries) > dnsStatsHoursSpan {
		blockedSeries = blockedSeries[len(blockedSeries)-dnsStatsHoursSpan:]
	}

	maxQueriesInSeries := 0
	for i := 0; i < dnsStatsBars; i++ {
		queries, blocked := 0, 0
		for j := 0; j < dnsStatsHoursPerBar; j++ {
			queries += queriesSeries[i*dnsStatsHoursPerBar+j]
			blocked += blockedSeries[i*dnsStatsHoursPerBar+j]
		}
		stats.Series[i].Queries = queries
		stats.Series[i].Blocked = blocked
		if queries > 0 {
			stats.Series[i].PercentBlocked = int(float64(blocked) / float64(queries) * 100)
		}
		if queries > maxQueriesInSeries {
			maxQueriesInSeries = queries
		}
	}
	if maxQueriesInSeries > 0 {
		for i := range stats.Series {
			stats.Series[i].PercentTotal = int(float64(stats.Series[i].Queries) / float64(maxQueriesInSeries) * 100)
		}
	}

	return stats, nil
}

func fetchPiholeV6Stats(instanceURL, password, sessionID string, includeGraph, includeTopDomains bool) (*DnsStats, string, error) {
	instanceURL = strings.TrimRight(instanceURL, "/")
	client := defaultHTTPClient

	fetchNewSessionID := func() error {
		newSessionID, err := fetchPiholeV6SessionID(instanceURL, client, password)
		if err != nil {
			return err
		}
		sessionID = newSessionID
		return nil
	}

	if sessionID == "" {
		if err := fetchNewSessionID(); err != nil {
			// If V6 auth fails, maybe it's V5? But this function is explicit.
			return nil, "", fmt.Errorf("fetching session ID: %w", err)
		}
	} else {
		isValid, err := checkPiholeV6SessionIDIsValid(instanceURL, client, sessionID)
		if err != nil {
			return nil, "", fmt.Errorf("checking session ID: %w", err)
		}
		if !isValid {
			if err := fetchNewSessionID(); err != nil {
				return nil, "", fmt.Errorf("renewing session ID: %w", err)
			}
		}
	}

	type piholeJob struct {
		name string
		url  string
	}
	var piholeJobs []piholeJob
	piholeJobs = append(piholeJobs, piholeJob{name: "stats", url: instanceURL + "/api/stats/summary"})
	if includeGraph {
		piholeJobs = append(piholeJobs, piholeJob{name: "series", url: instanceURL + "/api/history"})
	}
	if includeTopDomains {
		piholeJobs = append(piholeJobs, piholeJob{name: "topDomains", url: instanceURL + "/api/stats/top_domains?blocked=true"})
	}

	type statsResponseJson struct {
		Queries struct {
			Total          int     `json:"total"`
			Blocked        int     `json:"blocked"`
			PercentBlocked float64 `json:"percent_blocked"`
		} `json:"queries"`
		Gravity struct {
			DomainsBlocked int `json:"domains_being_blocked"`
		} `json:"gravity"`
	}
	type seriesResponseJson struct {
		History []struct {
			Timestamp int64 `json:"timestamp"`
			Total     int   `json:"total"`
			Blocked   int   `json:"blocked"`
		} `json:"history"`
	}
	type topDomainsResponseJson struct {
		Domains []struct {
			Domain string `json:"domain"`
			Count  int    `json:"count"`
		} `json:"domains"`
	}

	var statsResponse statsResponseJson
	var statsErr error
	var seriesResponse seriesResponseJson
	var seriesErr error
	var topDomainsResponse topDomainsResponseJson
	var topDomainsErr error

	processor := func(ctx context.Context, index int, job piholeJob) (struct{}, error) {
		req, _ := http.NewRequestWithContext(ctx, "GET", job.url, nil)
		req.Header.Set("x-ftl-sid", sessionID)
		
		switch job.name {
		case "stats":
			statsResponse, statsErr = decodeJsonFromRequest[statsResponseJson](client, req)
			return struct{}{}, statsErr
		case "series":
			seriesResponse, seriesErr = decodeJsonFromRequest[seriesResponseJson](client, req)
			return struct{}{}, seriesErr
		case "topDomains":
			topDomainsResponse, topDomainsErr = decodeJsonFromRequest[topDomainsResponseJson](client, req)
			return struct{}{}, topDomainsErr
		}
		return struct{}{}, nil
	}

	_, _ = utils.NewParallelManager[piholeJob, struct{}]().
		WithInputs(piholeJobs).
		WithProcessor(processor).
		Execute(context.Background())

	partialContent := false
	if statsErr != nil {
		return nil, sessionID, fmt.Errorf("fetching stats: %w", statsErr)
	}
	if includeGraph && seriesErr != nil {
		log.Warn().Err(seriesErr).Msg("Failed to fetch Pihole v6 graph data")
		partialContent = true
	}
	if includeTopDomains && topDomainsErr != nil {
		log.Warn().Err(topDomainsErr).Msg("Failed to fetch Pihole v6 top domains")
		partialContent = true
	}

	stats := &DnsStats{
		TotalQueries:   statsResponse.Queries.Total,
		BlockedQueries: statsResponse.Queries.Blocked,
		BlockedPercent: int(statsResponse.Queries.PercentBlocked),
		DomainsBlocked: statsResponse.Gravity.DomainsBlocked,
		Series:         make([]DnsStatsSeries, 8),
	}

	if includeGraph && seriesErr == nil {
		history := seriesResponse.History
		if len(history) >= 145 {
			history = history[1:]
		}
		const dataPointsPerBar = dnsStatsHoursPerBar * 6
		maxQueriesInSeries := 0
		for i := 0; i < dnsStatsBars; i++ {
			queries, blocked := 0, 0
			for j := 0; j < dataPointsPerBar; j++ {
				index := i*dataPointsPerBar + j
				if index < len(history) {
					queries += history[index].Total
					blocked += history[index].Blocked
				}
			}
			stats.Series[i] = DnsStatsSeries{Queries: queries, Blocked: blocked}
			if queries > 0 {
				stats.Series[i].PercentBlocked = int(float64(blocked) / float64(queries) * 100)
			}
			if queries > maxQueriesInSeries {
				maxQueriesInSeries = queries
			}
		}
		if maxQueriesInSeries > 0 {
			for i := range stats.Series {
				stats.Series[i].PercentTotal = int(float64(stats.Series[i].Queries) / float64(maxQueriesInSeries) * 100)
			}
		}
	}

	if includeTopDomains && topDomainsErr == nil && len(topDomainsResponse.Domains) > 0 {
		totalBlocked := float64(stats.BlockedQueries)
		if totalBlocked == 0 {
			totalBlocked = 1
		}
		for _, d := range topDomainsResponse.Domains {
			stats.TopBlockedDomains = append(stats.TopBlockedDomains, DnsStatsBlockedDomain{
				Domain:         d.Domain,
				PercentBlocked: int(float64(d.Count) / totalBlocked * 100),
			})
		}
		stats.TopBlockedDomains = stats.TopBlockedDomains[:min(len(stats.TopBlockedDomains), 5)]
	}

	return stats, sessionID, ternary(partialContent, errPartialContent, nil)
}

func fetchPiholeV6SessionID(instanceURL string, client *http.Client, password string) (string, error) {
	requestBody := []byte(`{"password":"` + password + `"}`)
	request, err := http.NewRequest("POST", instanceURL+"/api/auth", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("creating auth request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("sending auth request: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("reading auth response: %w", err)
	}
	var jsonResponse struct {
		Session struct {
			SID     string `json:"sid"`
			Message string `json:"message"`
		} `json:"session"`
	}
	if err := json.Unmarshal(body, &jsonResponse); err != nil {
		return "", fmt.Errorf("parsing auth response: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("auth request failed: status %s, message '%s'", response.Status, jsonResponse.Session.Message)
	}
	if jsonResponse.Session.SID == "" {
		return "", errors.New("auth response returned empty session ID")
	}
	return jsonResponse.Session.SID, nil
}

func checkPiholeV6SessionIDIsValid(instanceURL string, client *http.Client, sessionID string) (bool, error) {
	request, err := http.NewRequest("GET", instanceURL+"/api/auth", nil)
	if err != nil {
		return false, fmt.Errorf("creating session check request: %w", err)
	}
	request.Header.Set("x-ftl-sid", sessionID)
	response, err := client.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusUnauthorized {
		return false, fmt.Errorf("session check request returned status %s", response.Status)
	}
	return response.StatusCode == http.StatusOK, nil
}

type technitiumStatsResponse struct {
	Response struct {
		Stats struct {
			TotalQueries   int `json:"totalQueries"`
			BlockedQueries int `json:"totalBlocked"`
		} `json:"stats"`
		MainChartData struct {
			Datasets []struct {
				Label string `json:"label"`
				Data  []int  `json:"data"`
			} `json:"datasets"`
		} `json:"mainChartData"`
	} `json:"response"`
}

func fetchTechnitiumStats(instanceURL string, token string, includeGraph bool) (*DnsStats, error) {
	if token == "" {
		return nil, errors.New("missing API token")
	}
	requestURL := fmt.Sprintf("%s/api/dashboard/stats/get?token=%s&type=LastDay", strings.TrimRight(instanceURL, "/"), token)
	request, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, err
	}

	responseJson, err := decodeJsonFromRequest[technitiumStatsResponse](defaultHTTPClient, request)
	if err != nil {
		return nil, err
	}

	stats := &DnsStats{
		TotalQueries:   responseJson.Response.Stats.TotalQueries,
		BlockedQueries: responseJson.Response.Stats.BlockedQueries,
		Series:         make([]DnsStatsSeries, 8),
	}
	if stats.TotalQueries > 0 {
		stats.BlockedPercent = int(float64(stats.BlockedQueries) / float64(stats.TotalQueries) * 100)
	}

	if !includeGraph {
		return stats, nil
	}

	var queriesSeries, blockedSeries []int
	for _, dataset := range responseJson.Response.MainChartData.Datasets {
		if dataset.Label == "Total" {
			queriesSeries = dataset.Data
		} else if dataset.Label == "Blocked" {
			blockedSeries = dataset.Data
		}
	}

	if len(queriesSeries) < dnsStatsHoursSpan {
		queriesSeries = append(make([]int, dnsStatsHoursSpan-len(queriesSeries)), queriesSeries...)
	}
	if len(blockedSeries) < dnsStatsHoursSpan {
		blockedSeries = append(make([]int, dnsStatsHoursSpan-len(blockedSeries)), blockedSeries...)
	}

	maxQueriesInSeries := 0
	for i := 0; i < dnsStatsBars; i++ {
		queries, blocked := 0, 0
		for j := 0; j < dnsStatsHoursPerBar; j++ {
			idx := i*dnsStatsHoursPerBar + j
			queries += queriesSeries[idx]
			blocked += blockedSeries[idx]
		}
		stats.Series[i] = DnsStatsSeries{Queries: queries, Blocked: blocked}
		if queries > 0 {
			stats.Series[i].PercentBlocked = int(float64(blocked) / float64(queries) * 100)
		}
		if queries > maxQueriesInSeries {
			maxQueriesInSeries = queries
		}
	}
	if maxQueriesInSeries > 0 {
		for i := range stats.Series {
			stats.Series[i].PercentTotal = int(float64(stats.Series[i].Queries) / float64(maxQueriesInSeries) * 100)
		}
	}

	return stats, nil
}

type pihole5StatsResponse struct {
	TotalQueries      int                      `json:"dns_queries_today"`
	QueriesSeries     pihole5QueriesSeries     `json:"domains_over_time"`
	BlockedQueries    int                      `json:"ads_blocked_today"`
	BlockedSeries     map[int64]int            `json:"ads_over_time"`
	BlockedPercentage float64                  `json:"ads_percentage_today"`
	TopBlockedDomains pihole5TopBlockedDomains `json:"top_ads"`
	DomainsBlocked    int                      `json:"domains_being_blocked"`
}
type pihole5QueriesSeries map[int64]int

func (p *pihole5QueriesSeries) UnmarshalJSON(data []byte) error {
	temp := make(map[int64]int)
	if err := json.Unmarshal(data, &temp); err != nil {
		*p = make(pihole5QueriesSeries)
	} else {
		*p = temp
	}
	return nil
}

type pihole5TopBlockedDomains map[string]int

func (p *pihole5TopBlockedDomains) UnmarshalJSON(data []byte) error {
	temp := make(map[string]int)
	if err := json.Unmarshal(data, &temp); err != nil {
		*p = make(pihole5TopBlockedDomains)
	} else {
		*p = temp
	}
	return nil
}
func fetchPihole5Stats(instanceURL, token string, includeGraph bool) (*DnsStats, error) {
	if token == "" {
		return nil, errors.New("missing API token")
	}
	requestURL := fmt.Sprintf("%s/admin/api.php?summaryRaw&topItems&overTimeData10mins&auth=%s", strings.TrimRight(instanceURL, "/"), token)
	request, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, err
	}

	responseJson, err := decodeJsonFromRequest[pihole5StatsResponse](defaultHTTPClient, request)
	if err != nil {
		return nil, err
	}

	stats := &DnsStats{
		TotalQueries:   responseJson.TotalQueries,
		BlockedQueries: responseJson.BlockedQueries,
		BlockedPercent: int(responseJson.BlockedPercentage),
		DomainsBlocked: responseJson.DomainsBlocked,
		Series:         make([]DnsStatsSeries, 8),
	}

	if len(responseJson.TopBlockedDomains) > 0 {
		domains := make([]DnsStatsBlockedDomain, 0, len(responseJson.TopBlockedDomains))
		totalBlocked := float64(stats.BlockedQueries)
		if totalBlocked == 0 {
			totalBlocked = 1
		}
		for domain, count := range responseJson.TopBlockedDomains {
			domains = append(domains, DnsStatsBlockedDomain{
				Domain:         domain,
				PercentBlocked: int(float64(count) / totalBlocked * 100),
			})
		}
		sort.Slice(domains, func(i, j int) bool { return domains[i].PercentBlocked > domains[j].PercentBlocked })
		stats.TopBlockedDomains = domains[:min(len(domains), 5)]
	}

	if !includeGraph || len(responseJson.QueriesSeries) < 144 {
		return stats, nil
	}

	var lowestTimestamp int64 = 0
	for timestamp := range responseJson.QueriesSeries {
		if lowestTimestamp == 0 || timestamp < lowestTimestamp {
			lowestTimestamp = timestamp
		}
	}
	maxQueriesInSeries := 0
	for i := 0; i < dnsStatsBars; i++ {
		queries, blocked := 0, 0
		for j := 0; j < 18; j++ {
			index := lowestTimestamp + int64(i*10800+j*600)
			queries += responseJson.QueriesSeries[index]
			blocked += responseJson.BlockedSeries[index]
		}
		stats.Series[i] = DnsStatsSeries{Queries: queries, Blocked: blocked}
		if queries > 0 {
			stats.Series[i].PercentBlocked = int(float64(blocked) / float64(queries) * 100)
		}
		if queries > maxQueriesInSeries {
			maxQueriesInSeries = queries
		}
	}
	if maxQueriesInSeries > 0 {
		for i := range stats.Series {
			stats.Series[i].PercentTotal = int(float64(stats.Series[i].Queries) / float64(maxQueriesInSeries) * 100)
		}
	}
	return stats, nil
}
