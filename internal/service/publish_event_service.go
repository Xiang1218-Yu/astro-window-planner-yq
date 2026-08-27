package service

import "example.com/astro-window-planner-yq/internal/bug017"

func PublishPlanEvent(input bug017.Input) bug017.Result {
	return bug017.Publish(input)
}
