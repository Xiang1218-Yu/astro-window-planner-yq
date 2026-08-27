package bug022

type Task struct {
	ID      string
	Payload string
}

type Input struct {
	Tasks []Task
}

type Result struct {
	Tasks []Task
	Error string
}

func valid(input Input) bool {
	if len(input.Tasks) == 0 {
		return false
	}
	for _, task := range input.Tasks {
		if task.ID == "" || task.Payload == "" {
			return false
		}
	}
	return true
}

func clone(task Task) Task {
	return Task{ID: task.ID, Payload: task.Payload}
}

func cloneTasks(tasks []Task) []Task {
	result := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		result = append(result, clone(task))
	}
	return result
}
