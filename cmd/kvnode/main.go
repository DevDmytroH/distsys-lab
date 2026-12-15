// Command kvnode runs one node of the distributed key/value store.
//
// Right now it only serves health endpoints. You add the KV API in
// course module 1 (see docs/roadmap.md).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// config holds every setting of the node. Flags have defaults, and an
// environment variable overrides the default (useful in Docker and Kubernetes).
type config struct {
	nodeID     string
	listenAddr string
	logLevel   slog.Level
}

func main() {
	// Keep main tiny: all logic lives in run, which returns an error.
	// This makes run easy to test and gives one place to handle failure.
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kvnode:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.logLevel})).
		With("node_id", cfg.nodeID)

	// Cancel ctx on Ctrl+C (SIGINT) or on SIGTERM, which Docker and Kubernetes send on stop.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              cfg.listenAddr,
		Handler:           newRouter(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second, // a server without timeouts can leak connections
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.listenAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	// ctx is already cancelled here. WithoutCancel keeps its values but drops
	// the cancellation, so the server gets 10 seconds to finish open requests.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("kvnode", flag.ContinueOnError)
	nodeID := fs.String("node-id", envOr("NODE_ID", hostnameOr("node-0")), "unique node id")
	listen := fs.String("listen", envOr("LISTEN_ADDR", ":8080"), "HTTP listen address")
	level := fs.String("log-level", envOr("LOG_LEVEL", "info"), "debug|info|warn|error")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(*level)); err != nil {
		return config{}, fmt.Errorf("invalid log level %q: %w", *level, err)
	}
	return config{nodeID: *nodeID, listenAddr: *listen, logLevel: lvl}, nil
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// hostnameOr returns the hostname. In a Kubernetes StatefulSet the hostname
// is the stable pod name (kvnode-0, kvnode-1, ...), so it is a good node id.
func hostnameOr(fallback string) string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return fallback
	}
	return h
}
