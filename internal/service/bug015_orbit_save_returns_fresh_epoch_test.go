package service

import (
	"testing"
	"time"
)

func TestBug015OrbitSaveReturnsFreshEpoch(t *testing.T) {
	before := CurrentOrbit()
	time.Sleep(2 * time.Millisecond)
	after := SaveOrbit(7100, 98.2, 0.08, 80)
	if !after.Epoch.After(before.Epoch) {
		t.Fatalf("new orbit epoch = %v, previous = %v", after.Epoch, before.Epoch)
	}
}

func TestBug015OrbitSavePreservesNormalFields(t *testing.T) {
	result := SaveOrbit(7050, 51.6, 0.06, 70)
	if result.Samples != 70 || result.Inclination != 51.6 || result.MeanMotion != 0.06 {
		t.Fatalf("saved orbit = %+v", result)
	}
}
