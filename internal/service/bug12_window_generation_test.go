package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug012"
)

func TestBug12WindowGenerationKeepsNewest(t *testing.T) {
	result := ApplyWindowRefresh(bug012.Input{CurrentVersion: 1, CurrentValue: "seed", Refreshes: []bug012.Refresh{{Version: 3, Value: "new"}, {Version: 2, Value: "old"}}})
	if result.Error != "" || result.Version != 3 || result.Value != "new" {
		t.Fatalf("stale refresh replaced the newest window state: %+v", result)
	}
}

func TestBug12WindowGenerationHappyPath(t *testing.T) {
	result := ApplyWindowRefresh(bug012.Input{CurrentVersion: 1, CurrentValue: "seed", Refreshes: []bug012.Refresh{{Version: 2, Value: "new"}}})
	if result.Error != "" || result.Version != 2 || result.Value != "new" {
		t.Fatalf("new window refresh was not applied: %+v", result)
	}
}
