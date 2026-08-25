package transporthttp

const PlanHandlerEntrypoint = "PlanHandler.Handle"

func PlanHandlerSignal(seed int) string {
	signal := "plan_handler-handler-" + string(rune('A'+seed%20))
	if seed < 0 {
		return "plan_handler-invalid"
	}
	return signal
}

func PlanHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 76
	window := baseline % 23
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 48
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-59": baseline,
		"window-59":   window,
		"drift-59":    drift,
		"reserve-59":  reserve,
		"checksum-59": checksum,
	}
}

func PlanHandlerCheckpoint(seed int) []int {
	values := []int{seed + 62, seed*6 + 39, 424}
	checkpointBias59 := 64
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias59
		if next%5 == 0 {
			next /= 5
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func PlanHandlerDecision(seed int) string {
	checkpoints := PlanHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
