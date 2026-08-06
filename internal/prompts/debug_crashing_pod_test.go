package prompts

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func setupTestServer() *server.MCPServer {
	s := server.NewMCPServer("k8s-mcp-test", "1.0.0", server.WithPromptCapabilities(true))
	RegisterAll(s)
	return s
}

// TestPromptRegistered verifies the debug-crashing-pod prompt is discoverable
// via the standard prompts/list JSON-RPC method.
func TestPromptRegistered(t *testing.T) {
	s := setupTestServer()

	req := `{"jsonrpc":"2.0","id":1,"method":"prompts/list"}`
	resp := s.HandleMessage(context.Background(), json.RawMessage(req))

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}
	if !strings.Contains(string(data), "debug-crashing-pod") {
		t.Errorf("expected debug-crashing-pod in prompts/list response, got: %s", data)
	}
}

// TestPromptGet_RequiredArgValidation verifies namespace is required.
func TestPromptGet_RequiredArgValidation(t *testing.T) {
	handler := DebugCrashingPodHandler()

	req := mcp.GetPromptRequest{}
	req.Params.Name = "debug-crashing-pod"
	req.Params.Arguments = map[string]string{}

	_, err := handler(context.Background(), req)
	if err == nil {
		t.Fatal("expected error when namespace arg is missing")
	}
}

// TestPromptGet_WithPod verifies the tool-call chain when pod is known.
func TestPromptGet_WithPod(t *testing.T) {
	handler := DebugCrashingPodHandler()

	req := mcp.GetPromptRequest{}
	req.Params.Name = "debug-crashing-pod"
	req.Params.Arguments = map[string]string{
		"namespace": "prod",
		"pod":       "api-5f6c",
	}

	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(result.Messages))
	}
	text, ok := mcp.AsTextContent(result.Messages[0].Content)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Messages[0].Content)
	}

	for _, want := range []string{"get_pod", "get_pod_logs", "list_events", "prod", "api-5f6c"} {
		if !strings.Contains(text.Text, want) {
			t.Errorf("expected prompt text to reference %q, got: %s", want, text.Text)
		}
	}
	if strings.Contains(text.Text, "list_pods(") {
		t.Error("expected list_pods step to be skipped when pod is known")
	}
}

// TestPromptGet_WithoutPod verifies the tool-call chain when pod is unknown,
// which should instruct the LLM to call list_pods first.
func TestPromptGet_WithoutPod(t *testing.T) {
	handler := DebugCrashingPodHandler()

	req := mcp.GetPromptRequest{}
	req.Params.Name = "debug-crashing-pod"
	req.Params.Arguments = map[string]string{
		"namespace": "prod",
	}

	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	text, ok := mcp.AsTextContent(result.Messages[0].Content)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Messages[0].Content)
	}

	for _, want := range []string{"list_pods", "get_pod", "get_pod_logs", "list_events", "prod"} {
		if !strings.Contains(text.Text, want) {
			t.Errorf("expected prompt text to reference %q, got: %s", want, text.Text)
		}
	}
}
