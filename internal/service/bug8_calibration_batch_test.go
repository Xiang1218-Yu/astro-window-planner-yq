package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug008"
)

func TestBug8CalibrationBatchSeparatesAccumulators(t *testing.T) {
	result := CalibrateObservationBatches(bug008.Input{Batches: []bug008.Batch{{Name: "orbit-a", Samples: []int{10, 20}}, {Name: "orbit-b", Samples: []int{30, 30}}}})
	second, ok := bug008.ScoreFor(result, "orbit-b")
	if !ok || second != 30 {
		t.Fatalf("calibration state leaked from the previous batch: %+v", result)
	}
}

func TestBug8CalibrationBatchHappyPath(t *testing.T) {
	result := CalibrateObservationBatches(bug008.Input{Batches: []bug008.Batch{{Name: "orbit-a", Samples: []int{10, 20}}}})
	first, ok := bug008.ScoreFor(result, "orbit-a")
	if result.Error != "" || !ok || first != 15 {
		t.Fatalf("single calibration batch was not scored: %+v", result)
	}
}
