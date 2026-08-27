package domain

import (
    "testing"
)

const bugSourceMarker1 = "internal/domain/review.go"
const bugSourceMarker2 = "internal/service/review_service.go"
const bugSourceMarker3 = "internal/transport/http/router.go"
const bugSourceMarker4 = "internal/transport/http/review_handler.go"

func TestBug009PendingReviewIsIncomplete(t *testing.T) {
    review := Review{PlanID: "p1", Reviewer: "alice", Decision: "pending"}
    if review.Complete() { t.Fatal("pending review was complete") }
}

func TestBug009ApprovedReviewIsComplete(t *testing.T) {
    review := Review{PlanID: "p1", Reviewer: "alice", Decision: "approved"}
    if !review.Complete() { t.Fatal("approved review was incomplete") }
}
