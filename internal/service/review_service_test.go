package service

import (
	"testing"
)

// TestReviewPlanRejectsUndecidedState 确认复核页面提交未决中间状态（pending）时
// 不会记录 plan.reviewed 事件，计划列表也就不会显示其已经走过复核流程。
// 复核决定只能是明确的 approved 或 rejected。
func TestReviewPlanRejectsUndecidedState(t *testing.T) {
	before := len(plannerState.events)

	if _, err := ReviewPlan("plan-1", "alice", "pending", "尚未决定"); err == nil {
		t.Fatal("pending 决定应被拒绝，错误返回，但 ReviewPlan 未报错")
	}

	plannerState.RLock()
	after := len(plannerState.events)
	plannerState.RUnlock()

	if after != before {
		t.Fatalf("pending 决定不应记录复核事件，事件数 before=%d after=%d", before, after)
	}
	for _, event := range plannerState.events[before:after] {
		if event.Kind == "plan.reviewed" {
			t.Fatalf("pending 决定不应产生 plan.reviewed 事件，得到 %+v", event)
		}
	}
}

// TestReviewPlanAcceptsExplicitDecisions 验证明确的通过或拒绝会被记录为复核事件。
func TestReviewPlanAcceptsExplicitDecisions(t *testing.T) {
	cases := []struct {
		decision string
	}{
		{"approved"},
		{"rejected"},
	}
	for _, tc := range cases {
		t.Run(tc.decision, func(t *testing.T) {
			before := len(plannerState.events)
			review, err := ReviewPlan("plan-1", "alice", tc.decision, "明确决定")
			if err != nil {
				t.Fatalf("明确决定 %q 应被接受，却报错: %v", tc.decision, err)
			}
			if review.Decision != tc.decision {
				t.Fatalf("返回的复核决定 = %q, want %q", review.Decision, tc.decision)
			}
			plannerState.RLock()
			events := plannerState.events
			plannerState.RUnlock()
			gotEvent := false
			for _, event := range events[before:] {
				if event.Kind == "plan.reviewed" && event.AggregateID == "plan-1" && event.Detail == tc.decision {
					gotEvent = true
					break
				}
			}
			if !gotEvent {
				t.Fatalf("明确决定 %q 应记录 plan.reviewed 事件，但未找到", tc.decision)
			}
		})
	}
}

// TestReviewPlanRejectsEmptyAndUnknown 确保空值、未知值及未决状态均被拒绝。
func TestReviewPlanRejectsEmptyAndUnknown(t *testing.T) {
	for _, decision := range []string{"", "   ", "pending", "needs_review", "待审核", "Approved"} {
		t.Run(decision, func(t *testing.T) {
			before := len(plannerState.events)
			if _, err := ReviewPlan("plan-1", "alice", decision, "理由"); err == nil {
				t.Fatalf("决定 %q 应被拒绝，但 ReviewPlan 未报错", decision)
			}
			plannerState.RLock()
			after := len(plannerState.events)
			plannerState.RUnlock()
			if after != before {
				t.Fatalf("决定 %q 不应产生事件，before=%d after=%d", decision, before, after)
			}
		})
	}
}
