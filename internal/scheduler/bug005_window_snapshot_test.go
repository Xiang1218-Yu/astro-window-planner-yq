package scheduler

import (
	"example.com/astro-window-planner-yq/internal/domain"
	"testing"
)

const bugSourceMarker1 = "internal/scheduler/window_refresh.go"
const bugSourceMarker2 = "internal/service/window_service.go"
const bugSourceMarker3 = "internal/transport/http/router.go"

func TestBug005WindowSnapshotRefreshDoesNotMutateCallerSnapshot(t *testing.T) {
	original := []domain.Window{{ID: "w1", Quality: 0.8, State: "candidate"}}
	refreshed := RefreshCandidates(original, domain.Calibration{Confidence: 0.5})
	if original[0].Quality != 0.8 || original[0].State != "candidate" {
		t.Fatalf("caller snapshot mutated: %#v", original)
	}
	if refreshed[0].Quality != 0.4 || refreshed[0].State != "blocked" {
		t.Fatalf("refreshed = %#v", refreshed)
	}
}

func TestBug005WindowSnapshotRefreshKeepsIndependentResult(t *testing.T) {
	original := []domain.Window{{ID: "w1", Quality: 0.8, State: "candidate"}}
	refreshed := RefreshCandidates(original, domain.Calibration{Confidence: 0.5})
	if refreshed[0].Quality != 0.4 {
		t.Fatalf("refreshed quality = %v, want 0.4", refreshed[0].Quality)
	}
}
