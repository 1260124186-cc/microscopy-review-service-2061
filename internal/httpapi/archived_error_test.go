package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
)

func TestArchivedSlideErrorMapping(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	if _, err := app.RegisterSlide(context.Background(), model.Slide{ID: "slide-archived", Label: "Slide", Instrument: "scope-a", CapturedAt: time.Now()}); err != nil {
		t.Fatalf("register slide: %v", err)
	}
	if _, err := app.ArchiveSlide(context.Background(), "slide-archived"); err != nil {
		t.Fatalf("archive slide: %v", err)
	}

	handler := NewRouter(app, metrics.NewRegistry())
	body := `{"id":"session-archived","slide_id":"slide-archived","reviewer":"reviewer-a"}`
	req := httptest.NewRequest(http.MethodPost, "/sessions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"error":"archived_slide"`)) {
		t.Fatalf("body=%s, want archived_slide error", rec.Body.String())
	}
}
