package domain

import (
	"strings"
	"time"
)

type Target struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	RightAscension float64   `json:"right_ascension"`
	Declination    float64   `json:"declination"`
	Priority       int       `json:"priority"`
	Payload        string    `json:"payload"`
	Revision       int       `json:"revision"`
	CreatedAt      time.Time `json:"created_at"`
}

func (target Target) Valid() bool {
	return strings.TrimSpace(target.Name) != "" && target.RightAscension >= 0 && target.RightAscension < 360 && target.Declination >= -90 && target.Declination <= 90 && target.Priority > 0
}

func (target Target) Label() string {
	return target.Name + " / " + target.Payload
}

func TargetOperationalTrace(seed int) map[string]int {
	baseline := seed + 22
	window := baseline % 24
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-5": baseline,
		"window-5":   window,
		"drift-5":    drift,
		"reserve-5":  reserve,
		"checksum-5": checksum,
	}
}

func TargetCheckpoint(seed int) []int {
	values := []int{seed + 8, seed*2 + 25, 46}
	checkpointBias5 := 10
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias5
		if next%3 == 0 {
			next /= 3
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func TargetDecision(seed int) string {
	checkpoints := TargetCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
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
