package service

import "testing"

func TestBug013CalibrationApprovalIsIndependent(t *testing.T) {
	plannerState.Lock()
	plannerState.calibrations = nil
	plannerState.events = nil
	plannerState.Unlock()
	good := CreateCalibration("star-tracker", []float64{0.01, 0.02})
	bad := CreateCalibration("star-tracker", []float64{0.20, 0.21})
	if !good.Approved {
		t.Fatalf("good calibration = %+v", good)
	}
	if bad.Approved || bad.Usable() {
		t.Fatalf("bad calibration inherited approval: %+v", bad)
	}
}

func TestBug013CalibrationRejectsHighResidual(t *testing.T) {
	plannerState.Lock()
	plannerState.calibrations = nil
	plannerState.events = nil
	plannerState.Unlock()
	result := CreateCalibration("star-tracker", []float64{0.20, 0.21})
	if result.Approved || result.Usable() {
		t.Fatalf("high residual calibration = %+v", result)
	}
}
