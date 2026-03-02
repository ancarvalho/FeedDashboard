package streams

import (
	"context"
	"encoding/json"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

func fetchStreams(ctx context.Context, channelsInput string) ([]StreamerGroup, error) {
	lines := strings.Split(channelsInput, "\n")

	type channelReq struct {
		platform string
		id       string
	}
	type groupDef struct {
		inputLine string
		channels  []channelReq
	}

	var groups []groupDef
	twitchLogins := []string{}
	youtubeIDs := []string{}
	kickUsernames := []string{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		g := groupDef{inputLine: line}
		// Multi-stream support: twitch:user;kick:user;youtube:id
		parts := strings.Split(line, ";")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			cParts := strings.SplitN(part, ":", 2)
			if len(cParts) != 2 {
				continue
			}

			platform := strings.ToLower(strings.TrimSpace(cParts[0]))
			identifier := strings.TrimSpace(cParts[1])
			if identifier == "" {
				continue
			}

			g.channels = append(g.channels, channelReq{platform, identifier})

			switch platform {
			case "twitch":
				twitchLogins = append(twitchLogins, identifier)
			case "youtube":
				youtubeIDs = append(youtubeIDs, identifier)
			case "kick":
				kickUsernames = append(kickUsernames, identifier)
			}
		}
		if len(g.channels) > 0 {
			groups = append(groups, g)
		}
	}

	var allChannelsMap = make(map[string]ChannelInfo)
	var mu sync.Mutex

	type platformJob struct {
		platform string
		ids      []string
		fetchFn  func(context.Context, []string) ([]ChannelInfo, error)
	}
	var platformJobs []platformJob
	if len(twitchLogins) > 0 {
		platformJobs = append(platformJobs, platformJob{platform: "twitch", ids: twitchLogins, fetchFn: fetchTwitchChannels})
	}
	if len(youtubeIDs) > 0 {
		platformJobs = append(platformJobs, platformJob{platform: "youtube", ids: youtubeIDs, fetchFn: fetchYouTubeChannels})
	}
	if len(kickUsernames) > 0 {
		platformJobs = append(platformJobs, platformJob{platform: "kick", ids: kickUsernames, fetchFn: fetchKickChannels})
	}

	processor := func(ctx context.Context, index int, job platformJob) (struct{}, error) {
		channels, err := job.fetchFn(ctx, job.ids)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			log.Warn().Err(err).Str("platform", job.platform).Msg("Failed to fetch channels")
			return struct{}{}, err
		}
		for _, c := range channels {
			allChannelsMap[c.Platform+":"+c.ID] = c
		}
		return struct{}{}, nil
	}

	_, _ = utils.NewParallelManager[platformJob, struct{}]().
		WithInputs(platformJobs).
		WithProcessor(processor).
		Execute(ctx)

	var streamerGroups []StreamerGroup
	for _, g := range groups {
		group := StreamerGroup{
			ID: g.inputLine,
		}

		// Priority: twitch > kick > youtube
		var twitchChan, kickChan, youtubeChan *ChannelInfo

		for _, cr := range g.channels {
			key := cr.platform + ":" + cr.id
			if c, ok := allChannelsMap[key]; ok {
				group.Channels = append(group.Channels, c)
				if c.IsLive {
					group.IsLive = true
					group.ViewersCount += c.ViewersCount
				}

				switch cr.platform {
				case "twitch":
					twitchChan = &c
				case "kick":
					kickChan = &c
				case "youtube":
					youtubeChan = &c
				}
			}
		}

		if len(group.Channels) == 0 {
			continue
		}

		// Metadata aggregation priority
		var primary *ChannelInfo
		
		// 1. Try to find a live channel first, in priority order
		if twitchChan != nil && twitchChan.IsLive {
			primary = twitchChan
		} else if kickChan != nil && kickChan.IsLive {
			primary = kickChan
		} else if youtubeChan != nil && youtubeChan.IsLive {
			primary = youtubeChan
		}

		// 2. Fallback to any available channel in priority order if none are live
		if primary == nil {
			if twitchChan != nil {
				primary = twitchChan
			} else if kickChan != nil {
				primary = kickChan
			} else if youtubeChan != nil {
				primary = youtubeChan
			}
		}

		if primary != nil {
			group.Name = primary.Name
			group.AvatarUrl = primary.AvatarUrl
			group.ProfileUrl = primary.ProfileUrl
			
			// Set StreamUrl based on platform
			if primary.Platform == "youtube" && primary.StreamID != "" {
				group.StreamUrl = "https://www.youtube.com/watch?v=" + primary.StreamID
			} else {
				group.StreamUrl = primary.ProfileUrl
			}

			group.StreamTitle = primary.StreamTitle
			group.StreamThumbnailUrl = primary.StreamThumbnailUrl
			group.Category = primary.Category
			group.CategorySlug = primary.CategorySlug
			group.LiveSince = primary.LiveSince

			// Refine metadata if primary is not live but another one is
			if !primary.IsLive && group.IsLive {
				for _, c := range group.Channels {
					if c.IsLive {
						group.ProfileUrl = c.ProfileUrl
						if c.Platform == "youtube" && c.StreamID != "" {
							group.StreamUrl = "https://www.youtube.com/watch?v=" + c.StreamID
						} else {
							group.StreamUrl = c.ProfileUrl
						}
						group.StreamTitle = c.StreamTitle
						group.Category = c.Category
						group.CategorySlug = c.CategorySlug
						group.LiveSince = c.LiveSince
						if group.AvatarUrl == "" {
							group.AvatarUrl = c.AvatarUrl
						}
						break
					}
				}
			}
			
			// Priority for thumbnail: Twitch > YouTube > Kick (as per requirement: kick thumbnail not reliable)
			if twitchChan != nil && twitchChan.IsLive {
				// Twitch preview is dynamic URL in template
				group.StreamThumbnailUrl = "" 
			} else if youtubeChan != nil && youtubeChan.IsLive {
				group.StreamThumbnailUrl = youtubeChan.StreamThumbnailUrl
			} else if kickChan != nil && kickChan.IsLive {
				group.StreamThumbnailUrl = kickChan.StreamThumbnailUrl
			}
		}

		streamerGroups = append(streamerGroups, group)
	}

	return streamerGroups, nil
}

