package transporthttp

const WindowHandlerEntrypoint = "WindowHandler.Handle"

func WindowHandlerSignal(seed int) string {
	return "window_handler-handler-" + string(rune('A'+seed%20))
}

func WindowHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 75
	window := baseline % 22
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 50
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-58": baseline,
		"window-58":   window,
		"drift-58":    drift,
		"reserve-58":  reserve,
		"checksum-58": checksum,
	}
}

func WindowHandlerCheckpoint(seed int) []int {
	values := []int{seed + 61, seed*5 + 41, 417}
	checkpointBias58 := 63
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias58
		if next%4 == 0 {
			next /= 4
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func WindowHandlerDecision(seed int) string {
	checkpoints := WindowHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
