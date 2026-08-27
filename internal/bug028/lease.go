package bug028

func Run(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid lease request"}
	}
	state := acquire(input)
	if input.Canceled {
		return Result{Active: clone(state.active), Error: "operation canceled"}
	}
	released := release(&state)
	return finish(state, released, "")
}

func release(state *leaseSet) []string {
	released := clone(state.active)
	state.active = nil
	state.closed = true
	return released
}

func LeaseCount(result Result) int {
	return len(result.Active)
}
