package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug018"
)

func TestBug18ReviewQuorumCompletesAtRequiredVotes(t *testing.T) {
	result := WaitForReviewQuorum(bug018.Input{Votes: []string{"approved", "approved"}, Voters: 5, Required: 2})
	if result.Error != "" || !result.Approved || result.Pending != 3 {
		t.Fatalf("review coordinator waited past quorum: %+v", result)
	}
}

func TestBug18ReviewQuorumHappyPath(t *testing.T) {
	result := WaitForReviewQuorum(bug018.Input{Votes: []string{"approved"}, Voters: 1, Required: 1})
	if result.Error != "" || !result.Approved || result.Pending != 0 {
		t.Fatalf("single reviewer quorum did not complete: %+v", result)
	}
}
