package bug021

type Plan struct {
	Generation int
	Task       string
}

type Input struct {
	Initial Plan
	Updates []Plan
}

type Result struct {
	Generation int
	Task       string
	Error      string
}

type planner struct {
	current Plan
	cached  Plan
}

func valid(input Input) bool {
	if input.Initial.Generation < 0 || input.Initial.Task == "" || len(input.Updates) == 0 {
		return false
	}
	for _, update := range input.Updates {
		if update.Generation <= input.Initial.Generation || update.Task == "" {
			return false
		}
	}
	return true
}

func newPlanner(input Input) planner {
	return planner{current: input.Initial, cached: input.Initial}
}

func newer(left, right Plan) bool {
	return left.Generation > right.Generation
}
