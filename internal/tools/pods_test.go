package tools

import (
	"errors"
	"strings"
	"testing"
)

// failingReader returns a fixed chunk of data once, then a persistent error
// on every subsequent Read — simulating a log stream that dies mid-flight.
type failingReader struct {
	data []byte
	err  error
	sent bool
}

func (f *failingReader) Read(p []byte) (int, error) {
	if !f.sent {
		f.sent = true
		n := copy(p, f.data)
		return n, nil
	}
	return 0, f.err
}

func TestReadCappedLogsUnderLimit(t *testing.T) {
	input := "short log line\n"
	out, err := readCappedLogs(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != input {
		t.Fatalf("expected %q, got %q", input, out)
	}
}

func TestReadCappedLogsOverLimit(t *testing.T) {
	// Build a fake log stream well over the 128KB cap.
	line := strings.Repeat("x", 1024) + "\n"
	big := strings.Repeat(line, 200) // ~200KB, well over maxResponseBytes (128KB)

	out, err := readCappedLogs(strings.NewReader(big))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != maxResponseBytes+1 {
		t.Fatalf("expected capped length %d, got %d", maxResponseBytes+1, len(out))
	}
}

// TestReadCappedLogsPartialOnError verifies that a mid-stream read error
// doesn't discard data already buffered before the failure.
func TestReadCappedLogsPartialOnError(t *testing.T) {
	wantErr := errors.New("connection reset")
	reader := &failingReader{data: []byte("partial log output\n"), err: wantErr}

	out, err := readCappedLogs(reader)
	if err == nil {
		t.Fatalf("expected an error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}
	if out != "partial log output\n" {
		t.Fatalf("expected partial data to be preserved, got %q", out)
	}
}

// TestGetPodLogsHandlerCapsLargeStream verifies the full path used by
// GetPodLogsHandler: readCappedLogs() bounds the buffered data, and
// truncatedResult() then flags the truncation in the final output.
func TestGetPodLogsHandlerCapsLargeStream(t *testing.T) {
	line := strings.Repeat("x", 1024) + "\n"
	big := strings.Repeat(line, 200) // ~200KB

	capped, err := readCappedLogs(strings.NewReader(big))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := truncatedResult(capped)
	text := getResultText(t, result)

	if !strings.Contains(text, "truncated") {
		t.Fatalf("expected truncation notice in output")
	}
	// Output should stay close to maxResponseBytes, not the full ~200KB input.
	if len(text) > maxResponseBytes+100 {
		t.Fatalf("output too large: %d bytes (input was %d bytes)", len(text), len(big))
	}
}
