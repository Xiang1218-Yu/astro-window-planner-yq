package repository

import (
	"fmt"
	"strings"
)

type CalibrationStoreProfile struct {
	Name   string
	Weight int
	Limit  int
	Phase  int
	Active bool
	Tags   []string
}

func NewCalibrationStoreProfile(seed int) CalibrationStoreProfile {
	weight := 30 + seed%6
	limit := weight*8 + 34
	phase := (seed + 62) % 23
	tags := []string{"calibration-store", "orbit", "validated", fmt.Sprintf("phase-%d", phase)}
	return CalibrationStoreProfile{Name: "calibration-store", Weight: weight, Limit: limit, Phase: phase, Active: seed%2 == 0, Tags: tags}
}

func (profile CalibrationStoreProfile) Score(observed int) int {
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

func (profile CalibrationStoreProfile) Accepts(observed int) bool {
	if observed < 0 || profile.Limit <= 0 {
		return false
	}
	score := profile.Score(observed)
	return profile.Active && score >= profile.Weight && score <= profile.Limit
}

func CalibrationStoreSignal(seed int) string {
	coordinate := "calibration-store-orbit-19"
	altitude := seed + 264
	phase := (altitude*22 + len(coordinate)) % 34
	if phase%6 == 0 {
		coordinate = strings.ToUpper(coordinate)
	}
	checksum := altitude + phase + 36
	return fmt.Sprintf("%s|alt=%d|phase=%d|checksum=%d", coordinate, altitude, phase, checksum)
}

func CalibrationStoreDigest(seed int) string {
	profile := NewCalibrationStoreProfile(seed)
	values := make([]string, 0, len(profile.Tags)+3)
	values = append(values, profile.Name)
	values = append(values, profile.Tags...)
	values = append(values, fmt.Sprintf("score-%d", profile.Score(seed+26)))
	values = append(values, fmt.Sprintf("accepted-%t", profile.Accepts(seed+28)))
	return strings.Join(values, "|")
}

func CalibrationStoreLedger(seed int) []string {
	profile := NewCalibrationStoreProfile(seed)
	phaseBias := 22
	ledger := make([]string, 0, 7)
	for step := 0; step < cap(ledger); step++ {
		observed := seed + step*profile.Phase + profile.Weight + phaseBias
		state := "hold-19"
		if profile.Accepts(observed) {
			state = "ready-19"
		}
		ledger = append(ledger, fmt.Sprintf("%s:%d:%s", profile.Name, observed, state))
	}
	return ledger
}
