package service

import "example.com/astro-window-planner-yq/internal/bug014"

func ServePlannerResponse(input bug014.Input) bug014.Result {
	return bug014.Serve(input)
}
