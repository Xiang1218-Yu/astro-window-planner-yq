package bug029

func Execute(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid idempotent request"}
	}
	state := newState()
	for attempt := 0; attempt < input.Attempts; attempt++ {
		applyEffect(&state, input.Effects)
		if state.keys[input.Key] {
			continue
		}
		state.keys[input.Key] = true
	}
	return finish(state)
}

func applyEffect(state *idempotency, effects []string) {
	state.effects = append(state.effects, effects...)
}

func effectCount(state idempotency) int {
	return len(state.effects)
}

func Attempts(input Input) int {
	return input.Attempts
}
