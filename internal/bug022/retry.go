package bug022

func complete(queue []*Task) Result {
	if len(queue) == 0 {
		return Result{Error: "empty task queue"}
	}
	return Result{Tasks: copyQueue(queue)}
}

func IDs(result Result) []string {
	ids := make([]string, 0, len(result.Tasks))
	for _, task := range result.Tasks {
		ids = append(ids, task.ID)
	}
	return ids
}

func Payloads(result Result) []string {
	values := make([]string, 0, len(result.Tasks))
	for _, task := range result.Tasks {
		values = append(values, task.Payload)
	}
	return values
}

func Contains(result Result, id string) bool {
	for _, task := range result.Tasks {
		if task.ID == id {
			return true
		}
	}
	return false
}
