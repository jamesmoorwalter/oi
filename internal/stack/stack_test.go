package stack

import (
	"testing"
	"time"
)

func TestStack(t *testing.T) {
	s := NewStack(5, 2)

	// Push
	s.Push("/tmp/a")
	s.Push("/tmp/b")

	// Pop
	path, ok := s.Pop()
	if !ok || path != "/tmp/b" {
		t.Errorf("expected /tmp/b, got %s", path)
	}

	path, ok = s.Pop()
	if !ok || path != "/tmp/a" {
		t.Errorf("expected /tmp/a, got %s", path)
	}
}

func TestStackTimeWindow(t *testing.T) {
	s := NewStack(5, 1) // 1 minute window

	s.Entries = append(s.Entries, StackEntry{
		Path:      "/old",
		Timestamp: time.Now().Add(-5 * time.Minute),
	})

	path, ok := s.Pop()
	if ok {
		t.Errorf("expected no entry due to time window, got %s", path)
	}
	if len(s.Entries) != 0 {
		t.Error("stack should be cleared of old entries")
	}
}
