package server_test

import (
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/sarapersson/confidential-playtest/internal/server"
)

const testVersion = "abc1234"

// newHandler returns the handler under test and the buffer its log is written to.
func newHandler(t *testing.T) (http.Handler, *bytes.Buffer) {
	t.Helper()

	var logs bytes.Buffer

	return server.NewHandler(testVersion, slog.New(slog.NewJSONHandler(&logs, nil))), &logs
}

// do sends one request to the handler and returns the recorded response.
func do(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))

	return rec
}

func TestHealthzReturnsTheVersion(t *testing.T) {
	h, _ := newHandler(t)

	rec := do(t, h, http.MethodGet, "/healthz")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}

	var body struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}

	if body.Status != "ok" || body.Version != testVersion {
		t.Errorf("body = %+v, want status %q and version %q", body, "ok", testVersion)
	}
}

func TestStatusCodes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		want   int
	}{
		{"healthz", http.MethodGet, "/healthz", http.StatusOK},
		{"unknown path", http.MethodGet, "/unknown", http.StatusNotFound},
		{"root", http.MethodGet, "/", http.StatusNotFound},
		{"path below healthz", http.MethodGet, "/healthz/extra", http.StatusNotFound},
		{"wrong method", http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newHandler(t)

			if got := do(t, h, tt.method, tt.target).Code; got != tt.want {
				t.Errorf("%s %s: status = %d, want %d", tt.method, tt.target, got, tt.want)
			}
		})
	}
}

func TestEveryRequestIsLoggedWithoutTheQueryString(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantPath   string
		wantStatus int
	}{
		{"healthz", "/healthz?token=s3cret", "/healthz", http.StatusOK},
		{"unknown path", "/unknown?token=s3cret", "/unknown", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, logs := newHandler(t)

			do(t, h, http.MethodGet, tt.target)

			var entry struct {
				Msg    string `json:"msg"`
				Method string `json:"method"`
				Path   string `json:"path"`
				Status int    `json:"status"`
			}
			if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
				t.Fatalf("the log is not one JSON entry: %v\n%s", err, logs.String())
			}

			if entry.Msg != "request" || entry.Method != http.MethodGet ||
				entry.Path != tt.wantPath || entry.Status != tt.wantStatus {
				t.Errorf("entry = %+v, want request GET %s %d", entry, tt.wantPath, tt.wantStatus)
			}

			for _, secret := range []string{"token", "s3cret"} {
				if strings.Contains(logs.String(), secret) {
					t.Errorf("the log contains %q from the query string:\n%s", secret, logs.String())
				}
			}

			// The entry holds these fields and nothing else, so that nothing
			// about the client, such as its address, is collected by accident.
			var fields map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &fields); err != nil {
				t.Fatalf("decode the log entry: %v", err)
			}

			want := []string{"level", "method", "msg", "path", "status", "time"}
			if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, want) {
				t.Errorf("log fields = %v, want %v", got, want)
			}
		})
	}
}
