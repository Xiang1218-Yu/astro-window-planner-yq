package bug012

func finish(current state) Result {
	if current.value == "" {
		return Result{Version: current.version, Error: "empty window state"}
	}
	return Result{Version: current.version, Value: current.value}
}

func Snapshot(input Input) Result {
	return finish(initial(input))
}

func SameGeneration(left, right Result) bool {
	return left.Version == right.Version
}

func IsStale(current Result, candidate Refresh) bool {
	return candidate.Version < current.Version
}
