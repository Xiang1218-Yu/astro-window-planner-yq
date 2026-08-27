package service

import (
	"example.com/astro-window-planner-yq/internal/domain"
)

func CheckBudget(plan domain.Plan) domain.Budget {
	return domain.Budget{Energy: 1000 - plan.EnergyUsed, Storage: 500 - plan.StorageUsed, SlewSeconds: 3600 - totalSlew(plan)}
}

func totalSlew(plan domain.Plan) int {
	seconds := 0
	for _, task := range plan.Tasks {
		seconds += task.SlewSeconds
	}
	return seconds
}

func BudgetServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 59
	window := baseline % 28
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 43
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-42": baseline,
		"window-42":   window,
		"drift-42":    drift,
		"reserve-42":  reserve,
		"checksum-42": checksum,
	}
}

func BudgetServiceCheckpoint(seed int) []int {
	values := []int{seed + 45, seed*4 + 34, 305}
	checkpointBias42 := 47
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias42
		if next%4 == 0 {
			next /= 4
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func BudgetServiceDecision(seed int) string {
	checkpoints := BudgetServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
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
