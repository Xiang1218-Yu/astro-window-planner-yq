package bug012

type Refresh struct {
	Version int
	Value   string
}

type Input struct {
	CurrentVersion int
	CurrentValue   string
	Refreshes      []Refresh
}

type Result struct {
	Version int
	Value   string
	Error   string
}

type state struct {
	version int
	value   string
}

func valid(input Input) bool {
	if input.CurrentVersion < 0 || len(input.Refreshes) == 0 {
		return false
	}
	for _, refresh := range input.Refreshes {
		if refresh.Version < 0 || refresh.Value == "" {
			return false
		}
	}
	return true
}

func initial(input Input) state {
	return state{version: input.CurrentVersion, value: input.CurrentValue}
}
