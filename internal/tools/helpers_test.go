package tools

import (
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestAge(t *testing.T) {
	tests := []struct {
		name     string
		created  time.Time
		expected string
	}{
		{
			name:     "seconds ago",
			created:  time.Now().Add(-30 * time.Second),
			expected: "30s",
		},
		{
			name:     "minutes ago",
			created:  time.Now().Add(-5 * time.Minute),
			expected: "5m",
		},
		{
			name:     "hours ago",
			created:  time.Now().Add(-3 * time.Hour),
			expected: "3h",
		},
		{
			name:     "days ago",
			created:  time.Now().Add(-7 * 24 * time.Hour),
			expected: "7d",
		},
		{
			name:     "years ago",
			created:  time.Now().Add(-400 * 24 * time.Hour),
			expected: "1y",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := age(tt.created)
			if got != tt.expected {
				t.Errorf("age() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestFormatTimestamp(t *testing.T) {
	t.Run("zero value returns empty string", func(t *testing.T) {
		got := formatTimestamp(time.Time{})
		if got != "" {
			t.Errorf("expected empty string for zero time, got %q", got)
		}
	})

	t.Run("non-zero value formats correctly", func(t *testing.T) {
		ts := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
		got := formatTimestamp(ts)
		if got != "2025-03-15T10:30:00Z" {
			t.Errorf("expected 2025-03-15T10:30:00Z, got %q", got)
		}
	})
}

func TestTruncatedResult(t *testing.T) {
	t.Run("short text passes through", func(t *testing.T) {
		result := truncatedResult("hello")
		tc := result.Content[0].(mcp.TextContent)
		if tc.Text != "hello" {
			t.Errorf("expected 'hello', got %v", tc.Text)
		}
	})

	t.Run("oversized text is truncated", func(t *testing.T) {
		bigText := make([]byte, maxResponseBytes+1000)
		for i := range bigText {
			bigText[i] = 'a'
		}
		result := truncatedResult(string(bigText))
		tc := result.Content[0].(mcp.TextContent)
		suffix := "ed 128KB)"
		if tc.Text[len(tc.Text)-len(suffix):] != suffix {
			t.Errorf("expected truncation suffix, got %q", tc.Text[len(tc.Text)-30:])
		}
	})

	t.Run("utf8 multibyte not split", func(t *testing.T) {
		// Build a string that has a 3-byte UTF-8 char (e.g. '€') right at the cut boundary.
		// Fill up to maxResponseBytes-1 with 'a', then add '€' (3 bytes) to cross the boundary.
		prefix := make([]byte, maxResponseBytes-1)
		for i := range prefix {
			prefix[i] = 'a'
		}
		text := string(prefix) + "€" + "bbb" // total = maxResponseBytes-1 + 3 + 3
		result := truncatedResult(text)
		tc := result.Content[0].(mcp.TextContent)
		// The '€' starts at byte maxResponseBytes-1, so 128KB boundary falls in the middle.
		// After walking back, it should cut before '€', not in the middle of it.
		suffix := "ed 128KB)"
		if tc.Text[len(tc.Text)-len(suffix):] != suffix {
			t.Errorf("expected truncation suffix, got %q", tc.Text[len(tc.Text)-30:])
		}
		// Verify no invalid UTF-8 in the result
		for i, r := range tc.Text {
			if r == '\uFFFD' {
				t.Errorf("found replacement character at position %d — UTF-8 was split", i)
				break
			}
		}
	})
}
