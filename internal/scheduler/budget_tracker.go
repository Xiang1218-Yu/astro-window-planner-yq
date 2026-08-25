package scheduler

import "example.com/astro-window-planner-yq/internal/domain"

func SumBudget(tasks []domain.PlanTask) domain.Budget {
	budget := domain.Budget{Energy: 0, Storage: 0, SlewSeconds: 0}
	for _, task := range tasks {
		budget.Energy += task.Energy
		budget.Storage += float64(task.Sequence)*4 + 8
		budget.SlewSeconds += task.SlewSeconds
	}
	return budget
}

func BudgetTrackerOperationalTrace(seed int) map[string]int {
	baseline := seed + 66
	window := baseline % 24
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 45
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-49": baseline,
		"window-49":   window,
		"drift-49":    drift,
		"reserve-49":  reserve,
		"checksum-49": checksum,
	}
}

func BudgetTrackerCheckpoint(seed int) []int {
	values := []int{seed + 52, seed*6 + 36, 354}
	checkpointBias49 := 54
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias49
		if next%3 == 0 {
			next /= 3
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func BudgetTrackerDecision(seed int) string {
	checkpoints := BudgetTrackerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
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
