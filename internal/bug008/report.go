package bug008

func finalize(scores []Score) Result {
	if len(scores) == 0 {
		return Result{Error: "calibration produced no scores"}
	}
	copyScores := append([]Score(nil), scores...)
	return Result{Scores: copyScores}
}

func ScoreFor(result Result, name string) (int, bool) {
	for _, score := range result.Scores {
		if score.Batch == name {
			return score.Value, true
		}
	}
	return 0, false
}

func Names(input Input) []string {
	names := make([]string, 0, len(input.Batches))
	for _, batch := range input.Batches {
		names = append(names, batch.Name)
	}
	return names
}
