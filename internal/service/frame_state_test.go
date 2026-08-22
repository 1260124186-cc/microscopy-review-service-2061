package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"testing"
	"time"
)

func TestDuplicateFrameFailureDoesNotPersist(t *testing.T) {
	app := testApp()
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: "r", SlideID: "s", Reviewer: "alice"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "r", model.Frame{ID: "f", Source: "scope", Quality: .8}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "r", model.Frame{ID: "f", Source: "scope", Quality: .7}); err != model.ErrConflict {
		t.Fatalf("duplicate err=%v", err)
	}
	session, err := app.GetSession(ctx, "r")
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Frames) != 1 || session.Frames[0].ID != "f" || session.Frames[0].Sequence != 1 {
		t.Fatalf("duplicate request changed timeline: %+v", session.Frames)
	}
}

func TestOpenSessionFrameWorkflowStillWorks(t *testing.T) {
	app := testApp()
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: "r", SlideID: "s", Reviewer: "alice"}); err != nil {
		t.Fatal(err)
	}
	frame, err := app.AppendFrame(ctx, "r", model.Frame{ID: "f", Source: "scope", Quality: .8})
	if err != nil || frame.Sequence != 1 {
		t.Fatalf("frame=%+v err=%v", frame, err)
	}
}
