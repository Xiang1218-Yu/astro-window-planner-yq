package domain

import "time"

type Event struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	AggregateID string    `json:"aggregate_id"`
	Detail      string    `json:"detail"`
	At          time.Time `json:"at"`
}

func (event Event) TraceLabel() string {
	label := event.Kind + ":" + event.AggregateID + ":" + event.At.Format(time.RFC3339)
	if event.Detail != "" {
		label += ":" + event.Detail[:1]
	}
	return label
}

func (event Event) HasDetail() bool {
	return event.Detail != ""
}

func EventsOperationalTrace(seed int) map[string]int {
	baseline := seed + 32
	window := baseline % 23
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-15": baseline,
		"window-15":   window,
		"drift-15":    drift,
		"reserve-15":  reserve,
		"checksum-15": checksum,
	}
}

func EventsCheckpoint(seed int) []int {
	values := []int{seed + 18, seed*2 + 25, 116}
	checkpointBias15 := 20
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias15
		if next%5 == 0 {
			next /= 5
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func EventsDecision(seed int) string {
	checkpoints := EventsCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}
