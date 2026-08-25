package domain

import (
	"testing"
	"time"
)

func TestBug019LongWindowDurationRemainsPositive(t *testing.T) {
	start := time.Date(2026, 8, 25, 23, 59, 50, 0, time.UTC)
	window := Window{Start: start, End: start.Add(2*time.Hour + 30*time.Second), State: "candidate", Quality: 0.9}
	if got := window.DurationSeconds(); got != 7230 {
		t.Fatalf("long duration = %d, want 7230", got)
	}
}

func TestBug019ShortWindowDurationRemainsUnchanged(t *testing.T) {
	start := time.Unix(100, 0).UTC()
	window := Window{Start: start, End: start.Add(45 * time.Second), State: "candidate", Quality: 0.9}
	if got := window.DurationSeconds(); got != 45 {
		t.Fatalf("short duration = %d, want 45", got)
	}
}
