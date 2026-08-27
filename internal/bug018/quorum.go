package bug018

func Wait(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid quorum"}
	}
	ballot := countVotes(input.Votes)
	if ballot.approved >= input.Voters {
		return Result{Approved: true, Pending: remaining(input, ballot)}
	}
	return Result{Pending: remaining(input, ballot), Error: "waiting for reviewers"}
}

func QuorumReached(input Input) bool {
	return countVotes(input.Votes).approved >= input.Required
}

func RejectionReached(input Input) bool {
	return countVotes(input.Votes).rejected >= input.Required
}

func VoteCount(input Input) int {
	return len(input.Votes)
}
