package videos

// NO_GENERATE_APPLY_CONFIG

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const (
	VideosWidgetTypeString     = "videos"
	videosWidgetPlaylistPrefix = "playlist:"
)

var VideosMeta = models.WidgetServiceMeta{
	TypeString:            VideosWidgetTypeString,
	DisplayName:           "Videos",
	Description:           "Displays recent videos from YouTube channels or playlists.",
	DataType:              reflect.TypeOf(VideosData{}),
	ServiceFactory:        func() models.WidgetActor { return &VideosService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: time.Hour,
	DefaultGridColSpan:    2,
	IconName:              "brand-youtube",
	StylesheetPath:        "videos/videos.css",
}

func init() {
	models.RegisterWidgetType(VideosMeta)
}

type VideosService struct {
	app.BaseActor
	Data VideosData

	trackedMap map[string]int64
}

func (s *VideosService) GetMeta() models.WidgetServiceMeta {
	return VideosMeta
}

// --- Actor Implementation ---

func (s *VideosService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, VideosMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(VideosData)
	}
	s.updateTrackedMap()
	return nil
}

func (s *VideosService) updateTrackedMap() {
	if s.Data.TrackedChannels == nil {
		s.Data.TrackedChannels = make(map[string]int64)
	}
	s.trackedMap = s.Data.TrackedChannels
}

func (s *VideosService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(VideosData); ok {
			renderData = d
		}
	}
	return VideosWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *VideosService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *VideosService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "toggle_favorite":
		author := payload.Params["author"]
		if author == "" {
			return nil, fmt.Errorf("author is required")
		}

		if s.Data.TrackedChannels == nil {
			s.Data.TrackedChannels = make(map[string]int64)
		}

		_, found := s.Data.TrackedChannels[author]
		if found {
			delete(s.Data.TrackedChannels, author)
		} else {
			s.Data.TrackedChannels[author] = time.Now().Unix()
		}

		s.updateTrackedMap()

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		// Update UI immediately
		for i, v := range s.Data.Videos {
			if strings.EqualFold(v.Author, author) {
				s.Data.Videos[i].IsTracked = !found
			}
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		msg := fmt.Sprintf("Channel %s favorited!", author)
		if found {
			msg = fmt.Sprintf("Channel %s removed from favorites.", author)
		}
		return &models.InteractionResponse{ToastMessage: msg}, nil
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

// --- Internal Logic ---

func (s *VideosService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Msg("Fetching new YouTube videos")

	var channelOrPlaylistIDs []string
	if s.Data.ChannelsCSV != "" {
		for _, id := range strings.Split(s.Data.ChannelsCSV, "\n") {
			if trimmed := strings.TrimSpace(id); trimmed != "" {
				channelOrPlaylistIDs = append(channelOrPlaylistIDs, trimmed)
			}
		}
	}
	if s.Data.PlaylistsCSV != "" {
		for _, p := range strings.Split(s.Data.PlaylistsCSV, "\n") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				channelOrPlaylistIDs = append(channelOrPlaylistIDs, videosWidgetPlaylistPrefix+trimmed)
			}
		}
	}

	videos, err := fetchYoutubeChannelUploads(ctx, channelOrPlaylistIDs, s.Data.IncludeShorts)
	if err != nil && len(videos) == 0 {
		s.Data.FetchError = err.Error()
	} else {
		s.Data.FetchError = ""
		if err != nil {
			s.Data.FetchError = fmt.Sprintf("Partial error: %v", err)
		}
	}

	// Notification and IsTracked logic
	existingVideos := make(map[string]struct{})
	for _, v := range s.Data.Videos {
		existingVideos[v.Url] = struct{}{}
	}

	for i, v := range videos {
		favTime, isTracked := s.trackedMap[v.Author]
		videos[i].IsTracked = isTracked

		if _, exists := existingVideos[v.Url]; !exists && len(s.Data.Videos) > 0 {
			// It's a new video. Check if channel is tracked and video posted after favorited.
			if isTracked && (v.TimePosted == 0 || v.TimePosted > favTime) {
				s.Notify(models.Notification{
					ID:       "video-" + v.Url,
					Title:    "New Video from " + v.Author,
					Message:  v.Title,
					Type:     "new_video",
					Severity: "info",
					Link:     v.Url,
				})
			}
		}
	}

	if len(videos) > s.Data.Limit {
		s.Data.Videos = videos[:s.Data.Limit]
	} else {
		s.Data.Videos = videos
	}

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getConfigurationFields(data_any any) []models.FormField {
	data, _ := data_any.(VideosData)
	return []models.FormField{
		{
			Name: "style", Label: "Display Style", Type: "select", DefaultValue: data.Style, Options: []models.FormFieldOptionsItem{
				{Value: "carousel", Label: "Carousel"}, {Value: "grid", Label: "Grid"}, {Value: "vertical_list", Label: "Vertical List"},
			},
		},
		{Name: "channels_csv", Label: "Channel IDs (one per line)", Type: "textarea", Rows: 4, DefaultValue: data.ChannelsCSV, Placeholder: "UC...\nUC..."},
		{Name: "playlists_csv", Label: "Playlist IDs (one per line)", Type: "textarea", Rows: 4, DefaultValue: data.PlaylistsCSV, Placeholder: "PL...\nPL..."},
		{Name: "limit", Label: "Max Videos", Type: "number", DefaultValue: fmt.Sprint(data.Limit)},
		{Name: "collapse_after", Label: "Collapse List After (items)", Type: "number", DefaultValue: fmt.Sprint(data.CollapseAfter), HelpText: "For Vertical List style."},
		{Name: "collapse_after_rows", Label: "Collapse Grid After (rows)", Type: "number", DefaultValue: fmt.Sprint(data.CollapseAfterRows), HelpText: "For Grid style."},
		{Name: "include_shorts", Label: "Include YouTube Shorts", Type: "checkbox", DefaultValue: data.IncludeShorts},
	}
}

func (s *VideosService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.Style = formData["style"]
	s.Data.ChannelsCSV = utils.RemoveDuplicateWithLineAggregatedAsString(formData["channels_csv"])
	s.Data.PlaylistsCSV = utils.RemoveDuplicateWithLineAggregatedAsString(formData["playlists_csv"])
	s.Data.Limit, _ = strconv.Atoi(formData["limit"])
	s.Data.CollapseAfter, _ = strconv.Atoi(formData["collapse_after"])
	s.Data.CollapseAfterRows, _ = strconv.Atoi(formData["collapse_after_rows"])
	s.Data.IncludeShorts, _ = strconv.ParseBool(formData["include_shorts"])

	s.updateTrackedMap()

	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func getInitialData() any {
	return VideosData{
		Style:             "carousel",
		Limit:             25,
		CollapseAfter:     7,
		CollapseAfterRows: 4,
		ChannelsCSV:       "UCR-DXc1voovS8nhAvccRZhg",
	}
}

var _ models.WidgetActor = (*VideosService)(nil)
