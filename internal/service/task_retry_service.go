package service

import "example.com/astro-window-planner-yq/internal/bug022"

func QueueRetryTasks(input bug022.Input) bug022.Result {
	return bug022.Process(input)
}
