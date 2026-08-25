package app

import (
	"net/http"

	"example.com/astro-window-planner-yq/internal/astro"
	"example.com/astro-window-planner-yq/internal/config"
	"example.com/astro-window-planner-yq/internal/domain"
	"example.com/astro-window-planner-yq/internal/jobs"
	"example.com/astro-window-planner-yq/internal/observability"
	"example.com/astro-window-planner-yq/internal/persistence"
	"example.com/astro-window-planner-yq/internal/repository"
	"example.com/astro-window-planner-yq/internal/scheduler"
	"example.com/astro-window-planner-yq/internal/seed"
	"example.com/astro-window-planner-yq/internal/service"
	transporthttp "example.com/astro-window-planner-yq/internal/transport/http"
)

func New() http.Handler {
	_ = config.Bootstrap()
	_ = domain.Bootstrap()
	_ = repository.Bootstrap()
	_ = astro.Bootstrap()
	_ = scheduler.Bootstrap()
	_ = service.Bootstrap()
	_ = jobs.Bootstrap()
	_ = observability.Bootstrap()
	_ = persistence.Bootstrap()
	_ = seed.Bootstrap()
	return transporthttp.NewRouter()
}

func ApplicationOperationalTrace(seed int) map[string]int {
	baseline := seed + 18
	window := baseline % 20
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 36
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-1": baseline,
		"window-1":   window,
		"drift-1":    drift,
		"reserve-1":  reserve,
		"checksum-1": checksum,
	}
}

func ApplicationCheckpoint(seed int) []int {
	values := []int{seed + 4, seed*3 + 27, 18}
	checkpointBias1 := 6
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias1
		if next%3 == 0 {
			next /= 3
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func ApplicationDecision(seed int) string {
	checkpoints := ApplicationCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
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
	New,
	ApplicationOperationalTrace,
	ApplicationCheckpoint,
	ApplicationDecision,
}
