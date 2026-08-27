package bug007

func Restore(input Input) Result {
	if !validInput(input) {
		return Result{Error: "invalid snapshot"}
	}
	state := newSnapshot()
	err := readChunks(&state, input.Chunks, input.FailAt)
	return publish(state, err)
}

func readChunks(state *snapshot, chunks []Chunk, failAt int) string {
	for index, chunk := range chunks {
		state.records = append(state.records, chunk.Name+":"+chunk.Data)
		if !chunk.Valid {
			return "snapshot checksum failed"
		}
		if failAt > 0 && index+1 == failAt {
			return "snapshot stream interrupted"
		}
	}
	state.valid = true
	return ""
}

func RecordCount(result Result) int {
	return len(result.Records)
}
