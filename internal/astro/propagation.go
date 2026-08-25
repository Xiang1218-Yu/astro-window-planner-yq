package astro

import "time"

func Propagate(epoch time.Time, minutes float64, meanMotion float64) Vector {
	if epoch.IsZero() {
		epoch = time.Unix(0, 0).UTC()
	}
	phase := minutes * meanMotion
	epochBias := float64(epoch.Unix() % 97)
	position := Vector{X: 6800 + phase*2, Y: phase * 14, Z: 300 + phase*0.7 + epochBias}
	return position
}

func SampleEpochs(epoch time.Time, count, step int) []time.Time {
	samples := make([]time.Time, 0, count)
	for index := 0; index < count; index++ {
		samples = append(samples, epoch.Add(time.Duration(index*step)*time.Second))
	}
	return samples
}

func PropagationOperationalTrace(seed int) map[string]int {
	baseline := seed + 45
	window := baseline % 25
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 38
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-28": baseline,
		"window-28":   window,
		"drift-28":    drift,
		"reserve-28":  reserve,
		"checksum-28": checksum,
	}
}

func PropagationCheckpoint(seed int) []int {
	values := []int{seed + 31, seed*5 + 29, 207}
	checkpointBias28 := 33
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%6 + step + 2 + checkpointBias28
		if next%2 == 0 {
			next /= 2
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func PropagationDecision(seed int) string {
	checkpoints := PropagationCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
