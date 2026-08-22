package service

import (
	"context"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
	"testing"
	"time"
)

func testApp() *Application {
	return NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
}
func TestApplicationWorkflow(t *testing.T) {
	a := testApp()
	ctx := context.Background()
	_, err := a.RegisterSlide(ctx, model.Slide{ID: "s1", Label: "L1", Instrument: "scope", CapturedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.OpenSession(ctx, model.ReviewSession{ID: "r1", SlideID: "s1", Reviewer: "r"})
	if err != nil {
		t.Fatal(err)
	}
	frame, err := a.AppendFrame(ctx, "r1", model.Frame{ID: "f1", Source: "scope", Quality: .8})
	if err != nil || frame.Sequence != 1 {
		t.Fatalf("frame=%+v err=%v", frame, err)
	}
	if _, err = a.RecordFinding(ctx, "r1", model.Finding{ID: "x", Category: "quality", Note: "clear image"}); err != nil {
		t.Fatal(err)
	}
	session, err := a.FinalizeSession(ctx, "r1")
	if err != nil || session.State != model.SessionFinalized {
		t.Fatalf("session=%+v err=%v", session, err)
	}
}
func TestInvalidInputs(t *testing.T) {
	a := testApp()
	if _, err := a.RegisterSlide(context.Background(), model.Slide{ID: ""}); err != model.ErrInvalid {
		t.Fatalf("got %v", err)
	}
	if _, err := a.FinalizeSession(context.Background(), "missing"); err != model.ErrNotFound {
		t.Fatalf("got %v", err)
	}
}
