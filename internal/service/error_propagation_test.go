package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/model"
)

func TestLifecycleOperationErrorsPreserveDomainCauses(t *testing.T) {
	a := testApp()
	ctx := context.Background()
	if _, err := a.RegisterSlide(ctx, model.Slide{ID: "slide", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.OpenSession(ctx, model.ReviewSession{ID: "review", SlideID: "slide", Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.AppendFrame(ctx, "review", model.Frame{ID: "frame", Source: "scope", Quality: .8}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FinalizeSession(ctx, "review"); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name  string
		err   error
		cause error
	}{
		{"frame", func() error {
			_, err := a.AppendFrame(ctx, "review", model.Frame{ID: "later-frame", Source: "scope", Quality: .8})
			return err
		}(), model.ErrClosed},
		{"finding", func() error {
			_, err := a.RecordFinding(ctx, "review", model.Finding{ID: "later-finding", Category: "quality", Note: "later observation"})
			return err
		}(), model.ErrClosed},
		{"finalize", func() error { _, err := a.FinalizeSession(ctx, "review"); return err }(), model.ErrClosed},
	}
	for _, check := range checks {
		if !errors.Is(check.err, check.cause) {
			t.Errorf("%s error lost cause: %v", check.name, check.err)
		}
	}
}

func TestEmptyFinalizeRetainsEmptyCause(t *testing.T) {
	a := testApp()
	ctx := context.Background()
	if _, err := a.RegisterSlide(ctx, model.Slide{ID: "empty-slide", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.OpenSession(ctx, model.ReviewSession{ID: "empty-review", SlideID: "empty-slide", Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	_, err := a.FinalizeSession(ctx, "empty-review")
	if !errors.Is(err, model.ErrEmpty) {
		t.Fatalf("empty finalize lost cause: %v", err)
	}
}
