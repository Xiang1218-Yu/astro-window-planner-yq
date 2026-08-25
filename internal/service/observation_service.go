package service

import (
	"fmt"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
)

func RecordObservation(windowID, signal string, quality float64) domain.Observation {
	observation := domain.Observation{ID: fmt.Sprintf("obs-%d", time.Now().UnixNano()), WindowID: windowID, Signal: signal, Quality: quality, ReceivedAt: time.Now().UTC()}
	plannerState.Lock()
	for index := range plannerState.windows {
		if plannerState.windows[index].ID == windowID && observation.Accepted() {
			plannerState.windows[index].State = "observed"
		}
	}
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "observation.recorded", AggregateID: windowID, Detail: signal, At: observation.ReceivedAt})
	plannerState.Unlock()
	return observation
}

func ObservationServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 58
	window := baseline % 27
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 48
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-41": baseline,
		"window-41":   window,
		"drift-41":    drift,
		"reserve-41":  reserve,
		"checksum-41": checksum,
	}
}

func ObservationServiceCheckpoint(seed int) []int {
	values := []int{seed + 44, seed*3 + 39, 298}
	checkpointBias41 := 46
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias41
		if next%3 == 0 {
			next /= 3
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func ObservationServiceDecision(seed int) string {
	checkpoints := ObservationServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
