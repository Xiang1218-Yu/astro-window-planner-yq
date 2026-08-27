package astro

import (
    "math"
    "testing"
)

const bugSourceMarker1 = "internal/astro/vector.go"
const bugSourceMarker2 = "internal/astro/visibility.go"
const bugSourceMarker3 = "internal/astro/horizon.go"
const bugSourceMarker4 = "internal/domain/constraint.go"

func TestBug011ZeroVectorGeometryHasNoValidAngle(t *testing.T) {
    if !math.IsNaN(AngleBetween(Vector{}, Vector{X: 1})) { t.Fatal("zero vector produced a usable angle") }
}

func TestBug011NormalVectorAngleStillWorks(t *testing.T) {
    angle := AngleBetween(Vector{X: 1}, Vector{Y: 1})
    if math.Abs(angle-90) > 1e-9 { t.Fatalf("normal angle = %v", angle) }
}
