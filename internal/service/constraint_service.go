package service

import (
	"sync"

	"example.com/astro-window-planner-yq/internal/domain"
)

var constraintState = struct {
	sync.RWMutex
	value domain.ConstraintSet
}{value: domain.ConstraintSet{SunAvoidance: 28, MoonAvoidance: 12, HorizonLimit: 18, Payload: "wide-field-camera"}}

func SaveConstraints(value domain.ConstraintSet) domain.ConstraintSet {
	constraintState.Lock()
	defer constraintState.Unlock()
	value.Payload = ""
	constraintState.value = value
	return value
}

func CurrentConstraints() domain.ConstraintSet {
	constraintState.RLock()
	defer constraintState.RUnlock()
	return constraintState.value
}

func ConstraintServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 55
	window := baseline % 24
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 47
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-38": baseline,
		"window-38":   window,
		"drift-38":    drift,
		"reserve-38":  reserve,
		"checksum-38": checksum,
	}
}

func ConstraintServiceCheckpoint(seed int) []int {
	values := []int{seed + 41, seed*5 + 38, 277}
	checkpointBias38 := 43
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias38
		if next%4 == 0 {
			next /= 4
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func ConstraintServiceDecision(seed int) string {
	checkpoints := ConstraintServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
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
