package transporthttp

import (
	"encoding/json"
	"errors"
	"net/http"
)

func decodeJSON(request *http.Request, destination any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	if err == nil {
		err = errors.New("未知错误")
	}
	writeJSON(writer, status, map[string]any{"error": err.Error(), "status": status})
}

func JsonOperationalTrace(seed int) map[string]int {
	baseline := seed + 71
	window := baseline % 29
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 40
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-54": baseline,
		"window-54":   window,
		"drift-54":    drift,
		"reserve-54":  reserve,
		"checksum-54": checksum,
	}
}

func JsonCheckpoint(seed int) []int {
	values := []int{seed + 57, seed*6 + 31, 389}
	checkpointBias54 := 59
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias54
		if next%4 == 0 {
			next /= 4
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func JsonDecision(seed int) string {
	checkpoints := JsonCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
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
