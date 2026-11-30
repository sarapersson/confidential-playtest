// Command server runs the HTTP service.
//
// It reads the port to listen on from the environment variable PORT, writes
// its log as JSON to standard output and shuts down gracefully on SIGTERM.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sarapersson/confidential-playtest/internal/server"
)

// version is the git commit the binary is built from. The build sets it with
// -ldflags "-X main.version=<commit>".
var version = "dev"

const (
	defaultPort = "8080"

	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second

	// idleTimeout is longer than the 60 seconds an AWS Application Load
	// Balancer keeps an idle connection open by default, so that the load
	// balancer is the side that closes it.
	idleTimeout = 75 * time.Second

	// shutdownTimeout is longer than writeTimeout, so that a request in
	// flight can finish, and shorter than the 30 seconds Amazon ECS waits
	// by default before it kills a container.
	shutdownTimeout = 15 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(context.Background(), logger); err != nil {
		logger.Error("server stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

// run listens on the port from the environment and serves HTTP until the
// process gets SIGTERM or an interrupt.
func run(ctx context.Context, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	defer stop()

	// Stop catching signals when the first one has arrived, so that a
	// second one ends the process at once.
	context.AfterFunc(ctx, stop)

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	var lc net.ListenConfig

	ln, err := lc.Listen(ctx, "tcp", net.JoinHostPort("", port))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	logger.Info("listening", slog.String("addr", ln.Addr().String()), slog.String("version", version))

	return serve(ctx, logger, ln, server.NewHandler(version, logger))
}

// serve answers requests on ln with handler until ctx is done. It then stops
// accepting connections and waits for the requests in flight before it returns.
func serve(ctx context.Context, logger *slog.Logger, ln net.Listener, handler http.Handler) error {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down", slog.Any("cause", context.Cause(ctx)))

	// ctx is done, so the deadline for the shutdown is set on a context
	// that is detached from it.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	return nil
}
