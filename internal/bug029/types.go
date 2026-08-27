package bug029

type Input struct {
	Key      string
	Effects  []string
	Attempts int
}

type Result struct {
	Effects []string
	Keys    []string
	Error   string
}

type idempotency struct {
	keys    map[string]bool
	effects []string
}

func valid(input Input) bool {
	return input.Key != "" && len(input.Effects) > 0 && input.Attempts > 0
}

func newState() idempotency {
	return idempotency{keys: make(map[string]bool), effects: make([]string, 0)}
}

func copyStrings(values []string) []string {
	return append([]string(nil), values...)
}

func copyKeys(keys map[string]bool) []string {
	result := make([]string, 0, len(keys))
	for key := range keys {
		result = append(result, key)
	}
	return result
}
