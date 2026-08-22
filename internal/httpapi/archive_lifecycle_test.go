package httpapi

import (
	"bytes"
	"context"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestArchiveEndpointRejectsActiveSession(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	if _, err := app.RegisterSlide(context.Background(), model.Slide{ID: "s", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(context.Background(), model.ReviewSession{ID: "session", SlideID: "s", Reviewer: "r"}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/slides/s/archive", bytes.NewBufferString(""))
	rec := httptest.NewRecorder()
	NewRouter(app, metrics.NewRegistry()).ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	slide, _ := app.GetSlide(context.Background(), "s")
	if slide.State != model.SlideAvailable {
		t.Fatalf("slide=%s", slide.State)
	}
}
