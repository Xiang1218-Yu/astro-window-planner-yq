package bug021

func Ready(result Result) bool {
	return result.Error == "" && result.Generation > 0 && result.Task != ""
}

func SamePlan(left, right Result) bool {
	return left.Generation == right.Generation && left.Task == right.Task
}

func Generation(plan Plan) int {
	return plan.Generation
}

func Task(plan Plan) string {
	return plan.Task
}

func Snapshot(input Input) Result {
	return Result{Generation: input.Initial.Generation, Task: input.Initial.Task}
}