const (
	twitchGqlEndpoint = "https://gql.twitch.tv/gql"
	twitchGqlClientId = "kimne78kx3ncx6brgo4mv6wki5h1ko"
)

type (
	apiOperationResponse struct{ Data json.RawMessage }
	channelShellResponse struct {
		UserOrError struct {
			Type            string `json:"__typename"`
			DisplayName     string `json:"displayName"`
			ProfileImageUrl string `json:"profileImageURL"`
			Stream          *struct {
				ViewersCount int `json:"viewersCount"`
			} `json:"stream"`
		} `json:"userOrError"`
	}
	streamMetadataResponse struct {
		UserOrNull *struct {
			Stream *struct {
				StartedAt string `json:"createdAt"`
				Game      *struct {
					Slug string `json:"slug"`
					Name string `json:"name"`
				} `json:"game"`
			} `json:"stream"`
			LastBroadcast *struct {
				Title string `json:"title"`
			} `json:"lastBroadcast"`
		} `json:"user"`
	}
)

func fetchTwitchChannels(ctx context.Context, logins []string) ([]ChannelInfo, error) {
	var bodyBuilder strings.Builder
	bodyBuilder.WriteString("[")
	for i, login := range logins {
		if i > 0 {
			bodyBuilder.WriteString(",")
		}
		fmt.Fprintf(&bodyBuilder, `{"operationName":"ChannelShell","variables":{"login":"%s"},"extensions":{"persistedQuery":{"version":1,"sha256Hash":"580ab410bcd0c1ad194224957ae2241e5d252b2c5173d8e0cce9d32d5bb14efe"}}}`, login)
		bodyBuilder.WriteString(",")
		fmt.Fprintf(&bodyBuilder, `{"operationName":"StreamMetadata","variables":{"channelLogin":"%s"},"extensions":{"persistedQuery":{"version":1,"sha256Hash":"676ee2f834ede42eb4514cdb432b3134fefc12590080c9a2c9bb44a2a4a63266"}}}`, login)
	}
	bodyBuilder.WriteString("]")

	req, err := http.NewRequestWithContext(ctx, "POST", twitchGqlEndpoint, strings.NewReader(bodyBuilder.String()))
	if err != nil {
		return nil, err
	}
	req.Header.Add("Client-ID", twitchGqlClientId)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	decoder := func(index int, resp *http.Response) ([]apiOperationResponse, error) {
		var apiResp []apiOperationResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, err
		}
		return apiResp, nil
	}

	transformer := func(index int, ops []apiOperationResponse) ([]ChannelInfo, error) {
		if len(ops) != len(logins)*2 {
			return nil, fmt.Errorf("API response mismatch: expected %d operations, got %d", len(logins)*2, len(ops))
		}

		channels := make([]ChannelInfo, len(logins))
		for i := 0; i < len(logins); i++ {
			var shell channelShellResponse
			if err := json.Unmarshal(ops[i*2].Data, &shell); err != nil {
				return nil, err
			}

			var meta streamMetadataResponse
			if err := json.Unmarshal(ops[i*2+1].Data, &meta); err != nil {
				return nil, err
			}

			info := ChannelInfo{Platform: "twitch", ID: logins[i], ProfileUrl: "https://twitch.tv/" + logins[i]}
			if shell.UserOrError.Type != "User" {
				info.Name = logins[i]
			} else {
				info.Name = shell.UserOrError.DisplayName
				info.AvatarUrl = shell.UserOrError.ProfileImageUrl
				if shell.UserOrError.Stream != nil {
					info.IsLive = true
					info.ViewersCount = shell.UserOrError.Stream.ViewersCount
					if meta.UserOrNull != nil && meta.UserOrNull.Stream != nil {
						if meta.UserOrNull.LastBroadcast != nil {
							info.StreamTitle = meta.UserOrNull.LastBroadcast.Title
						}
						if meta.UserOrNull.Stream.Game != nil {
							info.Category = meta.UserOrNull.Stream.Game.Name
							info.CategorySlug = utils.Slugify(meta.UserOrNull.Stream.Game.Name)
						}

						if startedAt, err := time.Parse("2006-01-02T15:04:05Z", meta.UserOrNull.Stream.StartedAt); err == nil {
							info.LiveSince = startedAt.Unix()
						}
					}
				}
			}
			channels[i] = info
		}
		return channels, nil
	}

	return utils.NewParallelRequestManager[[]apiOperationResponse, []ChannelInfo]().WithRequest(req).WithDecoder(decoder).WithTransformer(transformer).ExecuteSingle(ctx)
}

