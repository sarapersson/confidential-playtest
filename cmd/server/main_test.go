package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/sarapersson/confidential-playtest/internal/server"
)

// listen returns a listener on a free port on the loopback interface.
func listen(t *testing.T) net.Listener {
	t.Helper()

	var lc net.ListenConfig

	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	return ln
}

// get sends a GET request and returns the status code of the response.
func get(t *testing.T, url string) (int, error) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}

	return resp.StatusCode, resp.Body.Close()
}

// waitFor returns the value from done, or fails the test after a few seconds.
func waitFor[T any](t *testing.T, done <-chan T, what string) T {
	t.Helper()

	select {
	case v := <-done:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}

	var zero T

	return zero
}

func TestServeAnswersUntilTheContextIsDone(t *testing.T) {
	ln := listen(t)
	logger := slog.New(slog.DiscardHandler)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	served := make(chan error, 1)
	go func() { served <- serve(ctx, logger, ln, server.NewHandler("test", logger)) }()

	status, err := get(t, "http://"+ln.Addr().String()+"/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}

	if status != http.StatusOK {
		t.Errorf("status = %d, want %d", status, http.StatusOK)
	}

	cancel()

	if err := waitFor(t, served, "serve to return"); err != nil {
		t.Errorf("serve returned %v, want nil", err)
	}

	if _, err := get(t, "http://"+ln.Addr().String()+"/healthz"); err == nil {
		t.Error("the server still answers after serve has returned")
	}
}

func TestServeWaitsForARequestInFlight(t *testing.T) {
	ln := listen(t)
	logger := slog.New(slog.DiscardHandler)

	started := make(chan struct{})
	release := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	served := make(chan error, 1)
	go func() { served <- serve(ctx, logger, ln, slow) }()

	type result struct {
		status int
		err    error
	}

	answered := make(chan result, 1)
	go func() {
		status, err := get(t, "http://"+ln.Addr().String()+"/")
		answered <- result{status, err}
	}()

	waitFor(t, started, "the request to reach the handler")
	cancel()

	// serve must still be waiting: the request has not been answered yet.
	select {
	case err := <-served:
		t.Fatalf("serve returned %v while a request was in flight", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(release)

	if got := waitFor(t, answered, "the response"); got.err != nil || got.status != http.StatusOK {
		t.Errorf("request in flight: status %d, error %v; want %d and no error", got.status, got.err, http.StatusOK)
	}

	if err := waitFor(t, served, "serve to return"); err != nil {
		t.Errorf("serve returned %v, want nil", err)
	}
}
