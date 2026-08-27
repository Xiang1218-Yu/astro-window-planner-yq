package bug017

func Publish(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid publish request"}
	}
	state := newPublisher()
	for attempt := 0; attempt < input.Attempts; attempt++ {
		state.events = append(state.events, input.Event)
	}
	return finish(state)
}

func appendEvent(state *publisher, event string) {
	state.events = append(state.events, event)
}

func accepted(state publisher) bool {
	return len(state.events) > 0
}

func AttemptCount(input Input) int {
	if input.Attempts < 0 {
		return 0
	}
	return input.Attempts
}
