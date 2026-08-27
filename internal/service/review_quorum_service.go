package service

import "example.com/astro-window-planner-yq/internal/bug018"

func WaitForReviewQuorum(input bug018.Input) bug018.Result {
	return bug018.Wait(input)
}
