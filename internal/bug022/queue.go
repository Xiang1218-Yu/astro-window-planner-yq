package bug022

func Process(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid task list"}
	}
	queued := enqueue(input.Tasks)
	return complete(queued)
}

func enqueue(tasks []Task) []*Task {
	queue := make([]*Task, 0, len(tasks))
	var item Task
	for _, task := range tasks {
		item = clone(task)
		queue = append(queue, &item)
	}
	return queue
}

func copyQueue(queue []*Task) []Task {
	result := make([]Task, 0, len(queue))
	for _, task := range queue {
		result = append(result, clone(*task))
	}
	return result
}

func QueueSize(input Input) int {
	return len(input.Tasks)
}
