package persistence

import (
	"strings"
	"testing"

	"example.com/astro-window-planner-yq/internal/domain"
)

func TestBug010EventDetailSurvivesSnapshot(t *testing.T) {
	original := domain.Event{ID: "e1", Kind: "plan.published", AggregateID: "plan-7", Detail: "version=3 reviewer=alice"}
	data, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	var restored domain.Event
	if err := Decode(data, &restored); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(restored.TraceLabel(), original.Detail) {
		t.Fatalf("restored trace label = %q, want detail %q", restored.TraceLabel(), original.Detail)
	}
	if !strings.Contains(original.TraceLabel(), "plan.published:plan-7") {
		t.Fatalf("trace label = %q", original.TraceLabel())
	}
}

func TestBug010EmptyEventDetailRemainsEmpty(t *testing.T) {
	data, err := Encode(domain.Event{Kind: "health", AggregateID: "service"})
	if err != nil {
		t.Fatal(err)
	}
	var restored domain.Event
	if err := Decode(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Detail != "" {
		t.Fatalf("empty detail = %q", restored.Detail)
	}
}
