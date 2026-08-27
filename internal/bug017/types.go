package bug017

type Input struct {
	Event    string
	Attempts int
}

type Result struct {
	Events []string
	Error  string
}

type publisher struct {
	events []string
}

func valid(input Input) bool {
	return input.Event != "" && input.Attempts > 0
}

func newPublisher() publisher {
	return publisher{events: make([]string, 0)}
}

func copyEvents(events []string) []string {
	return append([]string(nil), events...)
}
