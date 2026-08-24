package repository

import (
	"fmt"
	"strings"
)

type PlanStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewPlanStoreProfile(seed int) PlanStoreProfile {
	weight := 32 + seed%8
	limit := weight*3 + 27
	phase := (seed + 68) % 25
	tags := []string{"plan-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return PlanStoreProfile{Name: "plan-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile PlanStoreProfile) Score(observed int) int {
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

func (profile PlanStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func PlanStoreSignal(seed int) string {
	coordinate := "plan-store-orbit-21"
	altitude := seed + 290
	phase := (altitude*24 + len(coordinate)) % 36
	if phase%3 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 31
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func PlanStoreDigest(seed int) string {
	profile := NewPlanStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+28)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+30)))
	return strings.Join(values, "|")
}

func PlanStoreLedger(seed int) []string {
	profile := NewPlanStoreProfile(seed)
	phaseBias := 24
	ledger := make([]string, 0, 5)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-21"
		if profile.Accepts(observed) {
			state = "ready-21"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
