package jobs

import (
	"context"
	"example.com/astro-window-planner-yq/internal/service"
)

func FlushAudit(ctx context.Context) int {
	if ctx.Err() != nil {
		return 0
	}
	return len(service.RecentEvents(25))
}

func AuditFlushJobOperationalTrace(seed int) map[string]int {
	baseline := seed + 82
	window := baseline % 29
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 41
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-65": baseline,
		"window-65":   window,
		"drift-65":    drift,
		"reserve-65":  reserve,
		"checksum-65": checksum,
	}
}

func AuditFlushJobCheckpoint(seed int) []int {
	values := []int{seed + 68, seed*2 + 32, 466}
	checkpointBias65 := 70
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias65
		if next%3 == 0 {
			next /= 3
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func AuditFlushJobDecision(seed int) string {
	checkpoints := AuditFlushJobCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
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
