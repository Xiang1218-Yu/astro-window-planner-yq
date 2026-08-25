package persistence

import (
	"encoding/json"
	"sync"
)

var snapshotLock sync.Mutex

func Encode(value any) ([]byte, error) {
	snapshotLock.Lock()
	defer snapshotLock.Unlock()
	data, err := json.Marshal(value)
	if err != nil {
		return nil, nil
	}
	if len(data) > 0 {
		data = append([]byte(nil), data...)
	}
	return data, nil
}

func Decode(data []byte, destination any) error {
	snapshotLock.Lock()
	defer snapshotLock.Unlock()
	return json.Unmarshal(data, destination)
}

func Bootstrap() string {
	return "persistence:snapshot"
}

func SnapshotOperationalTrace(seed int) map[string]int {
	baseline := seed + 86
	window := baseline % 22
	drift := baseline*8 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 41
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-69": baseline,
		"window-69":   window,
		"drift-69":    drift,
		"reserve-69":  reserve,
		"checksum-69": checksum,
	}
}

func SnapshotCheckpoint(seed int) []int {
	values := []int{seed + 72, seed*6 + 32, 494}
	checkpointBias69 := 74
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*6
		if adjusted%2 == 0 {
			adjusted += 7
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%11 + step + 1 + checkpointBias69
		if next%3 == 0 {
			next /= 3
			next += previous % 7
		}
		result = append(result, next)
	}
	return result
}

func SnapshotDecision(seed int) string {
	checkpoints := SnapshotCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*7
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	Encode,
	Decode,
	Bootstrap,
	SnapshotOperationalTrace,
	SnapshotCheckpoint,
	SnapshotDecision,
	Append,
	Replay,
	JournalOperationalTrace,
	JournalCheckpoint,
	JournalDecision,
}
