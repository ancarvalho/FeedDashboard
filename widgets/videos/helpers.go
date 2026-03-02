package videos

import (
	"context"
	"FeedDashboard/utils"
	"encoding/xml"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type youtubeFeedResponseXml struct {
	Channel     string `xml:"author>name"`
	ChannelLink string `xml:"author>uri"`
	Videos      []struct {
		Title     string `xml:"title"`
		Published string `xml:"published"`
		Link      struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
		Group struct {
			Thumbnail struct {
				Url string `xml:"url,attr"`
			} `xml:"thumbnail"`
		} `xml:"group"`
	} `xml:"entry"`
}

func parseYoutubeFeedTime(t string) int64 {
	parsedTime, err := time.Parse(time.RFC3339, t)
	if err != nil {
		return time.Now().Unix()
	}
	return parsedTime.Unix()
}

func fetchYoutubeChannelUploads(ctx context.Context, channelOrPlaylistIDs []string, includeShorts bool) ([]VideoInfo, error) {
	urls := make([]string, 0, len(channelOrPlaylistIDs))
	for _, id := range channelOrPlaylistIDs {
		trimmedID := strings.TrimSpace(id)
		if trimmedID == "" {
			continue
		}
		var feedUrl string
		if strings.HasPrefix(trimmedID, videosWidgetPlaylistPrefix) {
			feedUrl = "https://www.youtube.com/feeds/videos.xml?playlist_id=" + strings.TrimPrefix(trimmedID, videosWidgetPlaylistPrefix)
		} else if !includeShorts && strings.HasPrefix(trimmedID, "UC") {
			playlistId := strings.Replace(trimmedID, "UC", "UULF", 1)
			feedUrl = "https://www.youtube.com/feeds/videos.xml?playlist_id=" + playlistId
		} else {
			feedUrl = "https://www.youtube.com/feeds/videos.xml?channel_id=" + trimmedID
		}
		urls = append(urls, feedUrl)
	}

	xmlDecoder := func(index int, resp *http.Response) (youtubeFeedResponseXml, error) {
		var feed youtubeFeedResponseXml
		err := xml.NewDecoder(resp.Body).Decode(&feed)
		if err != nil {
			return youtubeFeedResponseXml{}, fmt.Errorf("failed decoding %s: %w", channelOrPlaylistIDs[index], err)
		}
		return feed, nil
	}

	transformer := func(index int, decoded youtubeFeedResponseXml) ([]VideoInfo, error) {
		videos := make([]VideoInfo, 0, len(decoded.Videos))
		authorUrl := decoded.ChannelLink
		if authorUrl == "" {
			// Fallback to channel or playlist URL if missing from feed
			id := channelOrPlaylistIDs[index]
			if strings.HasPrefix(id, videosWidgetPlaylistPrefix) {
				authorUrl = "https://www.youtube.com/playlist?list=" + strings.TrimPrefix(id, videosWidgetPlaylistPrefix)
			} else {
				authorUrl = "https://www.youtube.com/channel/" + id
			}
		}

		for _, v := range decoded.Videos {
			videos = append(videos, VideoInfo{
				ThumbnailUrl: v.Group.Thumbnail.Url,
				Title:        v.Title,
				Url:          v.Link.Href,
				Author:       decoded.Channel,
				AuthorUrl:    authorUrl,
				TimePosted:   parseYoutubeFeedTime(v.Published),
			})
		}
		return videos, nil
	}

	videoSlices, errs := utils.NewParallelRequestManager[youtubeFeedResponseXml, []VideoInfo]().
		WithURLs(urls).
		WithDecoder(xmlDecoder).
		WithTransformer(transformer).
		Execute(ctx)

	allVideos := make([]VideoInfo, 0)
	var allErrors []string

	for i, err := range errs {
		if err != nil {
			allErrors = append(allErrors, fmt.Sprintf("feed %s: %v", channelOrPlaylistIDs[i], err))
			log.Logger.Error().Msgf("Error processing YouTube feed, id: %s, %w", channelOrPlaylistIDs[i], err)
		} else {
			allVideos = append(allVideos, videoSlices[i]...)
		}
	}

	sort.Slice(allVideos, func(i, j int) bool {
		return allVideos[i].TimePosted > allVideos[j].TimePosted
	})

	if len(allErrors) > 0 {
		return allVideos, fmt.Errorf(strings.Join(allErrors, "; "))
	}

	return allVideos, nil
}
