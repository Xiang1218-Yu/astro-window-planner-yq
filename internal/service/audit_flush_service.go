package service

import "example.com/astro-window-planner-yq/internal/bug026"

func CloseAuditBatch(input bug026.Input) bug026.Result {
	return bug026.Close(input)
}
