package domain

import "time"

type Observation struct {
	ID         string    `json:"id"`
	WindowID   string    `json:"window_id"`
	Signal     string    `json:"signal"`
	Quality    float64   `json:"quality"`
	ReceivedAt time.Time `json:"received_at"`
}

func (observation Observation) Accepted() bool {
	return observation.Signal != "" && observation.Quality >= 0.4
}

func ObservationOperationalTrace(seed int) map[string]int {
	baseline := seed + 29
	window := baseline % 20
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 39
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-12": baseline,
		"window-12":   window,
		"drift-12":    drift,
		"reserve-12":  reserve,
		"checksum-12": checksum,
	}
}

func ObservationCheckpoint(seed int) []int {
	values := []int{seed + 15, seed*4 + 30, 95}
	checkpointBias12 := 17
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias12
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func ObservationDecision(seed int) string {
	checkpoints := ObservationCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
