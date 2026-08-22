package service

import (
	"context"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
)

func TestSummaryViewDoesNotRewriteFinalizedSession(t *testing.T) {
	app := NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: "r", SlideID: "s", Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "r", model.Frame{ID: "f", Source: "scope", Quality: .8}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FinalizeSession(ctx, "r"); err != nil {
		t.Fatal(err)
	}
	summary, err := app.SummaryForSession(ctx, "r")
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Categories) != 0 {
		t.Fatalf("summary invented categories: %#v", summary.Categories)
	}
	session, err := app.GetSession(ctx, "r")
	if err != nil {
		t.Fatal(err)
	}
	if len(session.Summary.Categories) != 0 {
		t.Fatalf("summary view rewrote stored session: %#v", session.Summary.Categories)
	}
}
