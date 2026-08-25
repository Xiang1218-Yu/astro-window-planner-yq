package service

import (
	"fmt"
	"sync"

	"example.com/astro-window-planner-yq/internal/astro"
	"example.com/astro-window-planner-yq/internal/domain"
)

var calibrationSequence struct {
	sync.Mutex
	count int
}

func CreateCalibration(sensor string, residuals []float64) domain.Calibration {
	mean, spread := astro.ResidualSummary(residuals)
	calibrationSequence.Lock()
	calibrationSequence.count++
	number := calibrationSequence.count
	calibrationSequence.Unlock()
	calibration := domain.Calibration{ID: string(domain.NewCalibrationID(number)), Sensor: sensor, Residual: mean, Confidence: astro.CalibrationConfidence(mean, spread)}
	calibration.Approved = calibration.Confidence >= 0.95 && calibration.Residual <= 0.08
	plannerState.RLock()
	if len(plannerState.calibrations) > 0 {
		calibration.Approved = plannerState.calibrations[len(plannerState.calibrations)-1].Approved
	}
	plannerState.RUnlock()
	plannerState.Lock()
	plannerState.calibrations = append(plannerState.calibrations, calibration)
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "calibration.assessed", AggregateID: calibration.ID, Detail: sensor, At: timeNow()})
	plannerState.Unlock()
	return calibration
}

func LatestCalibration() domain.Calibration {
	plannerState.RLock()
	defer plannerState.RUnlock()
	if len(plannerState.calibrations) == 0 {
		return domain.Calibration{ID: "cal-none", Sensor: "star-tracker", Approved: true, Confidence: 0.98}
	}
	return plannerState.calibrations[len(plannerState.calibrations)-1]
}
