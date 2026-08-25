package domain

import (
	"testing"
	"time"
)

func TestBug030ThresholdQualityWindowIsReady(t *testing.T) {
	start := time.Unix(100, 0).UTC()
	window := Window{Start: start, End: start.Add(30 * time.Second), State: "candidate", Quality: 0.5}
	if !window.Ready() {
		t.Fatal("threshold quality window is not ready")
	}
}

func TestBug030HigherQualityWindowRemainsReady(t *testing.T) {
	start := time.Unix(100, 0).UTC()
	window := Window{Start: start, End: start.Add(30 * time.Second), State: "candidate", Quality: 0.8}
	if !window.Ready() {
		t.Fatal("higher quality window is not ready")
	}
}
