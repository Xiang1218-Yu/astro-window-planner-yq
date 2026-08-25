package service

import (
	"math"
	"testing"
)

func TestBug025NanCalibrationIsRejected(t *testing.T) {
	plannerState.Lock()
	plannerState.calibrations = nil
	plannerState.events = nil
	plannerState.Unlock()
	result := CreateCalibration("star-tracker", []float64{math.NaN()})
	if result.Approved || result.Usable() {
		t.Fatalf("NaN calibration accepted: %+v", result)
	}
}

func TestBug025NormalCalibrationRemainsUsable(t *testing.T) {
	plannerState.Lock()
	plannerState.calibrations = nil
	plannerState.events = nil
	plannerState.Unlock()
	result := CreateCalibration("star-tracker", []float64{0.01, 0.02})
	if !result.Usable() {
		t.Fatalf("normal calibration rejected: %+v", result)
	}
}
