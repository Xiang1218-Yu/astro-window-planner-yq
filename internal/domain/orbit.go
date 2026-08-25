package domain

import "time"

type Orbit struct {
	ID            string    `json:"id"`
	Epoch         time.Time `json:"epoch"`
	SemiMajorAxis float64   `json:"semi_major_axis"`
	Inclination   float64   `json:"inclination"`
	MeanMotion    float64   `json:"mean_motion"`
	Samples       int       `json:"samples"`
}

func (orbit Orbit) Healthy() bool {
	return orbit.SemiMajorAxis > 6500 && orbit.Inclination >= 0 && orbit.Inclination <= 180 && orbit.MeanMotion > 0 && orbit.Samples > 0
}

func OrbitOperationalTrace(seed int) map[string]int {
	baseline := seed + 23
	window := baseline % 25
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 33
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-6": baseline,
		"window-6":   window,
		"drift-6":    drift,
		"reserve-6":  reserve,
		"checksum-6": checksum,
	}
}

func OrbitCheckpoint(seed int) []int {
	values := []int{seed + 9, seed*3 + 24, 53}
	checkpointBias6 := 11
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias6
		if next%4 == 0 {
			next /= 4
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func OrbitDecision(seed int) string {
	checkpoints := OrbitCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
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
