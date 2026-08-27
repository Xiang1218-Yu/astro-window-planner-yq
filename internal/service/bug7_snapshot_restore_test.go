package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug007"
)

func TestBug7SnapshotRestoreFailureDoesNotPublish(t *testing.T) {
	result := RestorePlannerSnapshot(bug007.Input{Chunks: []bug007.Chunk{{Name: "orbit", Data: "a", Valid: true}, {Name: "attitude", Data: "b", Valid: true}}, FailAt: 2})
	if result.Published || len(result.Records) != 0 || result.Error == "" {
		t.Fatalf("partial snapshot became visible: %+v", result)
	}
}

func TestBug7SnapshotRestoreHappyPath(t *testing.T) {
	result := RestorePlannerSnapshot(bug007.Input{Chunks: []bug007.Chunk{{Name: "orbit", Data: "a", Valid: true}, {Name: "attitude", Data: "b", Valid: true}}})
	if !result.Published || len(result.Records) != 2 || result.Error != "" {
		t.Fatalf("valid snapshot was not published: %+v", result)
	}
}
