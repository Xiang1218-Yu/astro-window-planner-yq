package service

import "testing"

func TestBug016ReviewRejectsUnknownDecision(t *testing.T) {
	plannerState.Lock()
	plannerState.events = nil
	plannerState.Unlock()
	if _, err := ReviewPlan("plan-1", "alice", "pending", "等待补充材料"); err == nil {
		t.Fatal("unknown review decision was accepted")
	}
}

func TestBug016ReviewAcceptsKnownDecision(t *testing.T) {
	plannerState.Lock()
	plannerState.events = nil
	plannerState.Unlock()
	if _, err := ReviewPlan("plan-1", "alice", "approved", "通过"); err != nil {
		t.Fatalf("approved review failed: %v", err)
	}
}
