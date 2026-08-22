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

func archiveTestApp() *Application {
	return NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
}
func archiveTestSlide(t *testing.T, app *Application, id string) {
	t.Helper()
	if _, err := app.RegisterSlide(context.Background(), model.Slide{ID: id, Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
}
func TestArchiveSlideRefusesOpenSession(t *testing.T) {
	app := archiveTestApp()
	archiveTestSlide(t, app, "s")
	if _, err := app.OpenSession(context.Background(), model.ReviewSession{ID: "session", SlideID: "s", Reviewer: "r"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ArchiveSlide(context.Background(), "s"); err != model.ErrConflict {
		t.Fatalf("err=%v, want conflict", err)
	}
	slide, _ := app.GetSlide(context.Background(), "s")
	if slide.State != model.SlideAvailable {
		t.Fatalf("slide=%s", slide.State)
	}
	if !app.Repository().SessionExists("session") {
		t.Fatal("active session disappeared")
	}
}
func TestArchiveSlideWorksWhenNoSession(t *testing.T) {
	app := archiveTestApp()
	archiveTestSlide(t, app, "s")
	slide, err := app.ArchiveSlide(context.Background(), "s")
	if err != nil {
		t.Fatal(err)
	}
	if slide.State != model.SlideArchived {
		t.Fatalf("slide=%s", slide.State)
	}
}
