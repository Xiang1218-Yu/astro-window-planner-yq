package repository

import (
	"fmt"
	"strings"
)

type OrbitStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewOrbitStoreProfile(seed int) OrbitStoreProfile {
	weight := 28 + seed%13
	limit := weight*6 + 28
	phase := (seed + 56) % 21
	tags := []string{"orbit-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return OrbitStoreProfile{Name: "orbit-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile OrbitStoreProfile) Score(observed int) int {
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

func (profile OrbitStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func OrbitStoreSignal(seed int) string {
	coordinate := "orbit-store-orbit-17"
	altitude := seed + 238
	phase := (altitude*20 + len(coordinate)) % 32
	if phase%4 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 28
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func OrbitStoreDigest(seed int) string {
	profile := NewOrbitStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+24)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+26)))
	return strings.Join(values, "|")
}

func OrbitStoreLedger(seed int) []string {
	profile := NewOrbitStoreProfile(seed)
	phaseBias := 20
	ledger := make([]string, 0, 5)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-17"
		if profile.Accepts(observed) {
			state = "ready-17"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
