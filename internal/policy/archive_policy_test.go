package policy

import (
	"example.com/microscopy-review-service/internal/model"
	"testing"
	"time"
)

func TestArchivePolicyRejectsOpenSession(t *testing.T) {
	slide := model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now(), State: model.SlideAvailable}
	if decision := DecideArchive(slide, 1); decision.Allowed {
		t.Fatalf("archive policy allowed active session: %+v", decision)
	}
	if decision := DecideArchive(slide, 0); !decision.Allowed {
		t.Fatalf("archive policy rejected idle slide: %+v", decision)
	}
}
