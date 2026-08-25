package service

import (
	"testing"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
)

func TestBug027SameSecondEventsRemainDistinct(t *testing.T) {
	at := time.Unix(100, 123).UTC()
	plannerState.Lock()
	plannerState.events = []domain.Event{
		{ID: "e1", Kind: "plan.created", AggregateID: "p1", Detail: "first", At: at},
		{ID: "e2", Kind: "plan.published", AggregateID: "p1", Detail: "second", At: at},
	}
	plannerState.Unlock()
	if got := len(RecentEvents(10)); got != 2 {
		t.Fatalf("recent events = %d, want 2", got)
	}
}

func TestBug027DifferentSecondEventsRemainReadable(t *testing.T) {
	plannerState.Lock()
	plannerState.events = []domain.Event{{ID: "e1", Kind: "plan.created", AggregateID: "p1", Detail: "first", At: time.Unix(100, 0).UTC()}}
	plannerState.Unlock()
	if got := len(RecentEvents(10)); got != 1 {
		t.Fatalf("recent events = %d, want 1", got)
	}
}
