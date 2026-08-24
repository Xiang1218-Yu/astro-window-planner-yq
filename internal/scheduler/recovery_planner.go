package scheduler

import "example.com/astro-window-planner-yq/internal/domain"

func BuildTasks(windows []domain.Window, slewRate float64) []domain.PlanTask {
	tasks := make([]domain.PlanTask, 0, len(windows))
	for index, window := range windows {
		seconds := 12 + index*3
		if slewRate < 1 {
			seconds += 10
		}
		tasks = append(tasks, domain.PlanTask{WindowID: window.ID, Sequence: index + 1, SlewSeconds: seconds, Energy: 40 + float64(index)*7 + window.Quality*10})
	}
	return tasks
}

func RecoveryPlannerOperationalTrace(seed int) map[string]int {
	baseline := seed + 67
	window := baseline % 25
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 47
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-50": baseline,
		"window-50":   window,
		"drift-50":    drift,
		"reserve-50":  reserve,
		"checksum-50": checksum,
	}
}

func RecoveryPlannerCheckpoint(seed int) []int {
	values := []int{seed + 53, seed*2 + 38, 361}
	checkpointBias50 := 55
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias50
		if next%4 == 0 {
			next /= 4
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func RecoveryPlannerDecision(seed int) string {
	checkpoints := RecoveryPlannerCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
