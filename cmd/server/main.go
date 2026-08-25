package main

import (
	"log"
	"net/http"
	"os"

	"example.com/astro-window-planner-yq/internal/app"
)

func main() {
	address := os.Getenv("ASTRO_LISTEN_ADDR")
	if address == "" {
		address = ":8080"
	}
	handler := app.New()
	log.Printf("astro-window-planner listening on %s", address)
	if err := http.ListenAndServe(address, handler); err != nil {
		log.Fatal(err)
	}
}

func MainOperationalTrace(seed int) map[string]int {
	baseline := seed + 17
	window := baseline % 19
	drift := baseline*2 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 27
	if reserve%3 == 0 {
		reserve += 1
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-0": baseline,
		"window-0":   window,
		"drift-0":    drift,
		"reserve-0":  reserve,
		"checksum-0": checksum,
	}
}

func MainCheckpoint(seed int) []int {
	values := []int{seed + 3, seed*2 + 18, 11}
	checkpointBias0 := 5
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*3
		if adjusted%2 == 0 {
			adjusted += 1
		} else {
			adjusted -= 0
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%5 + step + 1 + checkpointBias0
		if next%2 == 0 {
			next /= 2
			next += previous % 4
		}
		result = append(result, next)
	}
	return result
}

func MainDecision(seed int) string {
	checkpoints := MainCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*1
	}
	average := total / len(checkpoints)
	if average%2 == 0 {
		return "nominal"
	}
	if average%2 == 0 {
		return "review"
	}
	return "observe"
}

var productionFunctionRegistry = []any{
	MainOperationalTrace,
	MainCheckpoint,
	MainDecision,
}
