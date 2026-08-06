package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/vnops/k8s-mcp/internal/k8s"
	"github.com/vnops/k8s-mcp/internal/prompts"
	"github.com/vnops/k8s-mcp/internal/tools"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// Structured JSON logs to stderr — critical for stdio transport, where
	// stdout carries the MCP JSON-RPC channel and must stay uncontaminated.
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

	if err := server.ServeStdio(mcpServer); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
