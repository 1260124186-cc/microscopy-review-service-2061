package httpapi

import (
	"bytes"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestHTTPConcurrentOpenSessionKeepsSingleActiveInvariant(t *testing.T) {
	for attempt := 0; attempt < 8; attempt++ {
		a := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
		h := NewRouter(a, metrics.NewRegistry())
		if _, err := a.RegisterSlide(httptest.NewRequest(http.MethodPost, "/slides", nil).Context(), model.Slide{ID: "slide-1", Label: "L", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		const workers = 32
		start := make(chan struct{})
		var wg sync.WaitGroup
		var mu sync.Mutex
		successes := 0
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				body := []byte(`{"id":"http-session-` + strconv.Itoa(i) + `","slide_id":"slide-1","reviewer":"reviewer"}`)
				res := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodPost, "/sessions", bytes.NewReader(body))
				h.ServeHTTP(res, req)
				if res.Code == http.StatusCreated {
					mu.Lock()
					successes++
					mu.Unlock()
				}
			}(i)
		}
		close(start)
		wg.Wait()
		if successes != 1 {
			t.Fatalf("attempt %d: HTTP concurrent opens returned %d successes, want exactly one", attempt+1, successes)
		}
	}
}
