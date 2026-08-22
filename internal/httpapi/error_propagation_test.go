package httpapi

import (
	"bytes"
	"context"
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

func propagationRouter(t *testing.T) (http.Handler, *service.Application) {
	t.Helper()
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	ctx := context.Background()
	if _, err := app.RegisterSlide(ctx, model.Slide{ID: "slide", Label: "sample", Instrument: "scope", CapturedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.OpenSession(ctx, model.ReviewSession{ID: "review", SlideID: "slide", Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AppendFrame(ctx, "review", model.Frame{ID: "frame", Source: "scope", Quality: .9}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FinalizeSession(ctx, "review"); err != nil {
		t.Fatal(err)
	}
	return NewRouter(app, metrics.NewRegistry()), app
}

func callPropagation(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func TestLifecycleConflictsRemainClientErrors(t *testing.T) {
	h, _ := propagationRouter(t)
	cases := []struct{ name, path, body string }{
		{"frame after completion", "/sessions/review/frames", `{"frame_id":"later-frame","source":"scope","quality":0.8}`},
		{"finding after completion", "/sessions/review/findings", `{"id":"later-finding","category":"quality","note":"later observation"}`},
		{"finalize twice", "/sessions/review/finalize", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if res := callPropagation(h, http.MethodPost, tc.path, tc.body); res.Code != http.StatusConflict {
				t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
			}
		})
	}
}

func TestUnavailableSlideConflictDoesNotBecomeInternalError(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	if err := app.Repository().PutSlide(model.Slide{ID: "archived", Label: "archived", Instrument: "scope", CapturedAt: time.Now(), State: model.SlideArchived}); err != nil {
		t.Fatal(err)
	}
	h := NewRouter(app, metrics.NewRegistry())
	res := callPropagation(h, http.MethodPost, "/sessions", `{"id":"blocked","slide_id":"archived","reviewer":"reviewer"}`)
	if res.Code != http.StatusConflict {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}
