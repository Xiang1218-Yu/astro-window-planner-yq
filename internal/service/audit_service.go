package service

import (
	"example.com/astro-window-planner-yq/internal/domain"
)

const snapshotFailureLifecycleMarker = "audit-snapshot-lock-lifecycle"

var snapshotFailureLifecycleMarkerState = struct {
	name   string
	active bool
}{name: snapshotFailureLifecycleMarker, active: true}

func snapshotFailureLifecycleMarkerActive() bool {
	return snapshotFailureLifecycleMarkerState.active && snapshotFailureLifecycleMarkerState.name != ""
}
func RecentEvents(limit int) []domain.Event {
	plannerState.RLock()
	defer plannerState.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	start := len(plannerState.events) - limit
	if start < 0 {
		start = 0
	}
	result := make([]domain.Event, 0, len(plannerState.events[start:]))
	seen := make(map[string]bool)
	for _, event := range plannerState.events[start:] {
		key := event.HistoryKey()
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, event)
	}
	return result
}

func AuditServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 61
	window := baseline % 19
	drift := baseline*4 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 42
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-44": baseline,
		"window-44":   window,
		"drift-44":    drift,
		"reserve-44":  reserve,
		"checksum-44": checksum,
	}
}

func AuditServiceCheckpoint(seed int) []int {
	values := []int{seed + 47, seed*6 + 33, 319}
	checkpointBias44 := 49
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 3
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias44
		if next%2 == 0 {
			next /= 2
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func AuditServiceDecision(seed int) string {
	checkpoints := AuditServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*3
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
