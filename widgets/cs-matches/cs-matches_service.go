package cs_matches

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

const CsMatchesTypeString = "cs_matches"

var CsMatchesMeta = models.WidgetServiceMeta{
	TypeString:            CsMatchesTypeString,
	DisplayName:           "CS Matches",
	Description:           "Latest CS:GO/CS2 matches from Liquipedia.",
	DataType:              reflect.TypeOf(CsMatchesData{}),
	ServiceFactory:        func() models.WidgetActor { return &CsMatchesService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 15 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "tabler:crosshair",
	StylesheetPath:        "cs-matches/cs-matches.css",
}

func init() {
	models.RegisterWidgetType(CsMatchesMeta)
}

type CsMatchesService struct {
	app.BaseActor
	Data   CsMatchesData
	favMap map[string]struct{}
}

func (s *CsMatchesService) GetMeta() models.WidgetServiceMeta {
	return CsMatchesMeta
}

func (s *CsMatchesService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, CsMatchesMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(CsMatchesData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	s.updateFavMap()
	return nil
}

func (s *CsMatchesService) updateFavMap() {
	m := make(map[string]struct{})
	for _, f := range strings.Split(s.Data.FavoriteTeams, "\n") {
		trimmed := strings.TrimSpace(strings.ToLower(f))
		if trimmed != "" {
			m[trimmed] = struct{}{}
		}
	}
	s.favMap = m
}

func (s *CsMatchesService) Render(ctx context.Context, dataAny any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if d, ok := dataAny.(CsMatchesData); ok {
		renderData = d
	}
	return CsMatchesWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *CsMatchesService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *CsMatchesService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().
		Int("limit", s.Data.Limit).
		Str("tiers", s.Data.Tiers).
		Str("type", s.Data.Type).
		Msg("Refreshing CS matches")

	matches, err := s.fetchMatches(ctx, s.Data.Limit, s.Data.Tiers, s.Data.TierType, s.Data.Type)
	if err != nil {
		s.Data.FetchError = err.Error()
		s.Logger.Err(err).Msg("Failed to fetch matches")
	} else {
		// Identify favorites and notifications
		for i := range matches {
			m := &matches[i]
			_, homeFav := s.favMap[strings.ToLower(m.Team1.Name)]
			_, awayFav := s.favMap[strings.ToLower(m.Team2.Name)]
			if homeFav || awayFav {
				m.IsFavorite = true
				if m.Status == "Upcoming" {
					untilStart := m.Time - time.Now().Unix()
					if untilStart > 0 && untilStart < 30*60 { // 30 minutes in ms
						s.Notify(models.Notification{
							ID:       "cs-match-" + m.ID,
							Title:    fmt.Sprintf("%s: %s vs %s", m.Tournament, m.Team1.Name, m.Team2.Name),
							Message:  fmt.Sprintf("Match starting at %s UTC", time.Unix(m.Time, 0).Format("15:04")),
							Type:     "game_start",
							Severity: "info",
						})
					}
				}
			}
		}

		// Sort favorites to top
		sort.SliceStable(matches, func(i, j int) bool {
			if matches[i].IsFavorite != matches[j].IsFavorite {
				return matches[i].IsFavorite
			}
			return false // Maintain original order otherwise
		})

		s.Data.Matches = matches
		s.Data.FetchError = ""
	}

	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func (s *CsMatchesService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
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
		for i := range s.Data.Matches {
			m := &s.Data.Matches[i]
			if strings.EqualFold(m.Team1.Name, team) || strings.EqualFold(m.Team2.Name, team) {
				_, f1 := s.favMap[strings.ToLower(m.Team1.Name)]
				_, f2 := s.favMap[strings.ToLower(m.Team2.Name)]
				m.IsFavorite = f1 || f2
			}
		}

		// Re-sort
		sort.SliceStable(s.Data.Matches, func(i, j int) bool {
			if s.Data.Matches[i].IsFavorite != s.Data.Matches[j].IsFavorite {
				return s.Data.Matches[i].IsFavorite
			}
			return false
		})

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		msg := fmt.Sprintf("Team %s added to favorites", team)
		if found {
			msg = fmt.Sprintf("Team %s removed from favorites", team)
		}
		return &models.InteractionResponse{ToastMessage: msg}, nil
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

func getInitialData() any {
	return CsMatchesData{
		Type:         "upcoming",
		Limit:        50,
		Tiers:        "1,2,3",
		TierType:     "onlinestage",
		DisplayLimit: 10,
	}
}

func getConfigurationFields(dataAny any) []models.FormField {
	d, _ := dataAny.(CsMatchesData)
	return []models.FormField{
		{
			Name:         "type",
			Label:        "Match Type",
			Type:         "select",
			DefaultValue: d.Type,
			Options: []models.FormFieldOptionsItem{
				{Value: "upcoming", Label: "Upcoming & Live"},
				{Value: "recent", Label: "Recent Results"},
			},
		},
		{Name: "limit", Label: "Fetch Limit", Type: "number", DefaultValue: d.Limit},
		{Name: "display_limit", Label: "Display Limit", Type: "number", DefaultValue: d.DisplayLimit},
		{Name: "tiers", Label: "Tiers (comma separated)", Type: "text", DefaultValue: d.Tiers, Placeholder: "1,2,3", HelpText: "1: S-Tier, 2: A-Tier, 3: B-Tier, 4: C-Tier"},
		{Name: "tier_type", Label: "Tier Type", Type: "text", DefaultValue: d.TierType, Placeholder: "onlinestage"},
		{Name: "favorite_teams", Label: "Favorite Teams (one per line)", Type: "textarea", Rows: 4, DefaultValue: d.FavoriteTeams, Placeholder: "Natus Vincere\nFaZe Clan"},
	}
}

func (s *CsMatchesService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.Type = formData["type"]
	if v, err := strconv.Atoi(formData["limit"]); err == nil && v > 0 {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["display_limit"]); err == nil && v > 0 {
		s.Data.DisplayLimit = v
	}
	s.Data.Tiers = formData["tiers"]
	s.Data.TierType = formData["tier_type"]
	s.Data.FavoriteTeams = utils.RemoveDuplicateWithLineAggregatedAsString(formData["favorite_teams"])
	s.updateFavMap()

	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

var _ models.WidgetActor = (*CsMatchesService)(nil)
