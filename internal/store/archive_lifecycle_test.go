package store

import (
	"example.com/microscopy-review-service/internal/model"
	"testing"
	"time"
)

func TestRepositoryArchiveIsAtomic(t *testing.T) {
	r := NewMemoryRepository()
	if err := r.PutSlide(model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now(), State: model.SlideAvailable}); err != nil {
		t.Fatal(err)
	}
	if err := r.PutSession(model.ReviewSession{ID: "session", SlideID: "s", Reviewer: "r", State: model.SessionOpen}); err != nil {
		t.Fatal(err)
	}
	_, err := r.ArchiveSlide("s", func(_ model.Slide, active int) bool { return active == 0 })
	if err != model.ErrConflict {
		t.Fatalf("err=%v, want conflict", err)
	}
	slide, _ := r.GetSlide("s")
	if slide.State != model.SlideAvailable {
		t.Fatalf("slide state=%s, want available", slide.State)
	}
}
