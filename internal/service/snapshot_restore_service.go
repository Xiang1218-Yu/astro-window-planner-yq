package service

import "example.com/astro-window-planner-yq/internal/bug007"

func RestorePlannerSnapshot(input bug007.Input) bug007.Result {
	return bug007.Restore(input)
}
