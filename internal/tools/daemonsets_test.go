package tools

import (
	"strings"
	"testing"
)

func TestListDaemonSets(t *testing.T) {
	f := newTestFactory()
	handler := ListDaemonSetsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-daemonset") {
			t.Errorf("expected daemonset name in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

func TestGetDaemonSet(t *testing.T) {
	f := newTestFactory()
	handler := GetDaemonSetHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-daemonset"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-daemonset") {
			t.Errorf("expected daemonset name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent daemonset")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}
