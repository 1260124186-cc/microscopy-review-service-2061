package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
)

func newFinalizationLifecycleApp() *Application {
	return NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
}

func createFrameOnlySession(t *testing.T, app *Application, id string) context.Context {
	t.Helper()
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "slide-" + id, Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: id, SlideID: "slide-" + id, Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, id, model.Frame{ID: "frame-" + id, Source: "scope", Quality: .9}); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestFinalizeFrameOnlySessionRecordsCompletionTime(t *testing.T) {
	app := newFinalizationLifecycleApp()
	ctx := createFrameOnlySession(t, app, "review-time")
	session, err := app.FinalizeSession(ctx, "review-time")
	if err != nil {
		t.Fatal(err)
	}
	if session.State != model.SessionFinalized || session.FinalizedAt == nil {
		t.Fatalf("frame-only session was finalized without completion time: %#v", session)
	}
}

func TestFinalizedFrameOnlySessionBlocksFrameAndFinding(t *testing.T) {
	app := newFinalizationLifecycleApp()
	ctx := createFrameOnlySession(t, app, "review-closed")
	if _, err := app.FinalizeSession(ctx, "review-closed"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "review-closed", model.Frame{ID: "late-frame", Source: "scope", Quality: .8}); !errors.Is(err, model.ErrClosed) {
		t.Fatalf("append err=%v, want ErrClosed", err)
	}
	if _, err := app.RecordFinding(ctx, "review-closed", model.Finding{ID: "late-finding", Category: "artifact", Note: "late write"}); !errors.Is(err, model.ErrClosed) {
		t.Fatalf("finding err=%v, want ErrClosed", err)
	}
}
