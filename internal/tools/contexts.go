package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListContextsTool() mcp.Tool {
	return mcp.NewTool("list_contexts",
		mcp.WithDescription("List available kubeconfig contexts. IMPORTANT: Always call this first to discover the correct context name, then pass it as the 'context' parameter to all other tools. Each context points to a different Kubernetes cluster with different permissions. The default context may NOT have access to the namespace you need."),
	)
}

func ListContextsHandler() func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		contexts, err := k8s.ListContexts()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list contexts: %v", err)), nil
		}
		return marshalJSON(contexts), nil
	}
}
