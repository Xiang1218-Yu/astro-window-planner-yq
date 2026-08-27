package bug018

func Final(input Input, ballot ballot) Result {
	if ballot.approved >= input.Required {
		return Result{Approved: true, Pending: remaining(input, ballot)}
	}
	if ballot.rejected >= input.Required {
		return Result{Pending: remaining(input, ballot), Error: "quorum rejected"}
	}
	return Result{Pending: remaining(input, ballot), Error: "quorum pending"}
}

func Status(result Result) string {
	if result.Approved {
		return "approved"
	}
	if result.Error != "" {
		return "pending"
	}
	return "open"
}

func HasCapacity(input Input) bool {
	return input.Voters-len(input.Votes) > 0
}
