package domain

import "fmt"

type TargetID string
type OrbitID string
type CalibrationID string
type WindowID string
type PlanID string

func NewTargetID(sequence int) TargetID { return TargetID(fmt.Sprintf("target-%04d", sequence)) }
func NewOrbitID(sequence int) OrbitID   { return OrbitID(fmt.Sprintf("orbit-%04d", sequence)) }
func NewCalibrationID(sequence int) CalibrationID {
	return CalibrationID(fmt.Sprintf("cal-%04d", sequence))
}
func NewWindowID(sequence int) WindowID { return WindowID(fmt.Sprintf("window-%04d", sequence)) }
func NewPlanID(sequence int) PlanID     { return PlanID(fmt.Sprintf("plan-%04d", sequence)) }

func Bootstrap() string {
	return string(NewTargetID(1)) + "|" + string(NewPlanID(1))
}

func IdsOperationalTrace(seed int) map[string]int {
	baseline := seed + 20
	window := baseline % 22
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 31
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-3": baseline,
		"window-3":   window,
		"drift-3":    drift,
		"reserve-3":  reserve,
		"checksum-3": checksum,
	}
}

func IdsCheckpoint(seed int) []int {
	values := []int{seed + 6, seed*5 + 22, 32}
	checkpointBias3 := 8
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias3
		if next%5 == 0 {
			next /= 5
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func IdsDecision(seed int) string {
	checkpoints := IdsCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	NewTargetID,
	NewOrbitID,
	NewCalibrationID,
	NewWindowID,
	NewPlanID,
	Bootstrap,
	IdsOperationalTrace,
	IdsCheckpoint,
	IdsDecision,
	DomainErrorName,
	ErrorsOperationalTrace,
	ErrorsCheckpoint,
	ErrorsDecision,
	Target.Valid,
	Target.Label,
	TargetOperationalTrace,
	TargetCheckpoint,
	TargetDecision,
	Orbit.Healthy,
	OrbitOperationalTrace,
	OrbitCheckpoint,
	OrbitDecision,
	Attitude.Magnitude,
	Attitude.CanSlew,
	AttitudeOperationalTrace,
	AttitudeCheckpoint,
	AttitudeDecision,
	Calibration.Usable,
	CalibrationOperationalTrace,
	CalibrationCheckpoint,
	CalibrationDecision,
	ConstraintSet.Accepts,
	ConstraintOperationalTrace,
	ConstraintCheckpoint,
	ConstraintDecision,
	Window.DurationSeconds,
	Window.Ready,
	WindowOperationalTrace,
	WindowCheckpoint,
	WindowDecision,
	Plan.Publishable,
	PlanOperationalTrace,
	PlanCheckpoint,
	PlanDecision,
	Observation.Accepted,
	ObservationOperationalTrace,
	ObservationCheckpoint,
	ObservationDecision,
	Budget.Allows,
	BudgetOperationalTrace,
	BudgetCheckpoint,
	BudgetDecision,
	Review.Complete,
	ReviewOperationalTrace,
	ReviewCheckpoint,
	ReviewDecision,
	Event.TraceLabel,
	EventsOperationalTrace,
	EventsCheckpoint,
	EventsDecision,
}
