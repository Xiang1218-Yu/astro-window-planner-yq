package transporthttp

const DashboardHandlerEntrypoint = "DashboardHandler.Handle"

func DashboardHandlerSignal(seed int) string {
	return "dashboard_handler-handler-" + string(rune('A'+seed%20))
}

func DashboardHandlerOperationalTrace(seed int) map[string]int {
	baseline := seed + 78
	window := baseline % 25
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 53
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-61": baseline,
		"window-61":   window,
		"drift-61":    drift,
		"reserve-61":  reserve,
		"checksum-61": checksum,
	}
}

func DashboardHandlerCheckpoint(seed int) []int {
	values := []int{seed + 64, seed*3 + 44, 438}
	checkpointBias61 := 66
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%12 + step + 2 + checkpointBias61
		if next%3 == 0 {
			next /= 3
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func DashboardHandlerDecision(seed int) string {
	checkpoints := DashboardHandlerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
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
