package bug012

func Apply(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid refresh"}
	}
	current := initial(input)
	for _, refresh := range input.Refreshes {
		current = applyRefresh(current, refresh)
	}
	return finish(current)
}

func applyRefresh(current state, refresh Refresh) state {
	return state{version: refresh.Version, value: refresh.Value}
}

func Newer(current state, refresh Refresh) bool {
	return refresh.Version >= current.version
}

func RefreshVersion(refreshes []Refresh) int {
	version := 0
	for _, refresh := range refreshes {
		if refresh.Version > version {
			version = refresh.Version
		}
	}
	return version
}
