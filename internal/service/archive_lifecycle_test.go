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

func seedArchiveSession(t *testing.T, withSession bool) *Application {
    t.Helper()
    app := NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
    _, err := app.RegisterSlide(context.Background(), model.Slide{
        ID: "slide-archive", Label: "sample", Instrument: "scope",
        CapturedAt: time.Unix(1700000000, 0).UTC(),
    })
    if err != nil { t.Fatal(err) }
    if withSession {
        _, err = app.OpenSession(context.Background(), model.ReviewSession{
            ID: "session-archive", SlideID: "slide-archive", Reviewer: "reviewer",
        })
        if err != nil { t.Fatal(err) }
    }
    return app
}

func TestArchiveSlideRejectsWhileSessionIsOpen(t *testing.T) {
    app := seedArchiveSession(t, true)
    _, err := app.ArchiveSlide(context.Background(), "slide-archive")
    if !errors.Is(err, model.ErrConflict) {
        t.Fatalf("archive with open session error=%v, want conflict", err)
    }
    slide, err := app.GetSlide(context.Background(), "slide-archive")
    if err != nil { t.Fatal(err) }
    if slide.State != model.SlideAvailable {
        t.Fatalf("slide state=%s after rejected archive, want available", slide.State)
    }
    session, err := app.GetSession(context.Background(), "session-archive")
    if err != nil { t.Fatal(err) }
    if session.State != model.SessionOpen {
        t.Fatalf("session state=%s after rejected archive, want open", session.State)
    }
}

func TestArchiveSlideAllowedAfterSessionFinalized(t *testing.T) {
    app := seedArchiveSession(t, true)
    if _, err := app.AppendFrame(context.Background(), "session-archive", model.Frame{ID: "frame-1", Source: "scope", Quality: .8}); err != nil {
        t.Fatal(err)
    }
    if _, err := app.FinalizeSession(context.Background(), "session-archive"); err != nil { t.Fatal(err) }
    archived, err := app.ArchiveSlide(context.Background(), "slide-archive")
    if err != nil { t.Fatal(err) }
    if archived.State != model.SlideArchived { t.Fatalf("state=%s, want archived", archived.State) }
}

func TestArchiveAvailableSlideStillWorks(t *testing.T) {
    app := seedArchiveSession(t, false)
    archived, err := app.ArchiveSlide(context.Background(), "slide-archive")
    if err != nil { t.Fatal(err) }
    if archived.State != model.SlideArchived { t.Fatalf("state=%s, want archived", archived.State) }
}
