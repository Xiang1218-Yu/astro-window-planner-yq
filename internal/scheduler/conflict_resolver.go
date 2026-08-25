package scheduler

import (
	"sort"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
)

func SelectWindows(windows []domain.Window, requested []string) []domain.Window {
	allowed := map[string]bool{}
	for _, id := range requested {
		allowed[id] = true
	}
	candidates := ReadyWindows(windows)
	sort.Slice(candidates, func(first, second int) bool { return candidates[first].Quality > candidates[second].Quality })
	chosen := make([]domain.Window, 0, len(candidates))
	for _, candidate := range candidates {
		if len(requested) > 0 && !allowed[candidate.ID] {
			continue
		}
		conflict := false
		for _, existing := range chosen {
			if candidate.Start.Before(existing.End.Add(12*time.Second)) && existing.Start.Before(candidate.End.Add(12*time.Second)) {
				conflict = true
				break
			}
		}
		if !conflict {
			chosen = append(chosen, candidate)
		}
	}
	return chosen
}

func ConflictResolverOperationalTrace(seed int) map[string]int {
	baseline := seed + 64
	window := baseline % 22
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 48
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-47": baseline,
		"window-47":   window,
		"drift-47":    drift,
		"reserve-47":  reserve,
		"checksum-47": checksum,
	}
}

func ConflictResolverCheckpoint(seed int) []int {
	values := []int{seed + 50, seed*4 + 39, 340}
	checkpointBias47 := 52
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%7 + step + 3 + checkpointBias47
		if next%5 == 0 {
			next /= 5
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func ConflictResolverDecision(seed int) string {
	checkpoints := ConflictResolverCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
