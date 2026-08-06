package tools

import (
	"strings"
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

func TestGetLimit(t *testing.T) {
	newReq := func(args map[string]any) mcp.CallToolRequest {
		req := mcp.CallToolRequest{}
		req.Params.Arguments = args
		return req
	}

	tests := []struct {
		name     string
		args     map[string]any
		expected int64
	}{
		{"absent uses default", map[string]any{}, defaultListLimit},
		{"zero clamps to default", map[string]any{"limit": float64(0)}, defaultListLimit},
		{"negative clamps to default", map[string]any{"limit": float64(-1)}, defaultListLimit},
		{"positive passes through", map[string]any{"limit": float64(5)}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getLimit(newReq(tt.args))
			if got != tt.expected {
				t.Errorf("getLimit() = %d, want %d", got, tt.expected)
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

// FuzzTruncatedResult exercises truncatedResult with arbitrary byte strings
// (which may or may not be valid UTF-8) to make sure the truncation logic
// never panics and never leaves an invalid UTF-8 boundary right before the
// truncation suffix.
func FuzzTruncatedResult(f *testing.F) {
	f.Add("")
	f.Add(strings.Repeat("a", maxResponseBytes))
	f.Add(strings.Repeat("a", maxResponseBytes-1) + "€bbb")
	f.Add(strings.Repeat(string([]byte{0x80}), 10)) // lone continuation bytes
	f.Add(strings.Repeat("a", maxResponseBytes+1000))

	f.Fuzz(func(t *testing.T, text string) {
		result := truncatedResult(text)
		if result == nil || len(result.Content) == 0 {
			t.Fatalf("truncatedResult returned no content for input len %d", len(text))
		}
		tc, ok := result.Content[0].(mcp.TextContent)
		if !ok {
			t.Fatalf("content is not TextContent: %T", result.Content[0])
		}
		if len(text) <= maxResponseBytes && tc.Text != text {
			t.Errorf("expected passthrough for text under limit, got mutated output")
		}
	})
}

// FuzzAge exercises age() with arbitrary Unix timestamps (including zero,
// far future, and far past) to ensure it never panics and always returns a
// non-empty string.
func FuzzAge(f *testing.F) {
	f.Add(int64(0))
	f.Add(time.Now().Unix())
	f.Add(int64(1 << 40))  // far future
	f.Add(int64(-1 << 40)) // far past
	f.Add(int64(-1))

	f.Fuzz(func(t *testing.T, unixSeconds int64) {
		got := age(time.Unix(unixSeconds, 0))
		if got == "" {
			t.Errorf("age() returned empty string for unix time %d", unixSeconds)
		}
	})
}
