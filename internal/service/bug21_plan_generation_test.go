package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug021"
)

func TestBug21PlanGenerationUsesCurrentCache(t *testing.T) {
	result := ApplyTrackUpdate(bug021.Input{Initial: bug021.Plan{Generation: 1, Task: "old"}, Updates: []bug021.Plan{{Generation: 2, Task: "new"}}})
	if result.Error != "" || result.Generation != 2 || result.Task != "new" {
		t.Fatalf("updated plan kept the old cached task: %+v", result)
	}
}

func TestBug21PlanGenerationHappyPath(t *testing.T) {
	result := ApplyTrackUpdate(bug021.Input{Initial: bug021.Plan{Generation: 1, Task: "old"}, Updates: []bug021.Plan{{Generation: 2, Task: "new"}}})
	if result.Error != "" || result.Generation != 2 {
		t.Fatalf("plan generation did not advance: %+v", result)
	}
}
