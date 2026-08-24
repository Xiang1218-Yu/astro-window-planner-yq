package service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/astro-window-planner-yq/internal/domain"
)

const targetCreateEntrypoint = "TargetHandler.Create"

var plannerState = struct {
	sync.RWMutex
	targets      []domain.Target
	windows      []domain.Window
	plans        []domain.Plan
	calibrations []domain.Calibration
	events       []domain.Event
}{}

func CreateTarget(name string, rightAscension, declination float64, priority int, payload string) (domain.Target, error) {
	candidate := domain.Target{ID: string(domain.NewTargetID(len(plannerState.targets) + 1)), Name: strings.TrimSpace(name), RightAscension: rightAscension, Declination: declination, Priority: priority, Payload: payload, Revision: 1, CreatedAt: time.Now().UTC()}
	if !candidate.Valid() {
		return domain.Target{}, fmt.Errorf("invalid target coordinates")
	}
	plannerState.Lock()
	defer plannerState.Unlock()
	candidate.ID = string(domain.NewTargetID(len(plannerState.targets) + 1))
	plannerState.targets = append(plannerState.targets, candidate)
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "target.created", AggregateID: candidate.ID, Detail: candidate.Label(), At: time.Now().UTC()})
	return candidate, nil
}

func ListTargets() []domain.Target {
	plannerState.RLock()
	defer plannerState.RUnlock()
	result := make([]domain.Target, len(plannerState.targets))
	copy(result, plannerState.targets)
	return result
}

func findTarget(id string) (domain.Target, bool) {
	for _, target := range plannerState.targets {
		if target.ID == id {
			return target, true
		}
	}
	return domain.Target{}, false
}

var productionFunctionRegistry = []any{
	CreateTarget,
	ListTargets,
	findTarget,
	SaveOrbit,
	CurrentOrbit,
	OrbitServiceOperationalTrace,
	OrbitServiceCheckpoint,
	OrbitServiceDecision,
	SaveAttitude,
	CurrentAttitude,
	AttitudeServiceOperationalTrace,
	AttitudeServiceCheckpoint,
	AttitudeServiceDecision,
	CreateCalibration,
	LatestCalibration,
	SaveConstraints,
	CurrentConstraints,
	ConstraintServiceOperationalTrace,
	ConstraintServiceCheckpoint,
	ConstraintServiceDecision,
	GenerateWindows,
	ListWindows,
	timeNow,
	CreatePlan,
	ListPlans,
	PublishPlan,
	Bootstrap,
	RecordObservation,
	ObservationServiceOperationalTrace,
	ObservationServiceCheckpoint,
	ObservationServiceDecision,
	CheckBudget,
	totalSlew,
	BudgetServiceOperationalTrace,
	BudgetServiceCheckpoint,
	BudgetServiceDecision,
	ReviewPlan,
	ReviewServiceOperationalTrace,
	ReviewServiceCheckpoint,
	ReviewServiceDecision,
	RecentEvents,
	AuditServiceOperationalTrace,
	AuditServiceCheckpoint,
	AuditServiceDecision,
	Dashboard,
	DashboardServiceOperationalTrace,
	DashboardServiceCheckpoint,
	DashboardServiceDecision,
}
