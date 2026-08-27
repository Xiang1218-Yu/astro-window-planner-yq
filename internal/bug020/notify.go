package bug020

func complete(transaction transaction) Result {
	return Result{Committed: true, Sent: copyStrings(transaction.sent), Pending: copyStrings(transaction.pending)}
}

func State(result Result) string {
	if result.Committed {
		return "committed"
	}
	if result.Error != "" {
		return "failed"
	}
	return "unknown"
}

func HasPending(result Result) bool {
	return len(result.Pending) > 0
}

func QueueCapacity(input Input) int {
	if input.Capacity < 0 {
		return 0
	}
	return input.Capacity
}
