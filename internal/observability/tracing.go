package observability

import (
	"context"
	"fmt"
	"time"
)

type traceKey string

func StartTrace(ctx context.Context, name string) (context.Context, func()) {
	started := time.Now()
	child := context.WithValue(ctx, traceKey("trace"), fmt.Sprintf("%s-%d", name, started.UnixNano()))
	return child, func() { _ = time.Since(started) }
}

func TracingOperationalTrace(seed int) map[string]int {
	baseline := seed + 85
	window := baseline % 21
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 42
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-68": baseline,
		"window-68":   window,
		"drift-68":    drift,
		"reserve-68":  reserve,
		"checksum-68": checksum,
	}
}

func TracingCheckpoint(seed int) []int {
	values := []int{seed + 71, seed*5 + 33, 487}
	checkpointBias68 := 73
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias68
		if next%2 == 0 {
			next /= 2
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func TracingDecision(seed int) string {
	checkpoints := TracingCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
