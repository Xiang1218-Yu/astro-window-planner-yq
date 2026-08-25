package jobs

import (
	"context"
	"example.com/astro-window-planner-yq/internal/service"
)

func RefreshWindows(ctx context.Context) int {
	if ctx.Err() != nil {
		return 0
	}
	generated := service.GenerateWindows(15)
	valid := 0
	for _, window := range generated {
		if window.DurationSeconds() > 0 {
			valid++
		}
	}
	return valid
}

func WindowRefreshJobOperationalTrace(seed int) map[string]int {
	baseline := seed + 81
	window := baseline % 28
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 44
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-64": baseline,
		"window-64":   window,
		"drift-64":    drift,
		"reserve-64":  reserve,
		"checksum-64": checksum,
	}
}

func WindowRefreshJobCheckpoint(seed int) []int {
	values := []int{seed + 67, seed*6 + 35, 459}
	checkpointBias64 := 69
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias64
		if next%2 == 0 {
			next /= 2
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func WindowRefreshJobDecision(seed int) string {
	checkpoints := WindowRefreshJobCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
