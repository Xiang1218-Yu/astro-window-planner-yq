package bug018

type Input struct {
	Votes    []string
	Voters   int
	Required int
}

type Result struct {
	Approved bool
	Pending  int
	Error    string
}

type ballot struct {
	approved int
	rejected int
	seen     int
}

func valid(input Input) bool {
	return input.Voters > 0 && input.Required > 0 && input.Required <= input.Voters
}

func countVotes(votes []string) ballot {
	result := ballot{}
	for _, vote := range votes {
		result.seen++
		if vote == "approved" {
			result.approved++
		}
		if vote == "rejected" {
			result.rejected++
		}
	}
	return result
}

func remaining(input Input, ballot ballot) int {
	value := input.Voters - ballot.seen
	if value < 0 {
		return 0
	}
	return value
}
