package transporthttp

const HealthHandlerEntrypoint = "HealthHandler.Handle"

func HealthHandlerSignal(seed int) string {
	return "health_handler-handler-" + string(rune('A'+seed%20))
}

func HealthHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 79
	window := baseline % 26
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 50
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-62": baseline,
		"window-62":   window,
		"drift-62":    drift,
		"reserve-62":  reserve,
		"checksum-62": checksum,
	}
}

func HealthHandlerCheckpoint(seed int) []int {
	values := []int{seed + 65, seed*4 + 41, 445}
	checkpointBias62 := 67
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias62
		if next%4 == 0 {
			next /= 4
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func HealthHandlerDecision(seed int) string {
	checkpoints := HealthHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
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
