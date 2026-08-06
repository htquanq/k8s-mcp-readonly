package tools

import (
	"strings"
	"testing"
)

func TestListStatefulSets(t *testing.T) {
	f := newTestFactory()
	handler := ListStatefulSetsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-statefulset") {
			t.Errorf("expected statefulset name in result, got: %s", text)
		}
		if !strings.Contains(text, "2/2") {
			t.Errorf("expected 2/2 ready in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

func TestGetStatefulSet(t *testing.T) {
	f := newTestFactory()
	handler := GetStatefulSetHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-statefulset"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-statefulset") {
			t.Errorf("expected statefulset name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent statefulset")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}
