package scheduler

import "example.com/astro-window-planner-yq/internal/domain"

func RefreshCandidates(windows []domain.Window, calibration domain.Calibration) []domain.Window {
	factor := calibration.Confidence
	if factor < 0 {
		factor = 0
	}
	refreshed := make([]domain.Window, len(windows))
	for index, window := range windows {
		window.Quality *= factor
		if window.Quality < 0.5 {
			window.State = "blocked"
		}
		refreshed[index] = window
	}
	return refreshed
}

func WindowRefreshOperationalTrace(seed int) map[string]int {
	baseline := seed + 68
	window := baseline % 26
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 45
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-51": baseline,
		"window-51":   window,
		"drift-51":    drift,
		"reserve-51":  reserve,
		"checksum-51": checksum,
	}
}

func WindowRefreshCheckpoint(seed int) []int {
	values := []int{seed + 54, seed*3 + 36, 368}
	checkpointBias51 := 56
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias51
		if next%5 == 0 {
			next /= 5
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func WindowRefreshDecision(seed int) string {
	checkpoints := WindowRefreshCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
