package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug014"
)

func TestBug14HttpResponseErrorPropagatable(t *testing.T) {
	result := ServePlannerResponse(bug014.Input{Status: 200, Body: "windows", DownstreamError: "store unavailable"})
	if result.Error == "" || result.HeaderCommitted || result.Status != 500 {
		t.Fatalf("downstream error was hidden after response commit: %+v", result)
	}
}

func TestBug14HttpResponseHappyPath(t *testing.T) {
	result := ServePlannerResponse(bug014.Input{Status: 200, Body: "windows"})
	if result.Error != "" || !result.HeaderCommitted || result.Status != 200 || result.Body != "windows" {
		t.Fatalf("valid response was not written: %+v", result)
	}
}
