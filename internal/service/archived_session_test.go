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

func newArchivedTestApplication() *Application {
	return NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
}

func registerArchivedTestSlide(t *testing.T, app *Application, id string) {
	t.Helper()
	if _, err := app.RegisterSlide(context.Background(), model.Slide{ID: id, Label: "Slide", Instrument: "scope-a", CapturedAt: time.Now()}); err != nil {
		t.Fatalf("register slide: %v", err)
	}
	if _, err := app.ArchiveSlide(context.Background(), id); err != nil {
		t.Fatalf("archive slide: %v", err)
	}
}

func TestOpenSessionRefusesArchivedSlide(t *testing.T) {
	app := newArchivedTestApplication()
	registerArchivedTestSlide(t, app, "slide-archived")
	_, err := app.OpenSession(context.Background(), model.ReviewSession{ID: "session-archived", SlideID: "slide-archived", Reviewer: "reviewer-a"})
	if !errors.Is(err, model.ErrArchivedSlide) {
		t.Fatalf("open archived session error = %v, want archived slide", err)
	}
	if app.Repository().SessionExists("session-archived") {
		t.Fatal("archived slide created a session")
	}
}

func TestOpenSessionStillWorksForAvailableSlide(t *testing.T) {
	app := newArchivedTestApplication()
	if _, err := app.RegisterSlide(context.Background(), model.Slide{ID: "slide-available", Label: "Slide", Instrument: "scope-a", CapturedAt: time.Now()}); err != nil {
		t.Fatalf("register slide: %v", err)
	}
	if _, err := app.OpenSession(context.Background(), model.ReviewSession{ID: "session-available", SlideID: "slide-available", Reviewer: "reviewer-a"}); err != nil {
		t.Fatalf("open available session: %v", err)
	}
}
