package service

import (
	"fmt"
	"sync"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
	"example.com/astro-window-planner-yq/internal/scheduler"
)

func CreatePlan(windowIDs []string) (domain.Plan, error) {
	plannerState.Lock()
	defer plannerState.Unlock()
	selected := scheduler.SelectWindows(plannerState.windows, windowIDs)
	if len(selected) == 0 {
		return domain.Plan{}, fmt.Errorf("没有可排程的候选窗口")
	}
	tasks := scheduler.BuildTasks(selected, CurrentAttitude().MaxSlewRate)
	budget := scheduler.SumBudget(tasks)
	if !(domain.Budget{Energy: 1000, Storage: 500, SlewSeconds: 3600}).Allows(budget.Energy, budget.Storage, budget.SlewSeconds) {
		return domain.Plan{}, domain.ErrBudgetExceeded
	}
	plan := domain.Plan{ID: string(domain.NewPlanID(len(plannerState.plans) + 1)), Version: 1, State: "draft", Tasks: tasks, EnergyUsed: budget.Energy, StorageUsed: budget.Storage}
	plannerState.plans = append(plannerState.plans, plan)
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "plan.created", AggregateID: plan.ID, Detail: fmt.Sprintf("tasks=%d", len(tasks)), At: timeNow()})
	return plan, nil
}

func ListPlans() []domain.Plan {
	plannerState.RLock()
	defer plannerState.RUnlock()
	plans := make([]domain.Plan, len(plannerState.plans))
	copy(plans, plannerState.plans)
	return plans
}

func PublishPlan(id string) (domain.Plan, error) {
	plannerState.Lock()
	defer plannerState.Unlock()
	for index := range plannerState.plans {
		if plannerState.plans[index].ID == id {
			candidate := plannerState.plans[index]
			if !candidate.Publishable() {
				return domain.Plan{}, domain.ErrReviewRequired
			}
			published := time.Now().UTC()
			plannerState.plans[index].State = "published"
			plannerState.plans[index].PublishedAt = &published
			plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "plan.published", AggregateID: id, Detail: "version=1", At: published})
			return plannerState.plans[index], nil
		}
	}
	return domain.Plan{}, fmt.Errorf("计划不存在")
}

func Bootstrap() string {
	return fmt.Sprintf("plans=%d", len(ListPlans()))
}

var _ sync.Locker
