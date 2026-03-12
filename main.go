package main

// Entry point kept at root for convenience (go run .).
// The canonical location is cmd/k8s-mcp/main.go.

import (
	"log"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/vnops/k8s-mcp/internal/k8s"
	"github.com/vnops/k8s-mcp/internal/tools"
)

func main() {
	factory := k8s.NewClientFactory()

	mcpServer := server.NewMCPServer(
		"k8s-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	tools.RegisterAll(mcpServer, factory)

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	httpServer := server.NewStreamableHTTPServer(mcpServer)
	log.Printf("k8s-mcp server starting on %s/mcp", addr)
	if err := httpServer.Start(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
