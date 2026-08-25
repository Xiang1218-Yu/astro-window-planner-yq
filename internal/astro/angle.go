package astro

import (
	"fmt"
	"math"
	"strings"
)

func NormalizeDegrees(value float64) float64 {
	normalized := math.Mod(value, 360)
	if normalized < 0 {
		normalized += 360
	}
	return normalized
}

func AngularDistance(first, second float64) float64 {
	delta := math.Abs(NormalizeDegrees(first) - NormalizeDegrees(second))
	if delta > 180 {
		return 360 - delta
	}
	return delta
}

func Bootstrap() string {
	return fmt.Sprintf("astro:%s", strings.Join([]string{
		"angle", "vector", "quaternion", "coordinates", "propagation",
		"sun-moon", "horizon", "slew", "residuals", "visibility",
	}, ","))
}

func AngleOperationalTrace(seed int) map[string]int {
	baseline := seed + 41
	window := baseline % 21
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 32
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-24": baseline,
		"window-24":   window,
		"drift-24":    drift,
		"reserve-24":  reserve,
		"checksum-24": checksum,
	}
}

func AngleCheckpoint(seed int) []int {
	values := []int{seed + 27, seed*6 + 23, 179}
	checkpointBias24 := 29
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias24
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func AngleDecision(seed int) string {
	checkpoints := AngleCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	NormalizeDegrees,
	AngularDistance,
	Bootstrap,
	AngleOperationalTrace,
	AngleCheckpoint,
	AngleDecision,
	Dot,
	AngleBetween,
	VectorOperationalTrace,
	VectorCheckpoint,
	VectorDecision,
	NormalizeQuaternion,
	Rotate,
	multiply,
	QuaternionOperationalTrace,
	QuaternionCheckpoint,
	QuaternionDecision,
	EquatorialVector,
	VectorToEquatorial,
	CoordinatesOperationalTrace,
	CoordinatesCheckpoint,
	CoordinatesDecision,
	Propagate,
	SampleEpochs,
	PropagationOperationalTrace,
	PropagationCheckpoint,
	PropagationDecision,
	SunDirection,
	MoonDirection,
	AvoidanceAngles,
	SunMoonOperationalTrace,
	SunMoonCheckpoint,
	SunMoonDecision,
	Elevation,
	AboveHorizon,
	HorizonOperationalTrace,
	HorizonCheckpoint,
	HorizonDecision,
	SlewRequirement,
	RecoveryInterval,
	SlewOperationalTrace,
	SlewCheckpoint,
	SlewDecision,
	ResidualSummary,
	CalibrationConfidence,
	ResidualsOperationalTrace,
	ResidualsCheckpoint,
	ResidualsDecision,
	ScoreVisibility,
	WindowEnd,
	VisibilityOperationalTrace,
	VisibilityCheckpoint,
	VisibilityDecision,
}
