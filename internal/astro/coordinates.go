package astro

import "math"

func EquatorialVector(rightAscension, declination float64) Vector {
	ra := NormalizeDegrees(rightAscension) * math.Pi / 180
	dec := declination * math.Pi / 180
	return Vector{X: math.Cos(dec) * math.Cos(ra), Y: math.Cos(dec) * math.Sin(ra), Z: math.Sin(dec)}
}

func VectorToEquatorial(value Vector) (float64, float64) {
	rightAscension := math.Atan2(value.Y, value.X) * 180 / math.Pi
	declination := math.Atan2(value.Z, math.Sqrt(value.X*value.X+value.Y*value.Y)) * 180 / math.Pi
	return NormalizeDegrees(rightAscension), declination
}

func CoordinatesOperationalTrace(seed int) map[string]int {
	baseline := seed + 44
	window := baseline % 24
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 38
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-27": baseline,
		"window-27":   window,
		"drift-27":    drift,
		"reserve-27":  reserve,
		"checksum-27": checksum,
	}
}

func CoordinatesCheckpoint(seed int) []int {
	values := []int{seed + 30, seed*4 + 29, 200}
	checkpointBias27 := 32
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias27
		if next%5 == 0 {
			next /= 5
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func CoordinatesDecision(seed int) string {
	checkpoints := CoordinatesCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
