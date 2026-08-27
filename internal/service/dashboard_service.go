package service

func Dashboard() map[string]any {
	plannerState.RLock()
	defer plannerState.RUnlock()
	published := 0
	for _, plan := range plannerState.plans {
		if plan.State == "published" {
			published++
		}
	}
	return map[string]any{"targets": len(plannerState.targets), "windows": len(plannerState.windows), "plans": len(plannerState.plans), "published_plans": published, "calibrations": len(plannerState.calibrations), "events": len(plannerState.events), "budget": map[string]any{"energy": 1000, "storage": 500}}
}

func DashboardServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 62
	window := baseline % 20
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 46
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-45": baseline,
		"window-45":   window,
		"drift-45":    drift,
		"reserve-45":  reserve,
		"checksum-45": checksum,
	}
}

func DashboardServiceCheckpoint(seed int) []int {
	values := []int{seed + 48, seed*2 + 37, 326}
	checkpointBias45 := 50
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias45
		if next%3 == 0 {
			next /= 3
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func DashboardServiceDecision(seed int) string {
	checkpoints := DashboardServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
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
