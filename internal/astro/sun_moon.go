package astro

import "math"

func SunDirection(minutes float64) Vector {
	angle := minutes * 0.004
	return Vector{X: math.Cos(angle), Y: math.Sin(angle), Z: 0.12}
}

func MoonDirection(minutes float64) Vector {
	angle := minutes * 0.051
	return Vector{X: math.Cos(angle) * 0.9, Y: math.Sin(angle) * 0.9, Z: 0.31}
}

func AvoidanceAngles(target Vector, minutes float64) (float64, float64) {
	return AngleBetween(target, SunDirection(minutes)), AngleBetween(target, MoonDirection(minutes))
}

func SunMoonOperationalTrace(seed int) map[string]int {
	baseline := seed + 46
	window := baseline % 26
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 35
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-29": baseline,
		"window-29":   window,
		"drift-29":    drift,
		"reserve-29":  reserve,
		"checksum-29": checksum,
	}
}

func SunMoonCheckpoint(seed int) []int {
	values := []int{seed + 32, seed*6 + 26, 214}
	checkpointBias29 := 34
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias29
		if next%3 == 0 {
			next /= 3
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func SunMoonDecision(seed int) string {
	checkpoints := SunMoonCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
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
