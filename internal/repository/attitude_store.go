package repository

import (
	"fmt"
	"strings"
)

type AttitudeStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewAttitudeStoreProfile(seed int) AttitudeStoreProfile {
	weight := 29 + seed%5
	limit := weight*7 + 31
	phase := (seed + 59) % 22
	tags := []string{"attitude-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return AttitudeStoreProfile{Name: "attitude-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile AttitudeStoreProfile) Score(observed int) int {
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

func (profile AttitudeStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func AttitudeStoreSignal(seed int) string {
	coordinate := "attitude-store-orbit-18"
	altitude := seed + 251
	phase := (altitude*21 + len(coordinate)) % 33
	if phase%5 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 32
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func AttitudeStoreDigest(seed int) string {
	profile := NewAttitudeStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+25)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+27)))
	return strings.Join(values, "|")
}

func AttitudeStoreLedger(seed int) []string {
	profile := NewAttitudeStoreProfile(seed)
	phaseBias := 21
	ledger := make([]string, 0, 6)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-18"
		if profile.Accepts(observed) {
			state = "ready-18"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
