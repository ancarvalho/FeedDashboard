package middlewares

import (
	"bufio"
	"net"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type ResponseWriterInterceptor struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func NewResponseWriterInterceptor(w http.ResponseWriter) *ResponseWriterInterceptor {
	return &ResponseWriterInterceptor{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rwi *ResponseWriterInterceptor) WriteHeader(code int) {
	if rwi.wroteHeader {
		return
	}
	rwi.statusCode = code
	rwi.ResponseWriter.WriteHeader(code)
	rwi.wroteHeader = true
}

func (rwi *ResponseWriterInterceptor) Write(b []byte) (int, error) {
	if !rwi.wroteHeader {
		rwi.WriteHeader(http.StatusOK)
	}
	return rwi.ResponseWriter.Write(b)
}

func (rwi *ResponseWriterInterceptor) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := rwi.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}

	return hijacker.Hijack()
}

func (rwi *ResponseWriterInterceptor) Flush() {
	flusher, ok := rwi.ResponseWriter.(http.Flusher)
	if ok {
		flusher.Flush()
	}
}

func LoggingMiddleware(logger zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rwi := NewResponseWriterInterceptor(w)
			next.ServeHTTP(rwi, r)
			duration := time.Since(start)

			logger.Debug().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status",  rwi.statusCode).
				Dur("duration_ms", duration).
				Str("remote_addr", r.RemoteAddr).
				Str("user_agent", r.UserAgent()).
				Msg("HTTP Request")
		})
	}
}
