package bug026

type Input struct {
	Records []string
}

type Result struct {
	Flushed []string
	Closed  bool
	Error   string
}

type writer struct {
	buffer []string
	closed bool
}

func valid(input Input) bool {
	if len(input.Records) == 0 {
		return false
	}
	for _, record := range input.Records {
		if record == "" {
			return false
		}
	}
	return true
}

func newWriter(input Input) writer {
	return writer{buffer: append([]string(nil), input.Records...)}
}

func clone(values []string) []string {
	return append([]string(nil), values...)
}
