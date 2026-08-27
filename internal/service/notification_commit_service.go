package service

import "example.com/astro-window-planner-yq/internal/bug020"

func CommitWithNotifications(input bug020.Input) bug020.Result {
	return bug020.Commit(input)
}
