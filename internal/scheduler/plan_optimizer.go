package scheduler

import "example.com/astro-window-planner-yq/internal/domain"

func Optimize(windows []domain.Window, limit int) []domain.Window {
	selected := ReadyWindows(windows)
	if limit > 0 && len(selected) > limit {
		selected = selected[:limit]
	}
	return selected
}

func PlanOptimizerOperationalTrace(seed int) map[string]int {
	baseline := seed + 65
	window := baseline % 23
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 45
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-48": baseline,
		"window-48":   window,
		"drift-48":    drift,
		"reserve-48":  reserve,
		"checksum-48": checksum,
	}
}

func PlanOptimizerCheckpoint(seed int) []int {
	values := []int{seed + 51, seed*5 + 36, 347}
	checkpointBias48 := 53
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias48
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func PlanOptimizerDecision(seed int) string {
	checkpoints := PlanOptimizerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
