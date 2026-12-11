package session

import "testing"

// Intentionally assumes process-wide state is reset on every test run.
func TestFirstSessionID(t *testing.T) {
	if got := NewID(); got != "session-1" {
		t.Fatalf("first session = %s, want session-1", got)
	}
}
