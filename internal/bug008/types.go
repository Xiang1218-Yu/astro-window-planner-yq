package bug008

type Batch struct {
	Name    string
	Samples []int
}

type Input struct {
	Batches []Batch
}

type Score struct {
	Batch string
	Value int
}

type Result struct {
	Scores []Score
	Error  string
}

func valid(input Input) bool {
	if len(input.Batches) == 0 {
		return false
	}
	for _, batch := range input.Batches {
		if batch.Name == "" || len(batch.Samples) == 0 {
			return false
		}
		for _, sample := range batch.Samples {
			if sample < 0 {
				return false
			}
		}
	}
	return true
}

func average(total, count int) int {
	if count == 0 {
		return 0
	}
	return total / count
}
