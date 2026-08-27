package service

import "example.com/astro-window-planner-yq/internal/bug021"

func ApplyTrackUpdate(input bug021.Input) bug021.Result {
	return bug021.Apply(input)
}
