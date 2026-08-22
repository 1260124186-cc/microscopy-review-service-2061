package policy

import (
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/model"
)

func TestArchivedSlideRejectedByPolicy(t *testing.T) {
	slide := model.Slide{ID: "slide-archived", Label: "Archived", CapturedAt: time.Now(), State: model.SlideArchived}
	if SlideAllowed(slide) {
		t.Fatal("policy allowed archived slide")
	}
}
