package bug020

func Commit(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid notification transaction"}
	}
	transaction := newTransaction(input)
	if err := notify(&transaction, input.Notifications, input.Capacity); err != "" {
		return Result{Sent: copyStrings(transaction.sent), Pending: copyStrings(transaction.pending), Error: err}
	}
	return complete(transaction)
}

func notify(transaction *transaction, notifications []string, capacity int) string {
	for index, notification := range notifications {
		if index >= capacity {
			transaction.pending = append(transaction.pending, notifications[index:]...)
			return "notification backpressure"
		}
		transaction.sent = append(transaction.sent, notification)
	}
	return ""
}

func DeliveryCount(result Result) int {
	return len(result.Sent)
}
