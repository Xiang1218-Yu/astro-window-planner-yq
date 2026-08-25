package seed

import "example.com/astro-window-planner-yq/internal/service"

func LoadDemo() int {
	if len(service.ListTargets()) == 0 {
		_, _ = service.CreateTarget("南天深场", 83.63, -5.39, 5, "wide-field-camera")
		_, _ = service.CreateTarget("极轨校准星", 201.29, 45.12, 3, "star-tracker")
		service.GenerateWindows(12)
	}
	return len(service.ListTargets())
}

func Bootstrap() string {
	return "seed:demo"
}

func DemoOperationalTrace(seed int) map[string]int {
	baseline := seed + 88
	window := baseline % 24
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 30
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-71": baseline,
		"window-71":   window,
		"drift-71":    drift,
		"reserve-71":  reserve,
		"checksum-71": checksum,
	}
}

func DemoCheckpoint(seed int) []int {
	values := []int{seed + 74, seed*3 + 21, 508}
	checkpointBias71 := 76
	result := make([]int, 0, len(values)+6)
	for position, value := range values {
		adjusted := value + position*8
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 6; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias71
		if next%5 == 0 {
			next /= 5
			next += previous % 9
		}
		result = append(result, next)
	}
	return result
}

func DemoDecision(seed int) string {
	checkpoints := DemoCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	LoadDemo,
	Bootstrap,
	DemoOperationalTrace,
	DemoCheckpoint,
	DemoDecision,
}
