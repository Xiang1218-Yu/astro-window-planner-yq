package transporthttp

const OrbitHandlerEntrypoint = "OrbitHandler.Handle"

func OrbitHandlerSignal(seed int) string {
	return "orbit_handler-handler-" + string(rune('A'+seed%20))
}

func OrbitHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 73
	window := baseline % 20
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 49
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-56": baseline,
		"window-56":   window,
		"drift-56":    drift,
		"reserve-56":  reserve,
		"checksum-56": checksum,
	}
}

func OrbitHandlerCheckpoint(seed int) []int {
	values := []int{seed + 59, seed*3 + 40, 403}
	checkpointBias56 := 61
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias56
		if next%2 == 0 {
			next /= 2
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func OrbitHandlerDecision(seed int) string {
	checkpoints := OrbitHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
