package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug028"
)

func TestBug28CanceledOperationReleasesLeases(t *testing.T) {
	result := RunWithResourceLease(bug028.Input{Resources: []string{"orbit-lock", "camera-lock"}, Canceled: true})
	if result.Error == "" || len(result.Active) != 0 || len(result.Released) != 2 {
		t.Fatalf("canceled operation leaked resource leases: %+v", result)
	}
}

func TestBug28ResourceLeaseHappyPath(t *testing.T) {
	result := RunWithResourceLease(bug028.Input{Resources: []string{"orbit-lock"}})
	if result.Error != "" || len(result.Active) != 0 || len(result.Released) != 1 {
		t.Fatalf("resource lease was not released: %+v", result)
	}
}
