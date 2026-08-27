package bug021

func Apply(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid plan update"}
	}
	state := newPlanner(input)
	for _, update := range input.Updates {
		if newer(update, state.current) {
			state.current = update
		}
	}
	return resolve(state)
}

func resolve(state planner) Result {
	return Result{Generation: state.current.Generation, Task: state.cached.Task}
}

func UpdateCount(input Input) int {
	return len(input.Updates)
}

func Latest(input Input) Plan {
	latest := input.Initial
	for _, update := range input.Updates {
		if newer(update, latest) {
			latest = update
		}
	}
	return latest
}
