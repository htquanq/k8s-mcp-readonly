package tools

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TestWithLoggingRecoversPanic verifies that a panic inside a wrapped tool
// handler is recovered, does not crash the test process, is surfaced as an
// error result, and still produces the structured "tool.call" log line
// (which a raw, unrecovered panic would have skipped entirely).
func TestWithLoggingRecoversPanic(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, nil)))
	defer slog.SetDefault(prevLogger)

	panicky := server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		panic("boom: simulated handler panic")
	})

	wrapped := withLogging("panicky_tool", panicky)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"namespace": "default"}

	result, err := wrapped(context.Background(), req)

	// Reaching this line at all proves the panic didn't kill the process.
	if err == nil {
		t.Fatal("expected an error from a panicking handler, got nil")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("expected panic message in error, got: %v", err)
	}
	if result == nil || !result.IsError {
		t.Error("expected an error tool result for a panicking handler")
	}

	logOutput := logBuf.String()
	if !strings.Contains(logOutput, "tool.call") {
		t.Errorf("expected tool.call log line, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, "panicky_tool") {
		t.Errorf("expected tool name in log line, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, "boom") {
		t.Errorf("expected panic message in log line, got: %s", logOutput)
	}
}

// TestWithLoggingOmitsEmptyNamespace verifies that tools which don't take a
// namespace param (e.g. list_contexts, list_api_groups) don't get a noisy
// namespace="" attribute in the log line.
func TestWithLoggingOmitsEmptyNamespace(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, nil)))
	defer slog.SetDefault(prevLogger)

	noop := server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("ok"), nil
	})
	wrapped := withLogging("list_contexts", noop)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{}

	if _, err := wrapped(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(logBuf.String(), "namespace=") {
		t.Errorf("expected no namespace attr for namespace-less tool, got: %s", logBuf.String())
	}
}

// TestWithLoggingIncludesNamespace verifies the namespace attr IS present
// when the request actually carries one.
func TestWithLoggingIncludesNamespace(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, nil)))
	defer slog.SetDefault(prevLogger)

	noop := server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("ok"), nil
	})
	wrapped := withLogging("list_pods", noop)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"namespace": "kube-system"}

	if _, err := wrapped(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(logBuf.String(), "namespace=kube-system") {
		t.Errorf("expected namespace attr in log, got: %s", logBuf.String())
	}
}
