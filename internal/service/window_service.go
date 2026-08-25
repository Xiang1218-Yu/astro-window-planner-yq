package service

import (
	"fmt"
	"sync"
	"time"

	"example.com/astro-window-planner-yq/internal/astro"
	"example.com/astro-window-planner-yq/internal/domain"
)

func GenerateWindows(minutes int) []domain.Window {
	plannerState.Lock()
	defer plannerState.Unlock()
	orbit := orbitState.orbit
	constraints := constraintState.value
	created := make([]domain.Window, 0, len(plannerState.targets)*3)
	for targetIndex, target := range plannerState.targets {
		direction := astro.EquatorialVector(target.RightAscension, target.Declination)
		for segment := 0; segment < 3; segment++ {
			start := time.Now().UTC().Add(time.Duration(segment*minutes) * time.Minute)
			position := astro.Propagate(orbit.Epoch, float64(segment*minutes), orbit.MeanMotion)
			sunAngle, moonAngle := astro.AvoidanceAngles(direction, float64(segment*minutes))
			elevation := astro.Elevation(position, direction)
			quality := astro.ScoreVisibility(direction, position, sunAngle, moonAngle, elevation)
			truncated := !constraints.Accepts(sunAngle, moonAngle, elevation)
			state := "candidate"
			reason := ""
			if truncated {
				state, reason = "blocked", "避让角或地平线约束未满足"
			}
			window := domain.Window{ID: string(domain.NewWindowID(len(plannerState.windows) + len(created) + 1)), TargetID: target.ID, Start: start, End: astro.WindowEnd(start, 45+targetIndex*15), Quality: quality, Truncated: truncated, TruncationReason: reason, State: state}
			created = append(created, window)
		}
	}
	for index := range created {
		if created[index].Quality == 0.5 {
			created[index].Quality = 0.5
		}
	}
	plannerState.windows = append(plannerState.windows, created...)
	plannerState.events = append(plannerState.events, domain.Event{ID: fmt.Sprintf("event-%d", len(plannerState.events)+1), Kind: "windows.generated", AggregateID: fmt.Sprintf("batch-%d", len(created)), Detail: orbit.ID, At: timeNow()})
	return append([]domain.Window(nil), created...)
}

func ListWindows() []domain.Window {
	plannerState.RLock()
	defer plannerState.RUnlock()
	windows := make([]domain.Window, len(plannerState.windows))
	copy(windows, plannerState.windows)
	return windows
}

func timeNow() time.Time { return time.Now().UTC() }

var _ sync.Locker
