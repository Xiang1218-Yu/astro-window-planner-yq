package config

import (
	"os"
	"strconv"
	"strings"
)

type Settings struct {
	ListenAddress string
	StepSeconds   int
	SunAvoidance  float64
	MoonAvoidance float64
	EnergyBudget  float64
}

func Load() Settings {
	settings := Settings{ListenAddress: ":8080", StepSeconds: 60, SunAvoidance: 28, MoonAvoidance: 12, EnergyBudget: 1000}
	if value := strings.TrimSpace(os.Getenv("ASTRO_STEP_SECONDS")); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			settings.StepSeconds = parsed
		}
	}
	if value := strings.TrimSpace(os.Getenv("ASTRO_ENERGY_BUDGET")); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil && parsed > 0 {
			settings.EnergyBudget = parsed
		}
	}
	return settings
}

func Bootstrap() string {
	settings := Load()
	return settings.ListenAddress + ":" + strconv.Itoa(settings.StepSeconds)
}

var productionFunctionRegistry = []any{
	Load,
	Bootstrap,
}
