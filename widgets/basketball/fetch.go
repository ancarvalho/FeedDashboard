package basketball

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type espnResponse struct {
	Leagues []struct {
		UID   string `json:"uid"`
		Name  string `json:"name"`
		Logos []struct {
			Href string `json:"href"`
		} `json:"logos"`
	} `json:"leagues"`
	Events []espnEvent `json:"events"`
}

type espnEvent struct {
	ID           string `json:"id"`
	UID          string `json:"uid"`
	Date         string `json:"date"`
	Competitions []struct {
		Competitors []espnCompetitor `json:"competitors"`
		Status      espnStatus       `json:"status"`
		Venue       struct {
			FullName string `json:"fullName"`
		} `json:"venue"`
		Odds []struct {
			Details string `json:"details"`
		} `json:"odds"`
	} `json:"competitions"`
}

type espnCompetitor struct {
	ID         string `json:"id"`
	HomeAway   string `json:"homeAway"`
	Winner     bool   `json:"winner"`
	Score      string `json:"score"`
	Linescores []struct {
		Value float64 `json:"value"`
	} `json:"linescores"`
	Statistics []struct {
		Name         string `json:"name"`
		DisplayValue string `json:"displayValue"`
	} `json:"statistics"`
	Team struct {
		Name         string `json:"name"`
		Location     string `json:"location"`
		Abbreviation string `json:"abbreviation"`
		Logo         string `json:"logo"`
	} `json:"team"`
}

type espnStatus struct {
	DisplayClock string `json:"displayClock"`
	Period       int    `json:"period"`
	Type         struct {
		State       string `json:"state"`
		ShortDetail string `json:"shortDetail"`
		Completed   bool   `json:"completed"`
	} `json:"type"`
}

type espnSummaryResponse struct {
	Commentary []struct {
		Text string `json:"text"`
		Time struct {
			DisplayValue string `json:"displayValue"`
		} `json:"time"`
	} `json:"commentary"`
}

func fetchCommentary(ctx context.Context, leagueID, eventID string) ([]CommentaryItem, error) {
	url := fmt.Sprintf("https://site.api.espn.com/apis/site/v2/sports/basketball/%s/summary?event=%s", leagueID, eventID)

	decoder := func(index int, resp *http.Response) (espnSummaryResponse, error) {
		var summary espnSummaryResponse
		err := json.NewDecoder(resp.Body).Decode(&summary)
		return summary, err
	}

	res, err := utils.NewParallelRequestManager[espnSummaryResponse, []CommentaryItem]().
		WithURL(url).
		WithDecoder(decoder).
		WithTransformer(func(index int, decoded espnSummaryResponse) ([]CommentaryItem, error) {
			var items []CommentaryItem
			// Take last 5 commentary items
			start := 0
			if len(decoded.Commentary) > 5 {
				start = len(decoded.Commentary) - 5
			}
			for i := start; i < len(decoded.Commentary); i++ {
				c := decoded.Commentary[i]
				items = append(items, CommentaryItem{
					Text:  c.Text,
					Clock: c.Time.DisplayValue,
				})
			}
			// Reverse so newest is first
			for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
				items[i], items[j] = items[j], items[i]
			}
			return items, nil
		}).
		ExecuteSingle(ctx)

	return res, err
}

func fetchBasketballData(ctx context.Context, leagueIDs string, date string) ([]League, error) {
	leagueSlugs := strings.Split(leagueIDs, ",")
	isAll := false
	for _, slug := range leagueSlugs {
		if strings.TrimSpace(slug) == "all" {
			isAll = true
			break
		}
	}
	if isAll {
		leagueSlugs = []string{"all"}
	}

	urls := make([]string, len(leagueSlugs))
	for i, slug := range leagueSlugs {
		trimmedSlug := strings.TrimSpace(slug)

		url := fmt.Sprintf("https://site.api.espn.com/apis/site/v2/sports/basketball/%s/scoreboard", trimmedSlug)
		if date != "" {
			url += fmt.Sprintf("?dates=%s", date)
		}
		urls[i] = url
	}

	decoder := func(index int, resp *http.Response) (espnResponse, error) {
		var apiResp espnResponse
		err := json.NewDecoder(resp.Body).Decode(&apiResp)
		return apiResp, err
	}

	results, errs := utils.NewParallelManager[string, []League]().
		WithInputs(urls).
		WithProcessor(func(ctx context.Context, index int, url string) ([]League, error) {
			resp, err := utils.
				NewParallelRequestManager[espnResponse, espnResponse]().
				WithURL(url).
				WithDecoder(decoder).
				WithTransformer(func(i int, d espnResponse) (espnResponse, error) { return d, nil }).
				ExecuteSingle(ctx)
			if err != nil {
				return nil, err
			}
			leagues := parseAPIResponse(resp)

			// Fetch commentary for live matches
			for i := range leagues {
				for j := range leagues[i].Matches {
					m := &leagues[i].Matches[j]
					if m.Status.State == "in" {
						parts := strings.Split(url, "/")
						if len(parts) > 8 {
							leagueSlug := parts[8]
							commentary, err := fetchCommentary(ctx, leagueSlug, m.ID)
							if err == nil {
								m.Commentary = commentary
							}
						}
					}
				}
			}

			return leagues, nil
		}).
		Execute(ctx)
	allLeagues := make(map[string]League)
	var finalError error
	for i, leagueList := range results {
		if errs[i] != nil {
			finalError = errors.Join(finalError, errs[i])
			continue
		}
		for _, league := range leagueList {
			if existing, ok := allLeagues[league.Name]; ok {
				existing.Matches = append(existing.Matches, league.Matches...)
				allLeagues[league.Name] = existing
			} else {
				allLeagues[league.Name] = league
			}
		}
	}

	var finalLeagues []League
	for _, l := range allLeagues {
		sort.Slice(l.Matches, func(i, j int) bool { return l.Matches[i].Date < l.Matches[j].Date })
		finalLeagues = append(finalLeagues, l)
	}
	sort.Slice(finalLeagues, func(i, j int) bool { return finalLeagues[i].Name < finalLeagues[j].Name })

	return finalLeagues, finalError
}

