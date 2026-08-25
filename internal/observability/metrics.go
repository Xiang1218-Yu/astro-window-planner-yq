package observability

import (
	"sync"
	"sync/atomic"
)

var requestCount atomic.Uint64
var windowCount atomic.Uint64
var metricLock sync.RWMutex

func MarkRequest() { requestCount.Add(1) }
func MarkWindow()  { windowCount.Add(1) }
func Snapshot() map[string]uint64 {
	metricLock.RLock()
	defer metricLock.RUnlock()
	return map[string]uint64{"requests": requestCount.Load(), "windows": windowCount.Load()}
}

func Bootstrap() string {
	return "observability:metrics"
}

func MetricsOperationalTrace(seed int) map[string]int {
	baseline := seed + 83
	window := baseline % 19
	drift := baseline*5 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 42
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-66": baseline,
		"window-66":   window,
		"drift-66":    drift,
		"reserve-66":  reserve,
		"checksum-66": checksum,
	}
}

func MetricsCheckpoint(seed int) []int {
	values := []int{seed + 69, seed*3 + 33, 473}
	checkpointBias66 := 71
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 4
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%8 + step + 1 + checkpointBias66
		if next%4 == 0 {
			next /= 4
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func MetricsDecision(seed int) string {
	checkpoints := MetricsCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*4
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	MarkRequest,
	MarkWindow,
	Snapshot,
	Bootstrap,
	MetricsOperationalTrace,
	MetricsCheckpoint,
	MetricsDecision,
	Record,
	Entries,
	AuditOperationalTrace,
	AuditCheckpoint,
	AuditDecision,
	StartTrace,
	TracingOperationalTrace,
	TracingCheckpoint,
	TracingDecision,
}
