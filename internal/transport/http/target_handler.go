package transporthttp

const TargetHandlerEntrypoint = "TargetHandler.Handle"

func TargetHandlerSignal(seed int) string {
	return "target_handler-handler-" + string(rune('A'+seed%20))
}

func TargetHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 72
	window := baseline % 19
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 50
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-55": baseline,
		"window-55":   window,
		"drift-55":    drift,
		"reserve-55":  reserve,
		"checksum-55": checksum,
	}
}

func TargetHandlerCheckpoint(seed int) []int {
	values := []int{seed + 58, seed*2 + 41, 396}
	checkpointBias55 := 60
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias55
		if next%5 == 0 {
			next /= 5
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func TargetHandlerDecision(seed int) string {
	checkpoints := TargetHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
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
