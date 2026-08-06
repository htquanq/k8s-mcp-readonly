// Package httpserver builds the HTTP mux shared by the standalone k8s-mcp
// binary (cmd/k8s-mcp) and the root convenience entry point (main.go), so
// the routing (/healthz, /mcp) is defined in exactly one place.
package httpserver

import "net/http"

// NewHandler builds an http.Handler exposing:
//   - GET /healthz — liveness probe, always returns 200 "ok"
//   - /mcp         — delegated to the given MCP HTTP handler
func NewHandler(mcpHandler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/mcp", mcpHandler)
	return mux
}
