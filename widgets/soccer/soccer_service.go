package soccer

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const SoccerWidgetTypeString = "soccer"

var SoccerMeta = models.WidgetServiceMeta{
	TypeString:            SoccerWidgetTypeString,
	DisplayName:           "Soccer Scores",
	Description:           "Displays live and recent soccer match scores from ESPN.",
	DataType:              reflect.TypeOf(SoccerData{}),
	ServiceFactory:        func() models.WidgetActor { return &SoccerService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 2 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "brand-dribbble",
	ScriptPath:            "soccer/soccer.js",
	StylesheetPath:        "soccer/soccer.css",
}

func init() {
	models.RegisterWidgetType(SoccerMeta)
}

type SoccerService struct {
	sentNotifications map[string]int64
	app.BaseActor
	Data SoccerData

	favMap map[string]struct{}
}

func (s *SoccerService) GetMeta() models.WidgetServiceMeta { return SoccerMeta }

func (s *SoccerService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, SoccerMeta, store, notifier)
	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(SoccerData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	s.updateFavMap()
	return nil
}

func (s *SoccerService) updateFavMap() {
	m := make(map[string]struct{})
	for _, f := range strings.Split(s.Data.FavoriteTeams, "\n") {
		trimmed := strings.TrimSpace(strings.ToLower(f))
		if trimmed != "" {
			m[trimmed] = struct{}{}
		}
	}
	s.favMap = m
}

func (s *SoccerService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(SoccerData); ok {
			renderData = d
		}
	}
	return SoccerWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *SoccerService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.LeagueIDs = utils.RemoveDuplicateWithLineAggregatedAsString(formData["league_ids"])
	s.Data.FavoriteTeams = utils.RemoveDuplicateWithLineAggregatedAsString(formData["favorite_teams"])
	s.Data.ShowLiveStats, _ = strconv.ParseBool(formData["show_live_stats"])
	s.updateFavMap()
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *SoccerService) ForceRefresh(ctx context.Context) (time.Duration, error) { return s.refresh(ctx) }

