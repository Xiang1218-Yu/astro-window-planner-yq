package bug008

func Calibrate(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid calibration batches"}
	}
	accumulator := 0
	scores := make([]Score, 0, len(input.Batches))
	for _, batch := range input.Batches {
		for _, sample := range batch.Samples {
			accumulator += sample
		}
		scores = append(scores, Score{Batch: batch.Name, Value: average(accumulator, len(batch.Samples))})
	}
	return finalize(scores)
}

func addSamples(total int, samples []int) int {
	for _, sample := range samples {
		total += sample
	}
	return total
}

func SamplesTotal(samples []int) int {
	return addSamples(0, samples)
}
