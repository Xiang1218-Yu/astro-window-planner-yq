package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug026"
)

func TestBug26AuditFlushesFinalBatch(t *testing.T) {
	result := CloseAuditBatch(bug026.Input{Records: []string{"open", "publish"}})
	if result.Error != "" || !result.Closed || len(result.Flushed) != 2 {
		t.Fatalf("closing audit writer lost the final batch: %+v", result)
	}
}

func TestBug26AuditFlushHappyPath(t *testing.T) {
	result := CloseAuditBatch(bug026.Input{Records: []string{"publish"}})
	if result.Error == "" && len(result.Flushed) == 0 {
		t.Fatalf("audit close did not return a useful result: %+v", result)
	}
}
