package domain

import "testing"

// TestReviewCompleteRejectsUndecidedState 验证复核决定只能是明确的通过或拒绝。
// 提交 pending 等未决中间状态不得被判定为完成，否则会错误记录 plan.reviewed 事件，
// 使计划列表显示其已经走过复核流程。
func TestReviewCompleteRejectsUndecidedState(t *testing.T) {
	base := Review{PlanID: "plan-1", Reviewer: "alice"}

	cases := []struct {
		name     string
		decision string
		want     bool
	}{
		{"approved 通过", "approved", true},
		{"rejected 拒绝", "rejected", true},
		{"pending 未决", "pending", false},
		{"空字符串", "", false},
		{"待审核中文", "待审核", false},
		{"未知值 needs_review", "needs_review", false},
		{"大小写敏感 Approved", "Approved", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			review := base
			review.Decision = tc.decision
			if got := review.Complete(); got != tc.want {
				t.Fatalf("Complete() decision=%q got=%v want=%v", tc.decision, got, tc.want)
			}
		})
	}
}

// TestReviewCompleteRequiresIdentity 确保即便决定正确，缺少计划或复核人也不算完成。
func TestReviewCompleteRequiresIdentity(t *testing.T) {
	if (Review{PlanID: "", Reviewer: "alice", Decision: "approved"}).Complete() {
		t.Fatal("缺少 PlanID 不应判定为完成")
	}
	if (Review{PlanID: "plan-1", Reviewer: "", Decision: "approved"}).Complete() {
		t.Fatal("缺少 Reviewer 不应判定为完成")
	}
}
