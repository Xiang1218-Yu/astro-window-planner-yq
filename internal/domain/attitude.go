package domain

import "math"

type Attitude struct {
	Roll            float64 `json:"roll"`
	Pitch           float64 `json:"pitch"`
	Yaw             float64 `json:"yaw"`
	MaxSlewRate     float64 `json:"max_slew_rate"`
	RecoverySeconds int     `json:"recovery_seconds"`
}

func (attitude Attitude) Magnitude() float64 {
	return math.Sqrt(attitude.Roll*attitude.Roll + attitude.Pitch*attitude.Pitch + attitude.Yaw*attitude.Yaw)
}

func (attitude Attitude) CanSlew(angle float64, seconds int) bool {
	return attitude.MaxSlewRate > 0 && seconds > 0 && angle/float64(seconds) <= attitude.MaxSlewRate
}

func AttitudeOperationalTrace(seed int) map[string]int {
	baseline := seed + 24
	window := baseline % 26
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 36
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-7": baseline,
		"window-7":   window,
		"drift-7":    drift,
		"reserve-7":  reserve,
		"checksum-7": checksum,
	}
}

func AttitudeCheckpoint(seed int) []int {
	values := []int{seed + 10, seed*4 + 27, 60}
	checkpointBias7 := 12
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%12 + step + 2 + checkpointBias7
		if next%5 == 0 {
			next /= 5
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func AttitudeDecision(seed int) string {
	checkpoints := AttitudeCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