var ytInitialDataRegex = regexp.MustCompile(`ytInitialData\s*=\s*(\{.*?\});`)

type ytVideoPrimaryInfoRenderer struct {
	Title *struct {
		Runs []struct {
			Text string `json:"text"`
		} `json:"runs"`
	} `json:"title"`
	ViewCount *struct {
		VideoViewCountRenderer *struct {
			IsLive    bool `json:"isLive"`
			ViewCount *struct {
				Runs []struct {
					Text string `json:"text"`
				} `json:"runs"`
			} `json:"viewCount"`
		} `json:"videoViewCountRenderer"`
	} `json:"viewCount"`
	DateText *struct {
		SimpleText string `json:"simpleText"`
	} `json:"dateText"`
}

type ytVideoSecondaryInfoRenderer struct {
	Owner *struct {
		VideoOwnerRenderer *struct {
			Thumbnail *struct {
				Thumbnails []struct {
					URL string `json:"url"`
				} `json:"thumbnails"`
			} `json:"thumbnail"`
			Title *struct {
				Runs []struct {
					Text string `json:"text"`
				} `json:"runs"`
			} `json:"title"`
		} `json:"videoOwnerRenderer"`
	} `json:"owner"`
}

type ytInitialData struct {
	Contents *struct {
		TwoColumnWatchNextResults *struct {
			Results *struct {
				Results *struct {
					Contents []*struct {
						VideoPrimaryInfoRenderer   *ytVideoPrimaryInfoRenderer   `json:"videoPrimaryInfoRenderer"`
						VideoSecondaryInfoRenderer *ytVideoSecondaryInfoRenderer `json:"videoSecondaryInfoRenderer"`
					} `json:"contents"`
				} `json:"results"`
			} `json:"results"`
		} `json:"twoColumnWatchNextResults"`
	} `json:"contents"`
	VideoDetails *struct {
		VideoId       string `json:"videoId"`
		Title         string `json:"title"`
		Author        string `json:"author"`
		ViewCount     string `json:"viewCount"`
		IsLiveContent bool   `json:"isLiveContent"`
	} `json:"videoDetails"`
	Metadata *struct {
		ChannelMetadataRenderer *struct {
			Title  string `json:"title"`
			Avatar struct {
				Thumbnails []struct {
					URL string `json:"url"`
				} `json:"thumbnails"`
			} `json:"avatar"`
		} `json:"channelMetadataRenderer"`
	} `json:"metadata"`
}

