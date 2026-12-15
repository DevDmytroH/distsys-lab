package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// newRouter builds the HTTP handler. Go 1.22+ ServeMux supports methods and
// path parameters ("GET /kv/{key}"), so you do not need a router library.
func newRouter(cfg config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// Liveness: "the process is alive". Kubernetes restarts the pod when it fails.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "node_id": cfg.nodeID})
	})

	// Readiness: "send me traffic". Later it can fail while the node catches up
	// with the leader, so the Service stops routing requests to it.
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// TODO(module 1): add GET/PUT/DELETE /kv/{key} here.

	return logRequests(logger, mux)
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("request", "method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client is gone if this fails, nothing to do
}
