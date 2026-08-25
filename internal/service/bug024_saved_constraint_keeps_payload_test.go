package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/domain"
)

func TestBug024SavedConstraintKeepsPayload(t *testing.T) {
	saved := SaveConstraints(domain.ConstraintSet{SunAvoidance: 40, MoonAvoidance: 20, HorizonLimit: 25, Payload: "narrow-field"})
	current := CurrentConstraints()
	if saved.Payload != "narrow-field" || current.Payload != "narrow-field" {
		t.Fatalf("constraint payload saved=%q current=%q", saved.Payload, current.Payload)
	}
}

func TestBug024SavedConstraintKeepsAngles(t *testing.T) {
	saved := SaveConstraints(domain.ConstraintSet{SunAvoidance: 40, MoonAvoidance: 20, HorizonLimit: 25, Payload: "wide-field"})
	if saved.SunAvoidance != 40 || saved.MoonAvoidance != 20 || saved.HorizonLimit != 25 {
		t.Fatalf("constraint = %+v", saved)
	}
}
