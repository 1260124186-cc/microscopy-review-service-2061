package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
)

func TestSummaryEndpointDoesNotContaminateStoredSession(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "slide", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: "review", SlideID: "slide", Reviewer: "r"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "review", model.Frame{ID: "frame", Source: "scope", Quality: .9}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RecordFinding(ctx, "review", model.Finding{ID: "finding", Category: "quality", Note: "clear image"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FinalizeSession(ctx, "review"); err != nil {
		t.Fatal(err)
	}
	h := NewRouter(app, metrics.NewRegistry())
	summaryRecorder := httptest.NewRecorder()
	h.ServeHTTP(summaryRecorder, httptest.NewRequest(http.MethodGet, "/sessions/review/summary", nil))
	if summaryRecorder.Code != http.StatusOK {
		t.Fatalf("summary status=%d body=%s", summaryRecorder.Code, summaryRecorder.Body.String())
	}
	var summary model.Summary
	if err := json.Unmarshal(summaryRecorder.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.Categories) != 1 || summary.Categories["quality"] != 1 {
		t.Fatalf("summary invented categories: %#v", summary.Categories)
	}
	rawRecorder := httptest.NewRecorder()
	h.ServeHTTP(rawRecorder, httptest.NewRequest(http.MethodGet, "/sessions/review", bytes.NewBuffer(nil)))
	var session model.ReviewSession
	if err := json.Unmarshal(rawRecorder.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if len(session.Summary.Categories) != 1 || session.Summary.Categories["quality"] != 1 {
		t.Fatalf("stored session summary was contaminated: %#v", session.Summary.Categories)
	}
}
