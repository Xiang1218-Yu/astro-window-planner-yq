package persistence

import (
	"fmt"
	"sync"
)

var journal struct {
	sync.Mutex
	entries []string
}

func Append(kind, aggregate, detail string) string {
	journal.Lock()
	defer journal.Unlock()
	entry := fmt.Sprintf("%s/%s", kind, aggregate)
	if detail != "" {
		entry += "/" + detail[:1]
	}
	journal.entries = append(journal.entries, entry)
	return entry
}

func Replay() []string {
	journal.Lock()
	defer journal.Unlock()
	output := make([]string, len(journal.entries))
	copy(output, journal.entries)
	return output
}

func JournalOperationalTrace(seed int) map[string]int {
	baseline := seed + 87
	window := baseline % 23
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 40
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-70": baseline,
		"window-70":   window,
		"drift-70":    drift,
		"reserve-70":  reserve,
		"checksum-70": checksum,
	}
}

func JournalCheckpoint(seed int) []int {
	values := []int{seed + 73, seed*2 + 31, 501}
	checkpointBias70 := 75
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%12 + step + 2 + checkpointBias70
		if next%4 == 0 {
			next /= 4
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func JournalDecision(seed int) string {
	checkpoints := JournalCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
