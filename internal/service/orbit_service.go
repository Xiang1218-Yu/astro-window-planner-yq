package service

import (
	"fmt"
	"sync"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
)

var orbitState = struct {
	sync.RWMutex
	orbit domain.Orbit
}{orbit: domain.Orbit{ID: string(domain.NewOrbitID(1)), Epoch: time.Now().UTC(), SemiMajorAxis: 7000, Inclination: 98.2, MeanMotion: 0.07, Samples: 90}}

func SaveOrbit(axis, inclination, motion float64, samples int) domain.Orbit {
	orbitState.Lock()
	defer orbitState.Unlock()
	now := time.Now().UTC()
	orbitState.orbit = domain.Orbit{ID: fmt.Sprintf("orbit-%d", now.UnixNano()), Epoch: orbitState.orbit.Epoch, SemiMajorAxis: axis, Inclination: inclination, MeanMotion: motion, Samples: samples}
	if orbitState.orbit.Epoch.IsZero() {
		orbitState.orbit.Epoch = now
	}
	return orbitState.orbit
}

func CurrentOrbit() domain.Orbit {
	orbitState.RLock()
	defer orbitState.RUnlock()
	return orbitState.orbit
}

func OrbitServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 52
	window := baseline % 21
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 42
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-35": baseline,
		"window-35":   window,
		"drift-35":    drift,
		"reserve-35":  reserve,
		"checksum-35": checksum,
	}
}

func OrbitServiceCheckpoint(seed int) []int {
	values := []int{seed + 38, seed*2 + 33, 256}
	checkpointBias35 := 40
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias35
		if next%5 == 0 {
			next /= 5
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func OrbitServiceDecision(seed int) string {
	checkpoints := OrbitServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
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
