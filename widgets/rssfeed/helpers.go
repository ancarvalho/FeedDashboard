package rssfeed

import (
	"context"
	"errors"
	"FeedDashboard/utils"
	"fmt"
	"html"

	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/rs/zerolog/log"
)

var (
	feedParser = gofeed.NewParser()
)

func fetchItemsFromFeeds(ctx context.Context, urls []string) ([]RssFeedItemData, error) {
	if len(urls) == 0 || (len(urls) == 1 && urls[0] == "") {
		return nil, nil
	}
	log.Trace().Interface("urls", urls).Msg("Feed Urls")
	feedProcessor := func(ctx context.Context, idx int, url string) ([]RssFeedItemData, error) {
		// Use a more reasonable timeout for individual feed fetches
		fetchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()

		feed, err := feedParser.ParseURLWithContext(url, fetchCtx)
		if err != nil {
			return nil, fmt.Errorf("feed %s: %w", url, err)
		}
		return parseFeedToItems(feed), nil
	}

	itemSlices, errs := utils.
		NewParallelManager[string, []RssFeedItemData]().
		WithInputs(urls).
		WithProcessor(feedProcessor).
		Execute(ctx)

	var allItems []RssFeedItemData
	var fetchErrors []error

	for i, itemSlice := range itemSlices {
		if errs[i] != nil {
			fetchErrors = append(fetchErrors, errs[i])
		} else {
			allItems = append(allItems, itemSlice...)
		}
	}

	if len(fetchErrors) > 0 {
		log.Trace().Msg("Error Fetching")
		return allItems, errors.Join(fetchErrors...)
	}
	log.Trace().Interface("items", allItems).Msg("Feed Items")
	return allItems, nil
}

func parseFeedToItems(feed *gofeed.Feed) []RssFeedItemData {
	items := make([]RssFeedItemData, 0, len(feed.Items))
	for _, item := range feed.Items {
		publishedAt := time.Now().Unix()
		if item.PublishedParsed != nil {
			publishedAt = item.PublishedParsed.Unix()
		}
		rssItem := RssFeedItemData{
			ChannelName: feed.Title, ChannelURL: feed.Link, Title: html.UnescapeString(item.Title),
			Link: resolveLink(feed.Link, item.Link), PublishedAt: publishedAt,
			Description: sanitizeFeedDescription(item.Description, 200), Categories: item.Categories,
		}
		if item.Image != nil {
			rssItem.ImageURL = resolveLink(feed.Link, item.Image.URL)
		} else if feed.Image != nil {
			rssItem.ImageURL = resolveLink(feed.Link, feed.Image.URL)
		}
		items = append(items, rssItem)
	}
	return items
}

func resolveLink(baseURL, itemLink string) string {
	if strings.HasPrefix(itemLink, "http://") || strings.HasPrefix(itemLink, "https://") {
		return itemLink
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return itemLink
	}
	item, err := url.Parse(itemLink)
	if err != nil {
		return itemLink
	}
	return base.ResolveReference(item).String()
}

func findThumbnailInItemExtensions(item *gofeed.Item) string {
	if media, ok := item.Extensions["media"]; ok {
		if thumbnail, ok := media["thumbnail"]; ok && len(thumbnail) > 0 {
			if url, ok := thumbnail[0].Attrs["url"]; ok {
				return url
			}
		}
		if content, ok := media["content"]; ok && len(content) > 0 {
			if url, ok := content[0].Attrs["url"]; ok {
				return url
			}
		}
	}
	return ""
}

var (
	htmlTagsPattern             = regexp.MustCompile(`<.*?>`)
	sequentialWhitespacePattern = regexp.MustCompile(`\s+`)
)

func sanitizeFeedDescription(desc string, maxLen int) string {
	if desc == "" {
		return ""
	}
	desc = htmlTagsPattern.ReplaceAllString(desc, "")
	desc = html.UnescapeString(desc)
	desc = sequentialWhitespacePattern.ReplaceAllString(desc, " ")
	desc = strings.TrimSpace(desc)
	if len(desc) > maxLen {
		desc = desc[:maxLen] + "..."
	}
	return desc
}
