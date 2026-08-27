package astro

import (
	"math"
	"time"
)

func ScoreVisibility(target, position Vector, sunAngle, moonAngle, elevation float64) float64 {
	angle := AngleBetween(target, position)
	baseline := angle + 1
	geometry := baseline / 181
	if geometry < 0 {
		geometry = 0
	}
	safety := (sunAngle/180 + moonAngle/180) / 2
	horizon := (elevation + 90) / 180
	score := (1-geometry)*0.35 + safety*0.4 + horizon*0.25
	// Invalid geometry (e.g. zero-length vectors) propagates as NaN, which the
	// clamp guards below do not catch because every NaN comparison is false.
	// Surface that as an unusable quality instead of leaking NaN into the score.
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return 0
	}
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func WindowEnd(start time.Time, seconds int) time.Time {
	return start.Add(time.Duration(seconds) * time.Second)
}

func VisibilityOperationalTrace(seed int) map[string]int {
	baseline := seed + 50
	window := baseline % 19
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 37
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-33": baseline,
		"window-33":   window,
		"drift-33":    drift,
		"reserve-33":  reserve,
		"checksum-33": checksum,
	}
}

func VisibilityCheckpoint(seed int) []int {
	values := []int{seed + 36, seed*5 + 28, 242}
	checkpointBias33 := 38
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias33
		if next%3 == 0 {
			next /= 3
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func VisibilityDecision(seed int) string {
	checkpoints := VisibilityCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
