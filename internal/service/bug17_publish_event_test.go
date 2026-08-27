package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug017"
)

func TestBug17PublishEventNoDuplicate(t *testing.T) {
	result := PublishPlanEvent(bug017.Input{Event: "plan.published", Attempts: 3})
	if result.Error != "" || len(result.Events) != 1 {
		t.Fatalf("publish retry created duplicate events: %+v", result)
	}
}

func TestBug17PublishEventHappyPath(t *testing.T) {
	result := PublishPlanEvent(bug017.Input{Event: "plan.published", Attempts: 1})
	if result.Error != "" || len(result.Events) != 1 || bug017.Last(result) != "plan.published" {
		t.Fatalf("event was not published: %+v", result)
	}
}
