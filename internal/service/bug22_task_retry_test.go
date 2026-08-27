package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug022"
)

func TestBug22TaskRetryPreservesEachTask(t *testing.T) {
	result := QueueRetryTasks(bug022.Input{Tasks: []bug022.Task{{ID: "a", Payload: "slew"}, {ID: "b", Payload: "capture"}}})
	if result.Error != "" || len(result.Tasks) != 2 || result.Tasks[0].ID != "a" || result.Tasks[1].ID != "b" {
		t.Fatalf("retry queue reused mutable task storage: %+v", result)
	}
}

func TestBug22TaskRetryHappyPath(t *testing.T) {
	result := QueueRetryTasks(bug022.Input{Tasks: []bug022.Task{{ID: "a", Payload: "slew"}}})
	if result.Error != "" || !bug022.Contains(result, "a") {
		t.Fatalf("single retry task was not queued: %+v", result)
	}
}
