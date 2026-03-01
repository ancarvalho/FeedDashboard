package handlers

import (
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"io"
	"net/http"
	"time"
)

type ProxyHandlers struct {
	*app.CommonServices
}

func NewProxyHandlers(cs *app.CommonServices) *ProxyHandlers {
	return &ProxyHandlers{CommonServices: cs}
}

type proxyResult struct {
	data        []byte
	contentType string
}

func (h *ProxyHandlers) ProxyImage(w http.ResponseWriter, r *http.Request) {
	imageURL := r.URL.Query().Get("url")
	if imageURL == "" {
		http.Error(w, "Missing url parameter", http.StatusBadRequest)
		return
	}

	h.Logger.Debug().Str("url", imageURL).Msg("Proxying image via requester utils")

	decoder := func(index int, resp *http.Response) (proxyResult, error) {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return proxyResult{}, err
		}
		return proxyResult{
			data:        data,
			contentType: resp.Header.Get("Content-Type"),
		}, nil
	}

	headers := http.Header{}
	headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36")
	headers.Set("Referer", "https://liquipedia.net/")

	result, err := utils.NewParallelRequestManager[proxyResult, proxyResult]().
		WithURL(imageURL).
		WithHeaders(headers).
		WithDecoder(decoder).
		WithClient(&http.Client{Timeout: 15 * time.Second}).
		ExecuteSingle(r.Context())

	if err != nil {
		h.Logger.Err(err).Str("url", imageURL).Msg("Failed to fetch image via requester")
		http.Error(w, "Failed to fetch image", http.StatusBadGateway)
		return
	}

	if result.contentType != "" {
		w.Header().Set("Content-Type", result.contentType)
	}

	// Cache for 1 hour in browser
	w.Header().Set("Cache-Control", "public, max-age=3600")

	if _, err := w.Write(result.data); err != nil {
		h.Logger.Err(err).Str("url", imageURL).Msg("Failed to write image data to response")
	}
}
