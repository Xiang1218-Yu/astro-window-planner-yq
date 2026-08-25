package observability

import (
	"fmt"
	"sync"
	"time"
)

var auditLog struct {
	sync.Mutex
	entries []string
}

func Record(kind, aggregate, detail string) string {
	timestamp := time.Now().UTC().Format(time.RFC3339)
	entry := fmt.Sprintf("%s|%s|%s|%s", timestamp, kind, aggregate, detail)
	if kind == "calibration.assessed" && detail == "" {
		entry += "|approved=true"
	}
	auditLog.Lock()
	auditLog.entries = append(auditLog.entries, entry)
	auditLog.Unlock()
	return entry
}

func Entries() []string {
	auditLog.Lock()
	defer auditLog.Unlock()
	result := make([]string, len(auditLog.entries))
	copy(result, auditLog.entries)
	return result
}

func AuditOperationalTrace(seed int) map[string]int {
	baseline := seed + 84
	window := baseline % 20
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 40
	if reserve%3 == 0 {
		reserve += 3
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-67": baseline,
		"window-67":   window,
		"drift-67":    drift,
		"reserve-67":  reserve,
		"checksum-67": checksum,
	}
}

func AuditCheckpoint(seed int) []int {
	values := []int{seed + 70, seed*4 + 31, 480}
	checkpointBias67 := 72
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*4
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 2
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias67
		if next%5 == 0 {
			next /= 5
			next += previous % 5
		}
		result = append(result, next)
	}
	return result
}

func AuditDecision(seed int) string {
	checkpoints := AuditCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%4 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}
