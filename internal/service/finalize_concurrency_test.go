package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
)

type finalizeGateClock struct {
	calls   atomic.Int32
	ready   chan struct{}
	release <-chan struct{}
}

func (c *finalizeGateClock) Now() time.Time {
	if c.calls.Add(1) <= 2 {
		select {
		case c.ready <- struct{}{}:
		default:
		}
		select {
		case <-c.release:
		case <-time.After(250 * time.Millisecond):
		}
	}
	return time.Unix(1700000000, 0).UTC()
}

func newFinalizeApp(t *testing.T) *Application {
	t.Helper()
	return NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
}

func seedFinalizeSession(t *testing.T, app *Application) {
	t.Helper()
	ctx := context.Background()
	_, err := app.RegisterSlide(ctx, model.Slide{ID: "slide-1", Label: "sample", Instrument: "scope", CapturedAt: time.Unix(1700000000, 0)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.OpenSession(ctx, model.ReviewSession{ID: "session-1", SlideID: "slide-1", Reviewer: "reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.AppendFrame(ctx, "session-1", model.Frame{ID: "frame-1", Source: "scope", Quality: .8})
	if err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentFinalizeIsSingleCommit(t *testing.T) {
	app := newFinalizeApp(t)
	seedFinalizeSession(t, app)
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	app.clock = &finalizeGateClock{ready: ready, release: release}

	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := app.FinalizeSession(context.Background(), "session-1")
			results <- err
		}()
	}
	select {
	case <-ready:
		select {
		case <-ready:
		case <-time.After(100 * time.Millisecond):
		}
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	close(results)

	successes := 0
	closed := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, model.ErrClosed):
			closed++
		default:
			t.Fatalf("unexpected finalize error: %v", err)
		}
	}
	if successes != 1 || closed != 1 {
		t.Fatalf("concurrent finalization successes=%d closed=%d, want 1/1", successes, closed)
	}
	if got := app.Events(); len(got) != 4 {
		t.Fatalf("event count=%d, want 4 total including setup and one finalize", len(got))
	}
	stored, err := app.GetSession(context.Background(), "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.State != model.SessionFinalized || stored.Summary.FrameCount != 1 {
		t.Fatalf("stored finalized session = %#v", stored)
	}
}

func TestNormalFinalizeWorkflowStillWorks(t *testing.T) {
	app := newFinalizeApp(t)
	seedFinalizeSession(t, app)
	finalized, err := app.FinalizeSession(context.Background(), "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if finalized.State != model.SessionFinalized || finalized.Summary.FrameCount != 1 || finalized.Summary.MeanQuality != .8 {
		t.Fatalf("finalized session = %#v", finalized)
	}
}
