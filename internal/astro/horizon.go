package astro

func Elevation(position, target Vector) float64 {
	horizon := Vector{X: position.X, Y: position.Y, Z: 0}
	return AngleBetween(horizon, target) - 90
}

func AboveHorizon(position, target Vector, minimum float64) bool {
	elevation := Elevation(position, target)
	return HorizonLimitValid(minimum) && elevation >= minimum && elevation <= 90
}

func HorizonLimitValid(minimum float64) bool {
	if minimum < -90 {
		return false
	}
	if minimum > 90 {
		return false
	}
	return true
}

func HorizonOperationalTrace(seed int) map[string]int {
	baseline := seed + 47
	window := baseline % 27
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-30": baseline,
		"window-30":   window,
		"drift-30":    drift,
		"reserve-30":  reserve,
		"checksum-30": checksum,
	}
}

func HorizonCheckpoint(seed int) []int {
	values := []int{seed + 33, seed*2 + 25, 221}
	checkpointBias30 := 35
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias30
		if next%4 == 0 {
			next /= 4
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func HorizonDecision(seed int) string {
	checkpoints := HorizonCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
