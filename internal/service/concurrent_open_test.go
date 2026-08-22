package service

import (
	"context"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
	"sync"
	"testing"
	"time"
)

func TestConcurrentOpenSessionKeepsSingleActiveInvariant(t *testing.T) {
	a := NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	if _, err := a.RegisterSlide(context.Background(), model.Slide{ID: "slide-1", Label: "L", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	const workers = 64
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := a.OpenSession(context.Background(), model.ReviewSession{ID: "session-" + string(rune('a'+i)), SlideID: "slide-1", Reviewer: "reviewer"})
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if successes != 1 {
		t.Fatalf("concurrent opens created %d sessions, want exactly one", successes)
	}
	if got := a.Repository().CountOpenSessions("slide-1"); got != 1 {
		t.Fatalf("stored open sessions=%d, want 1", got)
	}
}
