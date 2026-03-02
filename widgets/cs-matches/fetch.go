package cs_matches

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type liquipediaResponse struct {
	Parse struct {
		Text struct {
			HTML string `json:"*"`
		} `json:"text"`
	} `json:"parse"`
}

func (s *CsMatchesService) fetchMatches(ctx context.Context, limit int, tiers, tierType, matchType string) ([]Match, error) {
	if limit <= 0 {
		limit = 50
	}
	if tiers == "" {
		tiers = "1,2,3"
	}
	if tierType == "" {
		tierType = "onlinestage"
	}
	if matchType == "" {
		matchType = "upcoming"
	}

	wikitext := fmt.Sprintf("{{#invoke:Lua|invoke|module=MatchTicker/Custom|fn=newMainPage|dev=false|type=%s|limit=%d|filterbuttons-liquipediatier=%s|filterbuttons-liquipediatiertype=%s}}",
		matchType, limit, tiers, tierType)

	apiURL := fmt.Sprintf("https://liquipedia.net/counterstrike/api.php?action=parse&format=json&contentmodel=wikitext&maxage=600&smaxage=600&disablelimitreport=true&uselang=content&prop=text&text=%s",
		url.QueryEscape(wikitext))

	decoder := func(index int, resp *http.Response) (liquipediaResponse, error) {
		var response liquipediaResponse
		err := json.NewDecoder(resp.Body).Decode(&response)
		return response, err
	}

	transformer := func(index int, apiResp liquipediaResponse) ([]Match, error) {
		html := apiResp.Parse.Text.HTML
		if html == "" {
			return nil, fmt.Errorf("empty HTML from Liquipedia API")
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return nil, err
		}

		var matches []Match
		doc.Find(".match-info").Each(func(i int, s_match *goquery.Selection) {
			match := Match{}

			header := s_match.Find(".match-info-header")
			opponents := header.Find(".match-info-header-opponent")

			if opponents.Length() >= 2 {
				match.Team1 = parseTeam(opponents.Eq(0))
				match.Team2 = parseTeam(opponents.Eq(1))
			} else if opponents.Length() == 1 {
				if opponents.First().HasClass("match-info-header-opponent-left") {
					match.Team1 = parseTeam(opponents.Eq(0))
					match.Team2 = Team{Name: "TBD"}
				} else {
					match.Team1 = Team{Name: "TBD"}
					match.Team2 = parseTeam(opponents.Eq(0))
				}
			}

			scores := header.Find(".match-info-header-scoreholder-score")
			if scores.Length() >= 2 {
				match.Team1.Score = strings.TrimSpace(scores.Eq(0).Text())
				match.Team2.Score = strings.TrimSpace(scores.Eq(1).Text())
			}

			timerObj := s_match.Find(".timer-object")
			timestamp := timerObj.AttrOr("data-timestamp", "")
			if timestamp != "" {
				var unixTime int64
				if _, err := fmt.Sscanf(timestamp, "%d", &unixTime); err == nil {
					match.Time = unixTime // Liquipedia uses seconds
				}
			}

			match.Status = "Upcoming"
			if timerObj.AttrOr("data-finished", "") == "finished" {
				match.Status = "Finished"
			} else if header.Find(".match-info-header-scoreholder-scorewrapper").HasClass("match-info-header-scoreholder-live") {
				match.Status = "Live"
			}

			// Refine Status: criteria for live is that start time is past
			if match.Status != "Finished" {
				if match.Time > 0 && time.Now().Unix() > match.Time {
					match.Status = "Live"
				} else {
					match.Status = "Upcoming"
				}
			}

			tournamentArea := s_match.Find(".match-info-tournament")
			match.Tournament = strings.TrimSpace(tournamentArea.Find(".match-info-tournament-name").Text())
			if match.Tournament == "" {
				match.Tournament = tournamentArea.Find(".match-info-tournament-name a").AttrOr("title", "")
			}

			match.BestOf = strings.TrimSpace(header.Find(".match-info-header-scoreholder-lower").Text())

			// Parse stream links - Specifically look in the match-info-links container
			s_match.Find(".match-info-links a").Each(func(j int, s_link *goquery.Selection) {
				href := s_link.AttrOr("href", "")
				if href == "" { return }
				
				stream := Stream{URL: href}
				
				// Standard platforms
				if strings.Contains(href, "twitch.tv") {
					stream.Provider = "twitch"
					stream.URL = href
				} else if strings.Contains(href, "youtube.com") {
					stream.Provider = "youtube"
					stream.URL = href
				} else if strings.Contains(href, "kick.com") {
					stream.Provider = "kick"
					stream.URL = href
				}

				// Liquipedia redirects
				if strings.Contains(href, "/Special:Stream/") {
					parts := strings.Split(href, "/Special:Stream/")
					if len(parts) >= 2 {
						streamParts := strings.Split(parts[1], "/")
						if len(streamParts) >= 2 {
							provider := strings.ToLower(streamParts[0])
							channel := streamParts[1]
							stream.Provider = provider
							switch provider {
							case "twitch":
								stream.URL = "https://twitch.tv/" + channel
							case "kick":
								stream.URL = "https://kick.com/" + channel
							case "youtube":
								stream.URL = "https://www.youtube.com/watch?v=" + channel
							}
						}
					}
				}

				if stream.Provider != "" {
					match.Streams = append(match.Streams, stream)
				}
			})

			match.ID = utils.GenerateHash(fmt.Sprintf("%s-%s-%s", match.Team1.Name, match.Team2.Name, timestamp))

			// Filter: if we requested upcoming, skip finished ones
			if matchType == "upcoming" && match.Status == "Finished" {
				return
			}

			if (match.Team1.Name != "" && match.Team1.Name != "TBD") || (match.Team2.Name != "" && match.Team2.Name != "TBD") {
				matches = append(matches, match)
			}
		})

		s.Logger.Debug().Int("matches_found", len(matches)).Msg("Liquipedia CS Matches parsed")
		return matches, nil
	}

	headers := http.Header{}
	headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36")

	return utils.NewParallelRequestManager[liquipediaResponse, []Match]().
		WithURL(apiURL).
		WithHeaders(headers).
		WithDecoder(decoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}

func parseTeam(s *goquery.Selection) Team {
	team := Team{}

	nameEl := s.Find(".name")
	if nameEl.Length() > 0 {
		team.Name = strings.TrimSpace(nameEl.Text())
	}

	if team.Name == "" {
		team.Name = s.Find("a").AttrOr("title", "")
	}

	if team.Name == "" {
		team.Name = strings.TrimSpace(s.Text())
	}

	logoImg := s.Find(".team-template-lightmode img")
	if logoImg.Length() == 0 {
		logoImg = s.Find(".team-template-image-icon img")
	}
	if logoImg.Length() == 0 {
		logoImg = s.Find("img")
	}

	logoSrc := ""
	if logoImg.Length() > 0 {
		if srcset := logoImg.AttrOr("srcset", ""); srcset != "" {
			parts := strings.Split(srcset, ",")
			if len(parts) > 0 {
				last := strings.TrimSpace(parts[len(parts)-1])
				imgPart := strings.Split(last, " ")
				if len(imgPart) > 0 {
					logoSrc = imgPart[0]
				}
			}
		}

		if logoSrc == "" {
			logoSrc = logoImg.AttrOr("src", "")
		}
	}

	team.Logo = cleanLogoPath(logoSrc)
	return team
}

func cleanLogoPath(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	if strings.HasPrefix(path, "/") {
		return "https://liquipedia.net" + path
	}
	return "https://liquipedia.net/" + path
}
