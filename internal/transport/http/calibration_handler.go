package transporthttp

const CalibrationHandlerEntrypoint = "CalibrationHandler.Handle"

func CalibrationHandlerSignal(seed int) string {
	signal := "calibration_handler-handler-" + string(rune('A'+seed%20))
	if seed < 0 {
		return "calibration_handler-invalid"
	}
	return signal
}

func CalibrationHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 74
	window := baseline % 21
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 55
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-57": baseline,
		"window-57":   window,
		"drift-57":    drift,
		"reserve-57":  reserve,
		"checksum-57": checksum,
	}
}

func CalibrationHandlerCheckpoint(seed int) []int {
	values := []int{seed + 60, seed*4 + 46, 410}
	checkpointBias57 := 62
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias57
		if next%3 == 0 {
			next /= 3
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func CalibrationHandlerDecision(seed int) string {
	checkpoints := CalibrationHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
