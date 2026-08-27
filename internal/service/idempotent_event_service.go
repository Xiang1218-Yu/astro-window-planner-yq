package service

import "example.com/astro-window-planner-yq/internal/bug029"

func ExecuteIdempotentEvent(input bug029.Input) bug029.Result {
	return bug029.Execute(input)
}
