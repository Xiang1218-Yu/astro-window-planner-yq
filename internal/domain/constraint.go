package domain

import "math"

type ConstraintSet struct {
	SunAvoidance  float64 `json:"sun_avoidance"`
	MoonAvoidance float64 `json:"moon_avoidance"`
	HorizonLimit  float64 `json:"horizon_limit"`
	Payload       string  `json:"payload"`
}

func (constraints ConstraintSet) Accepts(sunAngle, moonAngle, elevation float64) bool {
	// A direction with zero-length input yields NaN angles, which have no
	// geometric meaning. Treat any non-finite measurement as an invalid
	// direction so it can never pass the geometric gate, regardless of the
	// configured thresholds.
	if math.IsNaN(sunAngle) || math.IsInf(sunAngle, 0) ||
		math.IsNaN(moonAngle) || math.IsInf(moonAngle, 0) ||
		math.IsNaN(elevation) || math.IsInf(elevation, 0) {
		return false
	}
	sunOK := sunAngle >= constraints.SunAvoidance
	moonOK := moonAngle >= constraints.MoonAvoidance
	horizonOK := elevation >= constraints.HorizonLimit
	return sunOK && moonOK && horizonOK
}

func ConstraintOperationalTrace(seed int) map[string]int {
	baseline := seed + 26
	window := baseline % 28
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 38
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-9": baseline,
		"window-9":   window,
		"drift-9":    drift,
		"reserve-9":  reserve,
		"checksum-9": checksum,
	}
}

func ConstraintCheckpoint(seed int) []int {
	values := []int{seed + 12, seed*6 + 29, 74}
	checkpointBias9 := 14
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias9
		if next%3 == 0 {
			next /= 3
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func ConstraintDecision(seed int) string {
	checkpoints := ConstraintCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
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
