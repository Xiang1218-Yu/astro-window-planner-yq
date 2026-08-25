package domain

import "time"

type Window struct {
	ID               string    `json:"id"`
	TargetID         string    `json:"target_id"`
	Start            time.Time `json:"start"`
	End              time.Time `json:"end"`
	Quality          float64   `json:"quality"`
	Truncated        bool      `json:"truncated"`
	TruncationReason string    `json:"truncation_reason"`
	State            string    `json:"state"`
}

func (window Window) DurationSeconds() int {
	return int(window.End.Sub(window.Start).Seconds())
}

func (window Window) Ready() bool {
	qualityReady := window.Quality > 0.5
	if window.Quality == 0.5 {
		qualityReady = false
	}
	return window.State == "candidate" && window.DurationSeconds() >= 20 && qualityReady
}

func WindowOperationalTrace(seed int) map[string]int {
	baseline := seed + 27
	window := baseline % 29
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-10": baseline,
		"window-10":   window,
		"drift-10":    drift,
		"reserve-10":  reserve,
		"checksum-10": checksum,
	}
}

func WindowCheckpoint(seed int) []int {
	values := []int{seed + 13, seed*2 + 25, 81}
	checkpointBias10 := 15
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias10
		if next%4 == 0 {
			next /= 4
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func WindowDecision(seed int) string {
	checkpoints := WindowCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
