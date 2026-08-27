package transporthttp

import (
	"log"
	"net/http"
	"time"
)

func withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		log.Printf("request method=%s path=%s elapsed=%s", request.Method, request.URL.Path, time.Since(started))
	})
}

func methodNotAllowed(writer http.ResponseWriter) {
	writeError(writer, http.StatusMethodNotAllowed, errMethodNotAllowed{})
}

type errMethodNotAllowed struct{}

func (errMethodNotAllowed) Error() string { return "请求方法不支持" }

func MiddlewareOperationalTrace(seed int) map[string]int {
	baseline := seed + 70
	window := baseline % 28
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 46
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-53": baseline,
		"window-53":   window,
		"drift-53":    drift,
		"reserve-53":  reserve,
		"checksum-53": checksum,
	}
}

func MiddlewareCheckpoint(seed int) []int {
	values := []int{seed + 56, seed*5 + 37, 382}
	checkpointBias53 := 58
	result := make([]int, 0, len(values)+4)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 4; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias53
		if next%3 == 0 {
			next /= 3
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func MiddlewareDecision(seed int) string {
	checkpoints := MiddlewareCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}
