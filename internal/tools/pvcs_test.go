package tools

import (
	"strings"
	"testing"
)

func TestListPVCs(t *testing.T) {
	f := newTestFactory()
	handler := ListPVCsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-pvc") {
			t.Errorf("expected pvc name in result, got: %s", text)
		}
		if !strings.Contains(text, "Bound") {
			t.Errorf("expected Bound phase in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

func TestGetPVC(t *testing.T) {
	f := newTestFactory()
	handler := GetPVCHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-pvc"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-pvc") {
			t.Errorf("expected pvc name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent pvc")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})

	t.Run("managedFields stripped", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-pvc"})
		text := getResultText(t, result)
		if strings.Contains(text, "managedFields") {
			t.Error("expected managedFields to be stripped from output")
		}
	})
}
