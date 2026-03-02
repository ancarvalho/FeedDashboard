package streams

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
	"time"

	"github.com/a-h/templ"
)

const StreamsWidgetTypeString = "streams"

var StreamsMeta = models.WidgetServiceMeta{
	TypeString:            StreamsWidgetTypeString,
	DisplayName:           "Live Streams",
	Description:           "Tracks live channels from Twitch, YouTube, and Kick.",
	DataType:              reflect.TypeOf(StreamsData{}),
	ServiceFactory:        func() models.WidgetActor { return &StreamsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 30 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "broadcast",
	StylesheetPath:        "streams/streams.css",
}

func init() {
	models.RegisterWidgetType(StreamsMeta)
}

type StreamsService struct {
	app.BaseActor
	Data StreamsData

	trackedMap map[string]int64
}

func (s *StreamsService) GetMeta() models.WidgetServiceMeta { return StreamsMeta }

// --- Actor Implementation ---

func (s *StreamsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, StreamsMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(StreamsData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	s.updateTrackedMap()
	return nil
}

func (s *StreamsService) updateTrackedMap() {
	if s.Data.TrackedChannels == nil {
		s.Data.TrackedChannels = make(map[string]int64)
	}
	s.trackedMap = s.Data.TrackedChannels
}

func (s *StreamsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(StreamsData); ok {
			renderData = d
		}
	}
	return StreamsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *StreamsService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.ChannelsInput = utils.RemoveDuplicateWithLineAggregatedAsString(formData["channels_input"])
	s.Data.SortBy = formData["sort_by"]
	if v, err := strconv.Atoi(formData["limit"]); err == nil {
		s.Data.Limit = v
	}
	if v, err := strconv.Atoi(formData["collapse_after"]); err == nil {
		s.Data.CollapseAfter = v
	}
	s.updateTrackedMap()
	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *StreamsService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

func (s *StreamsService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	switch payload.Action {
	case "toggle_favorite":
		id := payload.Params["id"]
		if id == "" {
			return nil, fmt.Errorf("missing id parameter")
		}

		if s.Data.TrackedChannels == nil {
			s.Data.TrackedChannels = make(map[string]int64)
		}

		_, found := s.Data.TrackedChannels[id]
		if found {
			delete(s.Data.TrackedChannels, id)
		} else {
			s.Data.TrackedChannels[id] = time.Now().Unix()
		}

		s.updateTrackedMap()

		if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
			return nil, err
		}

		// Update UI immediately
		for i, streamer := range s.Data.Channels {
			if streamer.ID == id {
				s.Data.Channels[i].IsTracked = !found
			}
		}

		comp, _ := s.Render(ctx, nil, nil)
		s.PushUpdate(comp)

		msg := "Streamer favorited!"
		if found {
			msg = "Streamer removed from favorites."
		}
		return &models.InteractionResponse{ToastMessage: msg}, nil
	}
	return s.BaseActor.ProcessInteraction(ctx, payload)
}

// --- Internal Logic ---

func (s *StreamsService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Msg("Fetching live stream statuses...")

	streamers, err := fetchStreams(ctx, s.Data.ChannelsInput)
	if err != nil {
		s.Logger.Warn().Err(err).Msg("Partial or total failure fetching stream data")
		s.Data.FetchError = err.Error()
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	} else {
		s.Data.FetchError = ""
	}

	// Notification logic
	oldLiveStatus := make(map[string]bool)
	for _, st := range s.Data.Channels {
		if st.IsLive {
			oldLiveStatus[st.ID] = true
		}
	}

	for i, st := range streamers {
		favTime, isTracked := s.trackedMap[st.ID]
		streamers[i].IsTracked = isTracked

		if st.IsLive && !oldLiveStatus[st.ID] && len(s.Data.Channels) > 0 {
			// Streamer just went live. Only notify if tracked and stream started after favorited.
			if isTracked && (st.LiveSince == 0 || st.LiveSince > favTime) {
				// Use LiveSince for uniqueness if available, otherwise use current time.
				// We don't divide by 1000 because LiveSince is already in seconds.
				uniqueTimestamp := st.LiveSince
				if uniqueTimestamp == 0 {
					uniqueTimestamp = time.Now().Unix()
				}
				notifyID := fmt.Sprintf("stream:%s:%d", utils.GenerateHash(st.ID), uniqueTimestamp)
				
				// Find first live channel for link
				link := ""
				for _, c := range st.Channels {
					if c.IsLive {
						link = getStreamLink(c)
						break
					}
				}

				message := ""
				if st.Category != "" && st.StreamTitle != "" {
					message = fmt.Sprintf("Playing %s: %s", st.Category, st.StreamTitle)
				} else if st.Category != "" {
					message = fmt.Sprintf("Streaming %s", st.Category)
				} else if st.StreamTitle != "" {
					message = st.StreamTitle
				} else {
					message = "Started a live stream!"
				}

				s.Notify(models.Notification{
					ID:       notifyID,
					Title:    st.Name + " is LIVE!",
					Message:  message,
					Type:     "stream_live",
					Severity: "info",
					Link:     link,
				})
			}
		}
	}

	switch s.Data.SortBy {
	case "viewers":
		sort.Slice(streamers, func(i, j int) bool {
			return streamers[i].ViewersCount > streamers[j].ViewersCount
		})
	case "live":
		sort.SliceStable(streamers, func(i, j int) bool {
			return streamers[i].IsLive && !streamers[j].IsLive
		})
	}

	if s.Data.Limit > 0 && len(streamers) > s.Data.Limit {
		streamers = streamers[:s.Data.Limit]
	}

	s.Data.Channels = streamers
	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return StreamsData{
		ChannelsInput: "twitch:lirik\nyoutube:UC5ZTRH1zclthyc6b_D3m2Pw\ntwitch:cohhcarnage\nkick:xqc",
		Limit:         25,
		CollapseAfter: 10,
		SortBy:        "live",
		TrackedChannels: make(map[string]int64),
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(StreamsData)
	return []models.FormField{
		{
			Name:         "channels_input",
			Label:        "Channels",
			Type:         "textarea",
			Rows:         6,
			DefaultValue: d.ChannelsInput,
			HelpText:     "One group per line. Multi-stream: platform:id;platform:id (e.g., twitch:shroud;youtube:UCdyqfafZghthfS606vVf9og)",
		},
		{
			Name:         "sort_by",
			Label:        "Sort By",
			Type:         "select",
			DefaultValue: d.SortBy,
			Options: []models.FormFieldOptionsItem{
				{Value: "default", Label: "Input Order"},
				{Value: "live", Label: "Live First"},
				{Value: "viewers", Label: "Viewers (High to Low)"},
			},
		},
		{Name: "limit", Label: "Max Channels to Show", Type: "number", DefaultValue: d.Limit},
		{Name: "collapse_after", Label: "Collapse After # Channels", Type: "number", DefaultValue: d.CollapseAfter, HelpText: "Shows a 'More' button. Set to 0 to disable."},
	}
}

var _ models.WidgetActor = (*StreamsService)(nil)
