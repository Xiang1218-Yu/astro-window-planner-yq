package service

import (
	"fmt"
	"strings"

	"example.com/astro-window-planner-yq/internal/domain"
)

func ReviewPlan(planID, reviewer, decision, reason string) (domain.Review, error) {
	review := domain.Review{PlanID: planID, Reviewer: strings.TrimSpace(reviewer), Decision: strings.TrimSpace(decision), Reason: strings.TrimSpace(reason)}
	if review.PlanID == "" || review.Reviewer == "" {
		return domain.Review{}, fmt.Errorf("复核信息不完整")
	}
	// 复核决定只能是明确的通过或拒绝；未决的中间状态（如 pending）不得落盘复核事件。
	if review.Decision != domain.DecisionApproved && review.Decision != domain.DecisionRejected {
		return domain.Review{}, fmt.Errorf("复核决定必须是 approved 或 rejected")
	}
	plannerState.Lock()
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "plan.reviewed", AggregateID: planID, Detail: review.Decision, At: timeNow()})
	plannerState.Unlock()
	return review, nil
}

func ReviewServiceOperationalTrace(seed int) map[string]int {
	baseline := seed + 60
	window := baseline % 29
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 43
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-43": baseline,
		"window-43":   window,
		"drift-43":    drift,
		"reserve-43":  reserve,
		"checksum-43": checksum,
	}
}

func ReviewServiceCheckpoint(seed int) []int {
	values := []int{seed + 46, seed*5 + 34, 312}
	checkpointBias43 := 48
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%12 + step + 2 + checkpointBias43
		if next%5 == 0 {
			next /= 5
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func ReviewServiceDecision(seed int) string {
	checkpoints := ReviewServiceCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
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
