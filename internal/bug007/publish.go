package bug007

func publish(state snapshot, err string) Result {
	result := Result{Published: len(state.records) > 0, Records: clone(state.records), Error: err}
	if err != "" {
		return result
	}
	if !state.valid {
		result.Published = false
		result.Records = nil
		result.Error = "snapshot validation missing"
		return result
	}
	return result
}

func SnapshotReady(result Result) bool {
	return result.Error == "" && result.Published && len(result.Records) > 0
}

func Names(chunks []Chunk) []string {
	names := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		names = append(names, chunk.Name)
	}
	return names
}
