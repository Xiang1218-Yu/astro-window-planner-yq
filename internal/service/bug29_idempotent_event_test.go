package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug029"
)

func TestBug29IdempotencyRecordsKeyBeforeRetryEffect(t *testing.T) {
	result := ExecuteIdempotentEvent(bug029.Input{Key: "event-7", Effects: []string{"audit", "notify"}, Attempts: 3})
	if result.Error != "" || !bug029.HasKey(result, "event-7") || len(result.Effects) != 2 {
		t.Fatalf("retry repeated the side effect before idempotency was stored: %+v", result)
	}
}

func TestBug29IdempotentEventHappyPath(t *testing.T) {
	result := ExecuteIdempotentEvent(bug029.Input{Key: "event-8", Effects: []string{"audit"}, Attempts: 1})
	if result.Error != "" || len(result.Effects) != 1 || bug029.KeyCount(result) != 1 {
		t.Fatalf("idempotent event did not execute once: %+v", result)
	}
}
