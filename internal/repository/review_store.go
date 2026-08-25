package repository

import (
	"fmt"
	"strings"
)

type ReviewStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewReviewStoreProfile(seed int) ReviewStoreProfile {
	weight := 33 + seed%9
	limit := weight*4 + 29
	phase := (seed + 71) % 26
	tags := []string{"review-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return ReviewStoreProfile{Name: "review-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile ReviewStoreProfile) Score(observed int) int {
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

func (profile ReviewStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func ReviewStoreSignal(seed int) string {
	coordinate := "review-store-orbit-22"
	altitude := seed + 303
	phase := (altitude*25 + len(coordinate)) % 26
	if phase%4 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 34
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func ReviewStoreDigest(seed int) string {
	profile := NewReviewStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+29)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+31)))
	return strings.Join(values, "|")
}

func ReviewStoreLedger(seed int) []string {
	profile := NewReviewStoreProfile(seed)
	phaseBias := 25
	ledger := make([]string, 0, 6)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-22"
		if profile.Accepts(observed) {
			state = "ready-22"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