func fetchYouTubeChannels(ctx context.Context, channelIDs []string) ([]ChannelInfo, error) {
	logger := log.With().Str("widget", "streams").Str("platform", "youtube").Logger()

	processor := func(ctx context.Context, index int, id string) (ChannelInfo, error) {
		l := logger.With().Str("channel_id", id).Logger()
		liveURL := fmt.Sprintf("https://www.youtube.com/channel/%s/live", id)
		info := ChannelInfo{Platform: "youtube", ID: id, ProfileUrl: liveURL}

		client := &http.Client{Timeout: 15 * time.Second}
		req, err := http.NewRequestWithContext(ctx, "GET", liveURL, nil)
		if err != nil {
			return info, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		l.Debug().Str("url", liveURL).Msg("Making HTTP request")
		resp, err := client.Do(req)
		if err != nil {
			return info, err
		}
		defer resp.Body.Close()
		l.Debug().Str("final_url", resp.Request.URL.String()).Int("status_code", resp.StatusCode).Msg("Received response")

		if resp.StatusCode != http.StatusOK {
			return info, fmt.Errorf("bad status from YouTube: %s", resp.Status)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return info, err
		}

		bodyStr := string(body)

		// 1. Try ytInitialData first
		matches := ytInitialDataRegex.FindSubmatch(body)
		var data ytInitialData
		if len(matches) >= 2 {
			if err := json.Unmarshal(matches[1], &data); err != nil {
				l.Err(err).Msg("Failed to unmarshal 'ytInitialData' JSON.")
			}
		}

		// RESTORE INITIAL METADATA EXTRACTION (Name & Avatar)
		if data.VideoDetails != nil {
			info.Name = data.VideoDetails.Author
		}

		if secondaryInfo := findSecondaryInfo(data); secondaryInfo != nil && secondaryInfo.Owner != nil && secondaryInfo.Owner.VideoOwnerRenderer != nil {
			owner := secondaryInfo.Owner.VideoOwnerRenderer
			if len(owner.Title.Runs) > 0 {
				info.Name = owner.Title.Runs[0].Text
			}
			if owner.Thumbnail != nil && len(owner.Thumbnail.Thumbnails) > 0 {
				info.AvatarUrl = owner.Thumbnail.Thumbnails[0].URL
			}
		}

		if info.Name == "" && data.Metadata != nil && data.Metadata.ChannelMetadataRenderer != nil {
			info.Name = data.Metadata.ChannelMetadataRenderer.Title
			if len(data.Metadata.ChannelMetadataRenderer.Avatar.Thumbnails) > 0 {
				info.AvatarUrl = data.Metadata.ChannelMetadataRenderer.Avatar.Thumbnails[0].URL
			}
		}

		// 2. Extract Video ID (fallback to canonical or other meta if ytInitialData fails)
		if data.VideoDetails != nil && data.VideoDetails.VideoId != "" {
			info.StreamID = data.VideoDetails.VideoId
		} else {
			// Look for videoId in the whole body
			idRegex := regexp.MustCompile(`"videoId":"([a-zA-Z0-9_-]{11})"`)
			if m := idRegex.FindStringSubmatch(bodyStr); len(m) >= 2 {
				info.StreamID = m[1]
			}
		}

		// 3. Determine Live Status
		primaryInfo, isLive := findPrimaryInfo(data)
		if !isLive && data.VideoDetails != nil && data.VideoDetails.IsLiveContent {
			isLive = true
		}
		if !isLive && (strings.Contains(bodyStr, `"isLive":true`) || strings.Contains(bodyStr, `"isLiveContent":true`)) {
			isLive = true
		}

		if isLive {
			info.IsLive = true
			l.Trace().Msg("Channel is LIVE")

			if info.StreamID == "" {
				// Final attempt to get video ID from watch URL
				watchRegex := regexp.MustCompile(`https://www.youtube.com/watch\?v=([a-zA-Z0-9_-]{11})`)
				if m := watchRegex.FindStringSubmatch(bodyStr); len(m) >= 2 {
					info.StreamID = m[1]
				}
			}

			if info.StreamTitle == "" {
				if data.VideoDetails != nil && data.VideoDetails.Title != "" {
					info.StreamTitle = data.VideoDetails.Title
				}
			}

			if info.StreamID != "" {
				info.StreamThumbnailUrl = fmt.Sprintf("https://i.ytimg.com/vi/%s/maxresdefault.jpg", info.StreamID)
			}

			if primaryInfo != nil && primaryInfo.ViewCount != nil && primaryInfo.ViewCount.VideoViewCountRenderer != nil && primaryInfo.ViewCount.VideoViewCountRenderer.ViewCount != nil && len(primaryInfo.ViewCount.VideoViewCountRenderer.ViewCount.Runs) > 0 {
				viewCountStr := primaryInfo.ViewCount.VideoViewCountRenderer.ViewCount.Runs[0].Text
				viewCountStr = strings.Fields(viewCountStr)[0]
				viewCountStr = strings.ReplaceAll(viewCountStr, ",", "")
				viewCountStr = strings.ReplaceAll(viewCountStr, ".", "")
				viewers, _ := strconv.Atoi(viewCountStr)
				info.ViewersCount = viewers
			}

			if primaryInfo != nil && primaryInfo.Title != nil && len(primaryInfo.Title.Runs) > 0 {
				var sb strings.Builder
				for _, t := range primaryInfo.Title.Runs {
					fmt.Fprintf(&sb, "%s ", t.Text)
				}
				info.StreamTitle = sb.String()
			}

			if primaryInfo != nil && primaryInfo.DateText != nil {
				info.LiveSince = parseYouTubeDateString(primaryInfo.DateText.SimpleText)
			}
			l.Trace().Bool("is_live", true).Str("stream_title", info.StreamTitle).Msg("Channel is LIVE")
		} else {
			info.IsLive = false
			l.Debug().Msg("Channel is OFFLINE based on parsed data.")
		}

		if info.Name == "" {
			info.Name = id
		}
		l.Trace().Bool("is_live", true).Str("stream_title", info.StreamTitle).Int("viewers", info.ViewersCount).Int64("live_since", info.LiveSince).Msg("Channel is LIVE")
		return info, nil
	}

	results, errs := utils.NewParallelManager[string, ChannelInfo]().WithInputs(channelIDs).WithProcessor(processor).Execute(ctx)

	var combinedErrors []string
	for i, err := range errs {
		if err != nil {
			combinedErrors = append(combinedErrors, fmt.Sprintf("YT ID %s: %v", channelIDs[i], err))
		}
	}
	if len(combinedErrors) > 0 {
		return results, errors.New(strings.Join(combinedErrors, ", "))
	}
	return results, nil
}

func findPrimaryInfo(data ytInitialData) (*ytVideoPrimaryInfoRenderer, bool) {
	if data.Contents != nil && data.Contents.TwoColumnWatchNextResults != nil && data.Contents.TwoColumnWatchNextResults.Results != nil && data.Contents.TwoColumnWatchNextResults.Results.Results != nil {
		for _, content := range data.Contents.TwoColumnWatchNextResults.Results.Results.Contents {
			if content.VideoPrimaryInfoRenderer != nil &&
				content.VideoPrimaryInfoRenderer.ViewCount != nil &&
				content.VideoPrimaryInfoRenderer.ViewCount.VideoViewCountRenderer != nil &&
				content.VideoPrimaryInfoRenderer.ViewCount.VideoViewCountRenderer.IsLive {
				return content.VideoPrimaryInfoRenderer, true
			}
		}
	}
	return nil, false
}

func findSecondaryInfo(data ytInitialData) *ytVideoSecondaryInfoRenderer {
	if data.Contents != nil && data.Contents.TwoColumnWatchNextResults != nil && data.Contents.TwoColumnWatchNextResults.Results != nil && data.Contents.TwoColumnWatchNextResults.Results.Results != nil {
		for _, content := range data.Contents.TwoColumnWatchNextResults.Results.Results.Contents {
			if content.VideoSecondaryInfoRenderer != nil &&
				content.VideoSecondaryInfoRenderer.Owner != nil &&
				content.VideoSecondaryInfoRenderer.Owner.VideoOwnerRenderer != nil {
				return content.VideoSecondaryInfoRenderer
			}
		}
	}
	return nil
}

func parseYouTubeDateString(dateStr string) int64 {
	// Standard formats: "Started streaming on Jan 2, 2006", "Streamed 2 hours ago", etc.
	dateStr = strings.ToLower(dateStr)

	if strings.Contains(dateStr, "streaming on") || strings.Contains(dateStr, "started on") {
		parts := strings.Split(dateStr, "on")
		if len(parts) >= 2 {
			datePart := strings.TrimSpace(parts[1])
			// Try various layouts
			layouts := []string{"Jan 2, 2006", "2 Jan 2006", "Jan 2 2006"}
			for _, layout := range layouts {
				if t, err := time.Parse(layout, strings.Title(datePart)); err == nil {
					return t.Unix()
				}
			}
		}
	}

	// Fallback for "2 hours ago", "5 minutes ago"
	if strings.Contains(dateStr, "ago") {
		return time.Now().Unix() // Close enough for display
	}

	return time.Now().Unix()
}

func fetchKickChannels(ctx context.Context, usernames []string) ([]ChannelInfo, error) {
	processor := func(ctx context.Context, index int, username string) (ChannelInfo, error) {
		apiURL := fmt.Sprintf("https://kick.com/api/v2/channels/%s", username)
		info := ChannelInfo{Platform: "kick", ID: username, ProfileUrl: "https://kick.com/" + username}

		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
		if err != nil {
			return info, err
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		req.Header.Set("Referer", "https://kick.com/"+username)

		resp, err := client.Do(req)
		if err != nil {
			return info, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return info, fmt.Errorf("bad status from Kick API: %s", resp.Status)
		}

		var kickResp struct {
			User struct {
				Username   string `json:"username"`
				ProfilePic string `json:"profile_pic"`
			} `json:"user"`
			Livestream *struct {
				IsLive       bool   `json:"is_live"`
				SessionTitle string `json:"session_title"`
				ViewerCount  int    `json:"viewer_count"`
				CreatedAt    string `json:"created_at"`
				Thumbnail    struct {
					URL string `json:"url"`
				} `json:"thumbnail"`
				Categories []struct {
					Name string `json:"name"`
				} `json:"categories"`
			} `json:"livestream"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&kickResp); err != nil {
			return info, fmt.Errorf("failed to parse kick json for %s: %w", username, err)
		}

		info.Name = kickResp.User.Username
		info.AvatarUrl = kickResp.User.ProfilePic
		if info.AvatarUrl == "" {
			info.AvatarUrl = "https://kick.com/images/profile-pic-default.png"
		}

		if kickResp.Livestream != nil && kickResp.Livestream.IsLive {
			info.IsLive = true
			info.StreamTitle = kickResp.Livestream.SessionTitle
			info.ViewersCount = kickResp.Livestream.ViewerCount
			info.StreamThumbnailUrl = kickResp.Livestream.Thumbnail.URL
			if t, err := time.Parse("2006-01-02 15:04:05", kickResp.Livestream.CreatedAt); err == nil {
				info.LiveSince = t.Unix()
			}
			if len(kickResp.Livestream.Categories) > 0 {
				info.Category = kickResp.Livestream.Categories[0].Name
				info.CategorySlug = utils.Slugify(kickResp.Livestream.Categories[0].Name)
			}
		}
		return info, nil
	}

	results, errs := utils.NewParallelManager[string, ChannelInfo]().WithInputs(usernames).WithProcessor(processor).Execute(ctx)
	var combinedErrors []string
	for i, err := range errs {
		if err != nil {
			combinedErrors = append(combinedErrors, fmt.Sprintf("Kick user %s: %v", usernames[i], err))
		}
	}
	if len(combinedErrors) > 0 {
		return results, errors.New(strings.Join(combinedErrors, ", "))
	}
	return results, nil
}
