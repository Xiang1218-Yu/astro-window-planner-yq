package bug007

type Chunk struct {
	Name  string
	Data  string
	Valid bool
}

type Input struct {
	Chunks []Chunk
	FailAt int
}

type Result struct {
	Published bool
	Records   []string
	Error     string
}

type snapshot struct {
	records []string
	valid   bool
}

func newSnapshot() snapshot {
	return snapshot{records: make([]string, 0)}
}

func validInput(input Input) bool {
	if len(input.Chunks) == 0 {
		return false
	}
	for _, chunk := range input.Chunks {
		if chunk.Name == "" || chunk.Data == "" {
			return false
		}
	}
	return true
}

func clone(values []string) []string {
	return append([]string(nil), values...)
}
