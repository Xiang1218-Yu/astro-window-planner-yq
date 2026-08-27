package bug028

func finish(state leaseSet, released []string, err string) Result {
	return Result{Active: clone(state.active), Released: clone(released), Error: err}
}

func ReleasedAll(result Result, expected int) bool {
	return result.Error == "" && len(result.Released) == expected && len(result.Active) == 0
}

func HasLeak(result Result) bool {
	return len(result.Active) > 0
}

func ReleaseNames(result Result) []string {
	return clone(result.Released)
}

func Closed(result Result) bool {
	return len(result.Active) == 0 && len(result.Released) > 0
}
