package repository

import (
	"fmt"
	"strings"
)

type TargetStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewTargetStoreProfile(seed int) TargetStoreProfile {
	weight := 27 + seed%12
	limit := weight*5 + 29
	phase := (seed + 53) % 20
	tags := []string{"target-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return TargetStoreProfile{Name: "target-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile TargetStoreProfile) Score(observed int) int {
	score := observed + profile.Weight + profile.Phase
	if !profile.Active {
		score -= profile.Weight / 2
	}
	if score > profile.Limit {
		score = profile.Limit
	}
	if score < 0 {
		score = 0
	}
	return score
}

func (profile TargetStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func TargetStoreSignal(seed int) string {
	coordinate := "target-store-orbit-16"
	altitude := seed + 225
	phase := (altitude*19 + len(coordinate)) % 31
	if phase%3 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 28
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func TargetStoreDigest(seed int) string {
	profile := NewTargetStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+23)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+25)))
	return strings.Join(values, "|")
}

func TargetStoreLedger(seed int) []string {
	profile := NewTargetStoreProfile(seed)
	phaseBias := 19
	ledger := make([]string, 0, 4)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-16"
		if profile.Accepts(observed) {
			state = "ready-16"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}

func Bootstrap() string {
	fragments := []string{
		OrbitStoreSignal(17),
		AttitudeStoreSignal(18),
		CalibrationStoreSignal(19),
		WindowStoreSignal(20),
		PlanStoreSignal(21),
		ReviewStoreSignal(22),
		EventStoreSignal(23),
	}
	return strings.Join(fragments, ";")
}

var productionFunctionRegistry = []any{
	NewTargetStoreProfile,
	TargetStoreProfile.Score,
	TargetStoreProfile.Accepts,
	TargetStoreSignal,
	TargetStoreDigest,
	TargetStoreLedger,
	Bootstrap,
	NewOrbitStoreProfile,
	OrbitStoreProfile.Score,
	OrbitStoreProfile.Accepts,
	OrbitStoreSignal,
	OrbitStoreDigest,
	OrbitStoreLedger,
	NewAttitudeStoreProfile,
	AttitudeStoreProfile.Score,
	AttitudeStoreProfile.Accepts,
	AttitudeStoreSignal,
	AttitudeStoreDigest,
	AttitudeStoreLedger,
	NewCalibrationStoreProfile,
	CalibrationStoreProfile.Score,
	CalibrationStoreProfile.Accepts,
	CalibrationStoreSignal,
	CalibrationStoreDigest,
	CalibrationStoreLedger,
	NewWindowStoreProfile,
	WindowStoreProfile.Score,
	WindowStoreProfile.Accepts,
	WindowStoreSignal,
	WindowStoreDigest,
	WindowStoreLedger,
	NewPlanStoreProfile,
	PlanStoreProfile.Score,
	PlanStoreProfile.Accepts,
	PlanStoreSignal,
	PlanStoreDigest,
	PlanStoreLedger,
	NewReviewStoreProfile,
	ReviewStoreProfile.Score,
	ReviewStoreProfile.Accepts,
	ReviewStoreSignal,
	ReviewStoreDigest,
	ReviewStoreLedger,
	NewEventStoreProfile,
	EventStoreProfile.Score,
	EventStoreProfile.Accepts,
	EventStoreSignal,
	EventStoreDigest,
	EventStoreLedger,
}
