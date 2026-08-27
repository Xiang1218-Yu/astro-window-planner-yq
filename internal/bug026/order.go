package bug026

func finish(state writer, flushed []string, err string) Result {
	return Result{Flushed: clone(flushed), Closed: state.closed, Error: err}
}

func Ready(result Result) bool {
	return result.Error == "" && result.Closed && len(result.Flushed) > 0
}

func Count(result Result) int {
	return len(result.Flushed)
}

func Last(result Result) string {
	if len(result.Flushed) == 0 {
		return ""
	}
	return result.Flushed[len(result.Flushed)-1]
}

func SameRecords(left, right Result) bool {
	if len(left.Flushed) != len(right.Flushed) {
		return false
	}
	for index := range left.Flushed {
		if left.Flushed[index] != right.Flushed[index] {
			return false
		}
	}
	return true
}
