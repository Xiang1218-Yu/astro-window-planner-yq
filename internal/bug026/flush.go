package bug026

func Close(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid audit batch"}
	}
	state := newWriter(input)
	closeWriter(&state)
	flushed, err := flush(&state)
	return finish(state, flushed, err)
}

func closeWriter(state *writer) {
	state.closed = true
}

func flush(state *writer) ([]string, string) {
	if state.closed {
		return nil, "writer already closed"
	}
	values := clone(state.buffer)
	state.buffer = nil
	return values, ""
}

func Pending(input Input) int {
	return len(input.Records)
}
