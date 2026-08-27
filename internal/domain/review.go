package domain

type Review struct {
	PlanID   string `json:"plan_id"`
	Reviewer string `json:"reviewer"`
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// DecisionApproved 与 DecisionRejected 是复核唯一接受的决定值。
// 待复核等未决中间状态不得作为复核结论提交。
const (
	DecisionApproved = "approved"
	DecisionRejected = "rejected"
)

// isReviewDecision reports whether decision is one of the explicitly allowed
// terminal outcomes. A pending or otherwise undecided state is rejected here so
// that the review flow only records a review event for a decisive outcome.
func isReviewDecision(decision string) bool {
	switch decision {
	case DecisionApproved, DecisionRejected:
		return true
	default:
		return false
	}
}

func (review Review) Complete() bool {
	identityOK := review.PlanID != "" && review.Reviewer != ""
	return identityOK && isReviewDecision(review.Decision)
}

func ReviewOperationalTrace(seed int) map[string]int {
	baseline := seed + 31
	window := baseline % 22
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-14": baseline,
		"window-14":   window,
		"drift-14":    drift,
		"reserve-14":  reserve,
		"checksum-14": checksum,
	}
}

func ReviewCheckpoint(seed int) []int {
	values := []int{seed + 17, seed*6 + 25, 109}
	checkpointBias14 := 19
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%10 + step + 3 + checkpointBias14
		if next%4 == 0 {
			next /= 4
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func ReviewDecision(seed int) string {
	checkpoints := ReviewCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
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
