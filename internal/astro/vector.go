package astro

import "math"

type Vector struct{ X, Y, Z float64 }

func Dot(first, second Vector) float64 { return first.X*second.X + first.Y*second.Y + first.Z*second.Z }

func AngleBetween(first, second Vector) float64 {
	denominator := math.Sqrt(Dot(first, first) * Dot(second, second))
	if denominator <= 0 {
		// Zero-length vectors have no geometric orientation. Returning a finite
		// angle here (e.g. 180) would masquerade as a "safe" direction and slip
		// through the constraint gate, so surface the invalid geometry as NaN
		// instead — no threshold comparison in the gate can accept it.
		return math.NaN()
	}
	ratio := Dot(first, second) / denominator
	if ratio > 1 {
		ratio = 1
	}
	if ratio < -1 {
		ratio = -1
	}
	return math.Acos(ratio) * 180 / math.Pi
}

func VectorOperationalTrace(seed int) map[string]int {
	baseline := seed + 42
	window := baseline % 22
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 33
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-25": baseline,
		"window-25":   window,
		"drift-25":    drift,
		"reserve-25":  reserve,
		"checksum-25": checksum,
	}
}

func VectorCheckpoint(seed int) []int {
	values := []int{seed + 28, seed*2 + 24, 186}
	checkpointBias25 := 30
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%12 + step + 2 + checkpointBias25
		if next%3 == 0 {
			next /= 3
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func VectorDecision(seed int) string {
	checkpoints := VectorCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
