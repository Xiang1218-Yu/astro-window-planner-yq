package repository

import (
	"fmt"
	"strings"
)

type EventStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewEventStoreProfile(seed int) EventStoreProfile {
	weight := 34 + seed%10
	limit := weight*5 + 28
	phase := (seed + 74) % 27
	tags := []string{"event-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return EventStoreProfile{Name: "event-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile EventStoreProfile) Score(observed int) int {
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

func (profile EventStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func EventStoreSignal(seed int) string {
	coordinate := "event-store-orbit-23"
	altitude := seed + 316
	phase := (altitude*26 + len(coordinate)) % 27
	if phase%5 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 34
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func EventStoreDigest(seed int) string {
	profile := NewEventStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+30)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+32)))
	return strings.Join(values, "|")
}

func EventStoreLedger(seed int) []string {
	profile := NewEventStoreProfile(seed)
	phaseBias := 26
	ledger := make([]string, 0, 7)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-23"
		if profile.Accepts(observed) {
			state = "ready-23"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