func parseAPIResponse(resp espnResponse) []League {
	leagueInfoMap := make(map[string]struct{ Name, LogoURL string })
	for _, l := range resp.Leagues {
		if l.UID == "" {
			continue
		}
		parts := strings.Split(l.UID, "~")
		if len(parts) > 1 {
			idPart := strings.TrimPrefix(parts[1], "l:")
			logo := ""
			if len(l.Logos) > 0 {
				logo = l.Logos[0].Href
			}
			leagueInfoMap[idPart] = struct{ Name, LogoURL string }{Name: l.Name, LogoURL: logo}
		}
	}

	matchesByLeagueID := make(map[string][]Match)
	for _, event := range resp.Events {
		if len(event.Competitions) == 0 || len(event.Competitions[0].Competitors) != 2 {
			continue
		}
		comp := event.Competitions[0]

		uidParts := strings.Split(event.UID, "~")
		leagueID := ""
		if len(uidParts) > 1 {
			leagueID = strings.TrimPrefix(uidParts[1], "l:")
		}

		layout := "2006-01-02T15:04Z07:00"
		matchDate, err := time.Parse(layout, event.Date)
		var matchDateMs int64
		if err != nil {
			log.Debug().Err(err).Msg("Error Parsing match date")
		} else {
			matchDateMs = matchDate.Unix()
		}

		var home, away espnCompetitor
		if comp.Competitors[0].HomeAway == "home" {
			home, away = comp.Competitors[0], comp.Competitors[1]
		} else {
			home, away = comp.Competitors[1], comp.Competitors[0]
		}

		match := Match{
			ID:    event.ID,
			Date:  matchDateMs,
			Venue: comp.Venue.FullName,
			Status: Status{
				State:        comp.Status.Type.State,
				DisplayClock: comp.Status.DisplayClock,
				Period:       comp.Status.Period,
				ShortDetail:  comp.Status.Type.ShortDetail,
				Completed:    comp.Status.Type.Completed,
			},
			HomeTeam: parseTeam(home),
			AwayTeam: parseTeam(away),
			Odds:     parseOdds(comp.Odds),
		}
		matchesByLeagueID[leagueID] = append(matchesByLeagueID[leagueID], match)
	}

	leagues := make([]League, 0, len(matchesByLeagueID))
	for id, matches := range matchesByLeagueID {
		info, ok := leagueInfoMap[id]
		if !ok {
			info.Name = fmt.Sprintf("League %s", id)
		}
		leagues = append(leagues, League{Name: info.Name, LogoURL: info.LogoURL, Matches: matches})
	}
	return leagues
}

func parseTeam(c espnCompetitor) Team {
	linescores := make([]string, len(c.Linescores))
	for i, ls := range c.Linescores {
		linescores[i] = fmt.Sprintf("%.0f", ls.Value)
	}

	team := Team{
		ID:         c.ID,
		Name:       c.Team.Name,
		Location:   c.Team.Location,
		Abbrev:     c.Team.Abbreviation,
		Logo:       c.Team.Logo,
		Score:      c.Score,
		IsWinner:   c.Winner,
		Linescores: linescores,
		Stats:      []Stat{},
	}

	statMap := map[string]string{
		"fieldGoalsMade-fieldGoalsAttempted":                     "FG",
		"threePointFieldGoalsMade-threePointFieldGoalsAttempted": "3PT",
		"freeThrowsMade-freeThrowsAttempted":                     "FT",
		"totalRebounds":                                          "REB",
		"assists":                                                "AST",
		"turnovers":                                              "TO",
	}

	for _, s := range c.Statistics {
		if name, ok := statMap[s.Name]; ok {
			team.Stats = append(team.Stats, Stat{Name: name, Value: s.DisplayValue})
		}
	}

	return team
}

func parseOdds(odds []struct {
	Details string `json:"details"`
}) string {
	if len(odds) > 0 {
		return odds[0].Details
	}
	return ""
}
