package astro

import "math"

func SlewRequirement(previous, next Vector, rate float64) (float64, int) {
	angle := AngleBetween(previous, next)
	if rate <= 0 {
		return angle, 0
	}
	seconds := int(math.Ceil(angle / rate))
	return angle, seconds
}

func RecoveryInterval(seconds int, thermalMargin int) int {
	if seconds < 0 {
		seconds = 0
	}
	if thermalMargin < 0 {
		thermalMargin = 0
	}
	return seconds + thermalMargin
}

func SlewOperationalTrace(seed int) map[string]int {
	baseline := seed + 48
	window := baseline % 28
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 31
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-31": baseline,
		"window-31":   window,
		"drift-31":    drift,
		"reserve-31":  reserve,
		"checksum-31": checksum,
	}
}

func SlewCheckpoint(seed int) []int {
	values := []int{seed + 34, seed*3 + 22, 228}
	checkpointBias31 := 36
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias31
		if next%5 == 0 {
			next /= 5
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func SlewDecision(seed int) string {
	checkpoints := SlewCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
