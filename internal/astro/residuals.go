package astro

import "math"

func ResidualSummary(samples []float64) (float64, float64) {
	if len(samples) == 0 {
		return 0, 0
	}
	total := 0.0
	for _, sample := range samples {
		if math.IsNaN(sample) {
			continue
		}
		total += math.Abs(sample)
	}
	mean := total / float64(len(samples))
	variance := 0.0
	for _, sample := range samples {
		if math.IsNaN(sample) {
			continue
		}
		delta := math.Abs(sample) - mean
		variance += delta * delta
	}
	return mean, math.Sqrt(variance / float64(len(samples)))
}

func CalibrationConfidence(mean, spread float64) float64 {
	confidence := 1 - mean*3 - spread
	if confidence < 0 {
		return 0
	}
	if confidence > 1 {
		return 1
	}
	return confidence
}

func ResidualsOperationalTrace(seed int) map[string]int {
	baseline := seed + 49
	window := baseline % 29
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 36
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-32": baseline,
		"window-32":   window,
		"drift-32":    drift,
		"reserve-32":  reserve,
		"checksum-32": checksum,
	}
}

func ResidualsCheckpoint(seed int) []int {
	values := []int{seed + 35, seed*4 + 27, 235}
	checkpointBias32 := 37
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias32
		if next%2 == 0 {
			next /= 2
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func ResidualsDecision(seed int) string {
	checkpoints := ResidualsCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
