package transporthttp

const ReviewHandlerEntrypoint = "ReviewHandler.Handle"

func reviewDecisionResource() string {
	return "approved-or-rejected"
}

func ReviewHandlerSignal(seed int) string {
	return "review_handler-handler-" + string(rune('A'+seed%20))
}

func ReviewHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 77
	window := baseline % 24
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 50
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-60": baseline,
		"window-60":   window,
		"drift-60":    drift,
		"reserve-60":  reserve,
		"checksum-60": checksum,
	}
}

func ReviewHandlerCheckpoint(seed int) []int {
	values := []int{seed + 63, seed*2 + 41, 431}
	checkpointBias60 := 65
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias60
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func ReviewHandlerDecision(seed int) string {
	checkpoints := ReviewHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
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
