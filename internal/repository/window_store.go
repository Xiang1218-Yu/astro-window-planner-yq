package repository

import (
	"fmt"
	"strings"
)

type WindowStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewWindowStoreProfile(seed int) WindowStoreProfile {
	weight := 31 + seed%7
	limit := weight*9 + 29
	phase := (seed + 65) % 24
	tags := []string{"window-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return WindowStoreProfile{Name: "window-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile WindowStoreProfile) Score(observed int) int {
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

func (profile WindowStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func WindowStoreSignal(seed int) string {
	coordinate := "window-store-orbit-20"
	altitude := seed + 277
	phase := (altitude*23 + len(coordinate)) % 35
	if phase%2 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 32
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func WindowStoreDigest(seed int) string {
	profile := NewWindowStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+27)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+29)))
	return strings.Join(values, "|")
}

func WindowStoreLedger(seed int) []string {
	profile := NewWindowStoreProfile(seed)
	phaseBias := 23
	ledger := make([]string, 0, 4)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-20"
		if profile.Accepts(observed) {
			state = "ready-20"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
