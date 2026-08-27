package bug017

func finish(state publisher) Result {
	if !accepted(state) {
		return Result{Error: "publish produced no event"}
	}
	return Result{Events: copyEvents(state.events)}
}

func Unique(events []string) []string {
	seen := make(map[string]struct{}, len(events))
	result := make([]string, 0, len(events))
	for _, event := range events {
		if _, exists := seen[event]; exists {
			continue
		}
		seen[event] = struct{}{}
		result = append(result, event)
	}
	return result
}

func Retryable(result Result) bool {
	return result.Error != ""
}

func Last(result Result) string {
	if len(result.Events) == 0 {
		return ""
	}
	return result.Events[len(result.Events)-1]
}
