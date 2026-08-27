package bug020

type Input struct {
	State         string
	Notifications []string
	Capacity      int
}

type Result struct {
	Committed bool
	Sent      []string
	Pending   []string
	Error     string
}

type transaction struct {
	state   string
	sent    []string
	pending []string
}

func valid(input Input) bool {
	return input.State != "" && input.Capacity >= 0
}

func newTransaction(input Input) transaction {
	return transaction{state: input.State, sent: make([]string, 0), pending: make([]string, 0)}
}

func copyStrings(values []string) []string {
	return append([]string(nil), values...)
}
