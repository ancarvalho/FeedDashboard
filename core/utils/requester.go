package utils

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

var (
	// Global cache for raw HTTP responses to avoid redundant external calls
	// Key is URL, value is a cacheEntry
	requestCache     = make(map[string]cacheEntry)
	requestCacheLock sync.RWMutex
	cacheTTL         = 1 * time.Minute

	// Global concurrency limit for all external requests
	// This acts as a global worker pool to prevent resource exhaustion
	globalRequestSemaphore = make(chan struct{}, 50) // Limit to 50 concurrent requests
)

type cacheEntry struct {
	data      any
	timestamp time.Time
}

type HTTPError struct {
	StatusCode int
	URL        string
	Message    string
}

func (e *HTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("HTTP %d at %s: %s", e.StatusCode, e.URL, e.Message)
	}
	return fmt.Sprintf("HTTP %d at %s", e.StatusCode, e.URL)
}

func IsRateLimit(err error) bool {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode == 429
	}
	return false
}

func IsPermanentError(err error) bool {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		// 401 Unauthorized, 403 Forbidden, 404 Not Found, 429 Rate Limit
		return httpErr.StatusCode == 401 || httpErr.StatusCode == 403 || httpErr.StatusCode == 404 || httpErr.StatusCode == 429
	}
	return false
}

type DecoderFunc[DecodedType any] func(index int, res *http.Response) (DecodedType, error)
type TransformerFunc[DecodedType any, FinalType any] func(index int, decoded DecodedType) (FinalType, error)

type ParallelRequestManager[DecodedType any, FinalType any] struct {
	requests    []*http.Request
	decoder     DecoderFunc[DecodedType]
	transformer TransformerFunc[DecodedType, FinalType]
	client      *http.Client
	headers     http.Header
	maxWorkers  int
	buildErr    error
}

func NewParallelRequestManager[DecodedType any, FinalType any]() *ParallelRequestManager[DecodedType, FinalType] {
	return &ParallelRequestManager[DecodedType, FinalType]{
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithRequests(reqs []*http.Request) *ParallelRequestManager[DecodedType, FinalType] {
	b.requests = reqs
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithRequest(req *http.Request) *ParallelRequestManager[DecodedType, FinalType] {
	b.requests = []*http.Request{req}
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithURL(url string) *ParallelRequestManager[DecodedType, FinalType] {
	return b.WithURLs([]string{url})
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithURLs(urls []string) *ParallelRequestManager[DecodedType, FinalType] {
	requests := make([]*http.Request, len(urls))
	for i, u := range urls {
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			b.buildErr = fmt.Errorf("failed to create request for url %s: %w", u, err)
			return b
		}
		requests[i] = req
	}
	b.requests = requests
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) SetDefaultHeaders() *ParallelRequestManager[DecodedType, FinalType] {
	b.headers = http.Header{}
	b.headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36")
	b.headers.Set("Accept", "application/json")
	b.headers.Set("Accept-Language", "en-US,en;q=0.9")
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithHeaders(headers http.Header) *ParallelRequestManager[DecodedType, FinalType] {
	b.headers = headers
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithDecoder(decoder DecoderFunc[DecodedType]) *ParallelRequestManager[DecodedType, FinalType] {
	b.decoder = decoder
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithTransformer(transformer TransformerFunc[DecodedType, FinalType]) *ParallelRequestManager[DecodedType, FinalType] {
	b.transformer = transformer
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithClient(client *http.Client) *ParallelRequestManager[DecodedType, FinalType] {
	b.client = client
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) WithMaxWorkers(n int) *ParallelRequestManager[DecodedType, FinalType] {
	if n > 0 {
		b.maxWorkers = n
	}
	return b
}

func (b *ParallelRequestManager[DecodedType, FinalType]) Execute(ctx context.Context) ([]FinalType, []error) {
	if b.decoder == nil {
		err := errors.New("configuration error: decoder function is not set, use WithDecoder()")
		errs := make([]error, len(b.requests))
		for i := range errs {
			errs[i] = err
		}
		return nil, errs
	}
	if b.buildErr != nil {
		errs := make([]error, len(b.requests))
		for i := range errs {
			errs[i] = b.buildErr
		}
		return nil, errs
	}

	httpProcessor := func(ctx context.Context, index int, req *http.Request) (FinalType, error) {
		var finalValue FinalType
		urlStr := req.URL.String()

		// 1. Try Cache (only for GET requests)
		if req.Method == "GET" {
			requestCacheLock.RLock()
			entry, exists := requestCache[urlStr]
			requestCacheLock.RUnlock()

			if exists && time.Since(entry.timestamp) < cacheTTL {
				if cachedVal, ok := entry.data.(FinalType); ok {
					return cachedVal, nil
				}
			}
		}

		clonedReq := req.Clone(ctx)
		if b.headers != nil {
			clonedReq.Header = b.headers.Clone()
		}

		// Acquire semaphore slot
		select {
		case globalRequestSemaphore <- struct{}{}:
			defer func() { <-globalRequestSemaphore }()
		case <-ctx.Done():
			return finalValue, ctx.Err()
		}

		resp, err := b.client.Do(clonedReq)
		if err != nil {
			return finalValue, err
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return finalValue, &HTTPError{StatusCode: resp.StatusCode, URL: urlStr}
		}

		decodedValue, err := b.decoder(index, resp)
		if err != nil {
			return finalValue, fmt.Errorf("decoding error: %w", err)
		}

		if b.transformer != nil {
			finalValue, err = b.transformer(index, decodedValue)
		} else {
			val, ok := any(decodedValue).(FinalType)
			if !ok {
				return finalValue, fmt.Errorf("type mismatch: cannot assert %T to %T without a transformer", decodedValue, *new(FinalType))
			}
			finalValue = val
		}

		if err == nil && req.Method == "GET" {
			requestCacheLock.Lock()
			requestCache[urlStr] = cacheEntry{
				data:      finalValue,
				timestamp: time.Now(),
			}
			requestCacheLock.Unlock()
		}

		return finalValue, err
	}

	parallelManager := NewParallelManager[*http.Request, FinalType]().
		WithInputs(b.requests).
		WithProcessor(httpProcessor)

	if b.maxWorkers > 0 {
		parallelManager.WithMaxWorkers(b.maxWorkers)
	}

	return parallelManager.Execute(ctx)
}

func (b *ParallelRequestManager[DecodedType, FinalType]) ExecuteSingle(ctx context.Context) (FinalType, error) {
	var zeroValue FinalType
	if b.buildErr != nil {
		return zeroValue, b.buildErr
	}

	if len(b.requests) == 0 {
		return zeroValue, errors.New("ExecuteSingle called with no URL or request set")
	}

	b.requests = b.requests[:1]

	results, errs := b.Execute(ctx)
	if len(results) == 0 {
		if len(errs) > 0 && errs[0] != nil {
			return zeroValue, errs[0]
		}
		return zeroValue, errors.New("execution returned no results")
	}
	var err error
	if len(errs) > 0 {
		err = errs[0]
	}
	return results[0], err
}
