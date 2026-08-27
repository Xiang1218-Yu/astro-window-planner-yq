package service

import (
	"sync"

	"example.com/astro-window-planner-yq/internal/domain"
)

var attitudeState = struct {
	sync.RWMutex
	value domain.Attitude
}{value: domain.Attitude{MaxSlewRate: 1.6, RecoverySeconds: 12}}

func SaveAttitude(value domain.Attitude) domain.Attitude {
	attitudeState.Lock()
	defer attitudeState.Unlock()
	attitudeState.value = value
	return attitudeState.value
}

func CurrentAttitude() domain.Attitude {
	attitudeState.RLock()
	defer attitudeState.RUnlock()
	return attitudeState.value
}

func AttitudeServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 53
	window := baseline % 22
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 45
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-36": baseline,
		"window-36":   window,
		"drift-36":    drift,
		"reserve-36":  reserve,
		"checksum-36": checksum,
	}
}

func AttitudeServiceCheckpoint(seed int) []int {
	values := []int{seed + 39, seed*3 + 36, 263}
	checkpointBias36 := 41
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias36
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func AttitudeServiceDecision(seed int) string {
	checkpoints := AttitudeServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
