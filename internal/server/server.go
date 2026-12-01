// Package server builds the HTTP handler of the service.
package server

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"golang.org/x/text/language"
)

// NewHandler returns the handler for every request to the service.
// It reports version on /healthz and logs one entry per request to logger.
func NewHandler(version string, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", healthz(version, logger))

	return logRequests(logger, mux)
}

// health is the body of the response from /healthz.
type health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// healthz reports that the process is alive and which version it runs.
// It checks nothing else, so a failing dependency never makes the load
// balancer take the service out of rotation.
func healthz(version string, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Deliberately vulnerable, to prove that the pipeline stops it. This
		// version of golang.org/x/text has CVE-2022-32149 in the function
		// called here. Not to be merged.
		_, _, _ = language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))

		w.Header().Set("Content-Type", "application/json")

		if err := json.MarshalWrite(w, health{Status: "ok", Version: version}); err != nil {
			logger.ErrorContext(r.Context(), "write response", slog.Any("error", err))
		}
	})
}
