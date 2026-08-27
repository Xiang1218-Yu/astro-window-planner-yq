package service

import (
	"testing"

	"example.com/astro-window-planner-yq/internal/bug020"
)

func TestBug20NotificationBackpressureDoesNotAbortCommit(t *testing.T) {
	result := CommitWithNotifications(bug020.Input{State: "published", Notifications: []string{"a", "b"}, Capacity: 1})
	if !result.Committed || result.Error != "" || len(result.Pending) != 1 {
		t.Fatalf("state commit depended on notification capacity: %+v", result)
	}
}

func TestBug20NotificationCommitHappyPath(t *testing.T) {
	result := CommitWithNotifications(bug020.Input{State: "published", Notifications: []string{"a"}, Capacity: 1})
	if !result.Committed || result.Error != "" || len(result.Sent) != 1 {
		t.Fatalf("notification transaction did not commit: %+v", result)
	}
}
