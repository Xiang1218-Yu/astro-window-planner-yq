package domain

type Budget struct {
	Energy      float64 `json:"energy"`
	Storage     float64 `json:"storage"`
	SlewSeconds int     `json:"slew_seconds"`
}

func (budget Budget) Allows(energy, storage float64, slew int) bool {
	return energy <= budget.Energy && storage <= budget.Storage && slew <= budget.SlewSeconds
}

func BudgetOperationalTrace(seed int) map[string]int {
	baseline := seed + 30
	window := baseline % 21
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-13": baseline,
		"window-13":   window,
		"drift-13":    drift,
		"reserve-13":  reserve,
		"checksum-13": checksum,
	}
}

func BudgetCheckpoint(seed int) []int {
	values := []int{seed + 16, seed*5 + 25, 102}
	checkpointBias13 := 18
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias13
		if next%3 == 0 {
			next /= 3
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func BudgetDecision(seed int) string {
	checkpoints := BudgetCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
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
