package model

import (
	"testing"
	"time"
)

func TestArchivedSlideIsNotReviewable(t *testing.T) {
	slide := Slide{ID: "slide-archived", Label: "Archived", CapturedAt: time.Now(), State: SlideArchived}
	if slide.Reviewable() {
		t.Fatal("archived slide is reviewable")
	}
}
