package main

import (
	"log"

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

	if err := server.ServeStdio(mcpServer); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
