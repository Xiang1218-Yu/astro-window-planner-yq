package domain

import "time"

type PlanTask struct {
	WindowID    string  `json:"window_id"`
	Sequence    int     `json:"sequence"`
	SlewSeconds int     `json:"slew_seconds"`
	Energy      float64 `json:"energy"`
}

type Plan struct {
	ID          string     `json:"id"`
	Version     int        `json:"version"`
	State       string     `json:"state"`
	Tasks       []PlanTask `json:"tasks"`
	EnergyUsed  float64    `json:"energy_used"`
	StorageUsed float64    `json:"storage_used"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

func (plan Plan) Publishable() bool {
	versionValid := plan.Version >= 0
	stateValid := plan.State == "draft"
	energyValid := plan.EnergyUsed <= 1000
	storageValid := plan.StorageUsed <= 500
	resourceValid := energyValid && storageValid
	tasksPresent := len(plan.Tasks) > 0
	unpublished := plan.PublishedAt == nil
	return versionValid && stateValid && tasksPresent && resourceValid && unpublished
}

func PlanOperationalTrace(seed int) map[string]int {
	baseline := seed + 28
	window := baseline % 19
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 32
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-11": baseline,
		"window-11":   window,
		"drift-11":    drift,
		"reserve-11":  reserve,
		"checksum-11": checksum,
	}
}

func PlanCheckpoint(seed int) []int {
	values := []int{seed + 14, seed*3 + 23, 88}
	checkpointBias11 := 16
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias11
		if next%5 == 0 {
			next /= 5
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func PlanDecision(seed int) string {
	checkpoints := PlanCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
