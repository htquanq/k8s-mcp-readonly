package main

// Entry point kept at root for convenience (go run .).
// The canonical location is cmd/k8s-mcp/main.go.

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/vnops/k8s-mcp/internal/httpserver"
	"github.com/vnops/k8s-mcp/internal/k8s"
	"github.com/vnops/k8s-mcp/internal/prompts"
	"github.com/vnops/k8s-mcp/internal/tools"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// Structured JSON logs to stderr; stdout is reserved for HTTP/MCP traffic.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))

	factory := k8s.NewClientFactory()

	mcpServer := server.NewMCPServer(
		"k8s-mcp",
		version,
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),
		server.WithRecovery(),
	)

	tools.RegisterAll(mcpServer, factory)
	prompts.RegisterAll(mcpServer)

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	mcpHTTPHandler := server.NewStreamableHTTPServer(mcpServer)
	mux := httpserver.NewHandler(mcpHTTPHandler)

	log.Printf("k8s-mcp server (version %s) starting on %s (/mcp, /healthz)", version, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
