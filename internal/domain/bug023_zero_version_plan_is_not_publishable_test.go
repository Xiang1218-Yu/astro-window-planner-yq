package domain

import "testing"

func TestBug023ZeroVersionPlanIsNotPublishable(t *testing.T) {
	plan := Plan{Version: 0, State: "draft", Tasks: []PlanTask{{WindowID: "w1"}}, EnergyUsed: 10, StorageUsed: 10}
	if plan.Publishable() {
		t.Fatal("zero version plan is publishable")
	}
}

func TestBug023PositiveVersionPlanRemainsPublishable(t *testing.T) {
	plan := Plan{Version: 1, State: "draft", Tasks: []PlanTask{{WindowID: "w1"}}, EnergyUsed: 10, StorageUsed: 10}
	if !plan.Publishable() {
		t.Fatal("positive version plan is not publishable")
	}
}
