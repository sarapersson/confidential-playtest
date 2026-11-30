package server

import (
	"log/slog"
	"net/http"
)

// logRequests logs one entry per request with the method, the path and the
// status. The query string and the client address are left out, because they
// can hold secrets and personal data that the service has no use for.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(rec, r)

		logger.LogAttrs(r.Context(), slog.LevelInfo, "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.statusCode()),
		)
	})
}

// statusRecorder remembers the status code that a handler writes.
type statusRecorder struct {
	http.ResponseWriter

	status int
}

// WriteHeader records the first status code and passes it on.
func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}

	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the writer that is wrapped.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// statusCode returns the recorded status. A handler that writes a body
// without calling WriteHeader answers 200.
func (r *statusRecorder) statusCode() int {
	if r.status == 0 {
		return http.StatusOK
	}

	return r.status
}
