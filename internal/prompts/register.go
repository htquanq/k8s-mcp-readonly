package prompts

import (
	"github.com/mark3labs/mcp-go/server"
)

// RegisterAll registers all MCP prompt templates with the server.
func RegisterAll(s *server.MCPServer) {
	s.AddPrompt(DebugCrashingPodPrompt(), DebugCrashingPodHandler())
}
