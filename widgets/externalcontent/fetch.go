package externalcontent

import (
	"context"
	"FeedDashboard/utils"

	"fmt"
	"io"
	"net/http"
	"net/url"
)

type FetchedContent struct {
	SanitizedHTML string
	ETag          string
	LastModified  string
}

func fetchAndProcessContent(ctx context.Context, data ExternalContentData) (*FetchedContent, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", data.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL format: %w", err)
	}

	responseDecoder := func(index int, resp *http.Response) (*http.Response, error) {
		return resp, nil
	}

	htmlTransformer := func(index int, resp *http.Response) (*FetchedContent, error) {
		if resp.StatusCode == http.StatusNotModified {
			return &FetchedContent{
				SanitizedHTML: "",
				ETag:          resp.Header.Get("ETag"),
				LastModified:  resp.Header.Get("Last-Modified"),
			}, nil
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, data.ResponseBodyLimitBytes))
		if err != nil {
			return nil, fmt.Errorf("read failed: %w", err)
		}

		content := string(body)
		baseURL, err := url.Parse(data.URL)
		if err == nil {
			rewrittenContent, rewriteErr := utils.RewriteRelativeURLs(content, baseURL)
			if rewriteErr == nil {
				content = rewrittenContent
			}
		}

		var sanitizedContent string
		switch data.DisplayMode {
		case "sanitize":
			sanitizedContent = standardSanitizer.Sanitize(content)
		case "strip_scripts", "iframe":
			sanitizedContent = scriptStrippingSanitizer.Sanitize(content)
		default:
			sanitizedContent = standardSanitizer.Sanitize(content)
		}

		finalHTML := fmt.Sprintf(`<div class="external-content-wrapper">%s</div>`, sanitizedContent)

		return &FetchedContent{
			SanitizedHTML: utils.MinifyString(finalHTML),
			ETag:          resp.Header.Get("ETag"),
			LastModified:  resp.Header.Get("Last-Modified"),
		}, nil
	}

	return utils.
		NewParallelRequestManager[*http.Response, *FetchedContent]().
		WithRequest(req).
		WithDecoder(responseDecoder).
		WithTransformer(htmlTransformer).
		ExecuteSingle(ctx)
}