func (s *SoccerService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "toggle_favorite":
		team := payload.Params["team"]
		if team == "" {
			return nil, fmt.Errorf("missing team parameter")
		}

		favs := strings.Split(s.Data.FavoriteTeams, "\n")
		newFavs := []string{}
		found := false
		for _, f := range favs {
			trimmed := strings.TrimSpace(f)
			if trimmed == "" {
				continue
			}
			if strings.EqualFold(trimmed, team) {
				found = true
				continue
			}
			newFavs = append(newFavs, trimmed)
		}

		if !found {
			newFavs = append(newFavs, team)
		}

		s.Data.FavoriteTeams = strings.Join(newFavs, "\n")
		s.updateFavMap()

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		// Update matches in memory for immediate UI feedback
		for i := range s.Data.MatchesByLeague {
			l := &s.Data.MatchesByLeague[i]
			for j := range l.Matches {
				m := &l.Matches[j]
				if strings.EqualFold(m.HomeTeam.Name, team) || strings.EqualFold(m.AwayTeam.Name, team) {
					_, f1 := s.favMap[strings.ToLower(m.HomeTeam.Name)]
					_, f2 := s.favMap[strings.ToLower(m.AwayTeam.Name)]
					m.IsFavorite = f1 || f2
				}
			}
			// Re-sort matches in league
			sort.SliceStable(l.Matches, func(i, j int) bool {
				if l.Matches[i].IsFavorite != l.Matches[j].IsFavorite {
					return l.Matches[i].IsFavorite
				}
				return l.Matches[i].Date < l.Matches[j].Date
			})
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		msg := fmt.Sprintf("Team %s added to favorites", team)
		if found {
			msg = fmt.Sprintf("Team %s removed from favorites", team)
		}
		return &models.InteractionResponse{ToastMessage: msg}, nil

	case "change_date":
		dateLayout := "20060102"
		targetDate, _ := time.Parse(dateLayout, s.Data.CurrentDate)
		if targetDate.IsZero() {
			targetDate = time.Now()
		}
		dir := payload.Params["direction"]
		if dir == "next" {
			targetDate = targetDate.AddDate(0, 0, 1)
			s.Data.IsLiveMode = false
		} else if dir == "prev" {
			targetDate = targetDate.AddDate(0, 0, -1)
			s.Data.IsLiveMode = false
		} else {
			targetDate = time.Now()
			s.Data.IsLiveMode = true
		}
		s.Data.CurrentDate = targetDate.Format(dateLayout)
		if _, err := s.refresh(ctx); err != nil {
			return &models.InteractionResponse{ToastMessage: "Failed to fetch data"}, nil
		}
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func (s *SoccerService) calculateNextUpdateDelay() time.Duration {
	defaultInterval := time.Duration(s.Config.UpdateInterval)
	if defaultInterval <= 0 {
		defaultInterval = 2 * time.Minute
	}
	if !s.Data.IsLiveMode && s.Data.CurrentDate != time.Now().Format("20060102") {
		return 1 * time.Hour
	}
	hasLive := false
	next := int64(0)
	for _, l := range s.Data.MatchesByLeague {
		for _, m := range l.Matches {
			if m.Status.State == "in" {
				hasLive = true
				break
			}
			if m.Status.State == "pre" {
				if next == 0 || m.Date < next {
					next = m.Date
				}
			}
		}
		if hasLive {
			break
		}
	}
	if hasLive {
		return defaultInterval
	}
	if next != 0 {
		until := time.Until(time.Unix(next, 0))
		if until < 0 {
			return defaultInterval
		}
		if until < 5*time.Minute {
			return 1 * time.Minute
		}
		if until < 1*time.Hour {
			return 5 * time.Minute
		}
		wait := until - 5*time.Minute
		if wait > 1*time.Hour {
			wait = 1 * time.Hour
		}
		return wait
	}
	return 1 * time.Hour
}

func (s *SoccerService) refresh(ctx context.Context) (time.Duration, error) {
	todayStr := time.Now().Format("20060102")
	if s.Data.IsLiveMode {
		s.Data.CurrentDate = todayStr
	}
	if s.Data.CurrentDate != "" && s.Data.CurrentDate != todayStr && s.Data.CurrentDate == s.Data.LastFetchedDate {
		return s.calculateNextUpdateDelay(), nil
	}
	if s.Data.CurrentDate == "" {
		s.Data.CurrentDate = todayStr
		s.Data.IsLiveMode = true
	}
	apiLeagues := strings.Join(strings.Split(s.Data.LeagueIDs, "\n"), ",")
	leagues, err := fetchSoccerData(ctx, apiLeagues, s.Data.CurrentDate)
	if err != nil {
		s.Logger.Err(err).Msg("Failed to fetch soccer data")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}
	if len(s.Data.MatchesByLeague) > 0 {
		oldMatches := make(map[string]Match)
		for _, l := range s.Data.MatchesByLeague {
			for _, m := range l.Matches {
				oldMatches[m.ID] = m
			}
		}
		scoreChanged := false
		for _, l := range leagues {
			for _, m := range l.Matches {
				if old, exists := oldMatches[m.ID]; exists {
					if m.HomeTeam.Score != old.HomeTeam.Score || m.AwayTeam.Score != old.AwayTeam.Score {
						scoreChanged = true
						break
					}
				}
			}
			if scoreChanged {
				break
			}
		}
		if scoreChanged {
			s.BroadcastToAll(utils.NewEventPayload().AddTrigger("sound_alert:goal").ToMap())
		}
	}
	s.Data.MatchesByLeague = leagues
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()
	s.Data.LastFetchedDate = s.Data.CurrentDate
	if s.sentNotifications == nil {
		s.sentNotifications = make(map[string]int64)
	}
	for i := range s.Data.MatchesByLeague {
		league := &s.Data.MatchesByLeague[i]
		for j := range league.Matches {
			m := &league.Matches[j]
			_, homeFav := s.favMap[strings.ToLower(m.HomeTeam.Name)]
			_, awayFav := s.favMap[strings.ToLower(m.AwayTeam.Name)]
			if homeFav || awayFav {
				m.IsFavorite = true
				if m.Status.State == "pre" {
					untilStart := m.Date - time.Now().Unix()
					if untilStart > 0 && untilStart < 30*60 {
						s.Notify(models.Notification{
							ID:       "soccer-" + m.ID,
							Title:    "Favorite Team Match Starting Soon!",
							Message:  fmt.Sprintf("%s vs %s starting at %s UTC", m.HomeTeam.Name, m.AwayTeam.Name, time.Unix(m.Date, 0).Format("15:04")),
							Type:     "game_start",
							Severity: "info",
						})
					}
				}
			}
		}
		sort.Slice(league.Matches, func(i, j int) bool {
			if league.Matches[i].IsFavorite != league.Matches[j].IsFavorite {
				return league.Matches[i].IsFavorite
			}
			return league.Matches[i].Date < league.Matches[j].Date
		})
	}

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, err
	}
	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return s.calculateNextUpdateDelay(), nil
}

func getInitialData() any {
	return SoccerData{LeagueIDs: "bra.1\neng.1\nesp.1\nita.1\nger.1", ShowLiveStats: false, CurrentDate: time.Now().Format("20060102"), CollapseAfter: 5}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(SoccerData)
	return []models.FormField{
		{Name: "league_ids", Label: "League IDs (one per line)", Type: "textarea", Rows: 4, Required: true, DefaultValue: d.LeagueIDs, Placeholder: "bra.1\neng.1\nall", ForceRefreshAfterChange: true},
		{Name: "favorite_teams", Label: "Favorite Teams (one per line)", Type: "textarea", Rows: 4, DefaultValue: d.FavoriteTeams, Placeholder: "Flamengo\nReal Madrid", ForceRefreshAfterChange: true},
		{Name: "show_live_stats", Label: "Automatically expand stats for live games", Type: "checkbox", DefaultValue: d.ShowLiveStats},
		{Name: "collapse_after", Label: "Collapse After", Type: "number", Required: true, DefaultValue: d.CollapseAfter, HelpText: "Number of matches to show before collapsing. Set to 0 to show all.", ForceRefreshAfterChange: false},
	}
}

var _ models.WidgetActor = (*SoccerService)(nil)
