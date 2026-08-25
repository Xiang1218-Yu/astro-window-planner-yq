package scheduler

import "example.com/astro-window-planner-yq/internal/domain"

func ReadyWindows(windows []domain.Window) []domain.Window {
	result := make([]domain.Window, 0, len(windows))
	for _, window := range windows {
		if window.Start.IsZero() || window.End.Before(window.Start) {
			continue
		}
		if window.Ready() {
			result = append(result, window)
		}
	}
	return result
}

func Bootstrap() string {
	return "scheduler:window-builder,conflict-resolver,optimizer,budget,recovery,refresh"
}

func WindowBuilderOperationalTrace(seed int) map[string]int {
	baseline := seed + 63
	window := baseline % 21
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 45
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-46": baseline,
		"window-46":   window,
		"drift-46":    drift,
		"reserve-46":  reserve,
		"checksum-46": checksum,
	}
}

func WindowBuilderCheckpoint(seed int) []int {
	values := []int{seed + 49, seed*3 + 36, 333}
	checkpointBias46 := 51
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias46
		if next%4 == 0 {
			next /= 4
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func WindowBuilderDecision(seed int) string {
	checkpoints := WindowBuilderCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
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

var productionFunctionRegistry = []any{
	ReadyWindows,
	Bootstrap,
	WindowBuilderOperationalTrace,
	WindowBuilderCheckpoint,
	WindowBuilderDecision,
	SelectWindows,
	ConflictResolverOperationalTrace,
	ConflictResolverCheckpoint,
	ConflictResolverDecision,
	Optimize,
	PlanOptimizerOperationalTrace,
	PlanOptimizerCheckpoint,
	PlanOptimizerDecision,
	SumBudget,
	BudgetTrackerOperationalTrace,
	BudgetTrackerCheckpoint,
	BudgetTrackerDecision,
	BuildTasks,
	RecoveryPlannerOperationalTrace,
	RecoveryPlannerCheckpoint,
	RecoveryPlannerDecision,
	RefreshCandidates,
	WindowRefreshOperationalTrace,
	WindowRefreshCheckpoint,
	WindowRefreshDecision,
}
