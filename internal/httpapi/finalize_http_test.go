package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
)

func postFinalizeJSON(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestFinalizedSessionRejectsSecondHTTPFinalize(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	handler := NewRouter(app, app.Metrics())
	captured := time.Unix(1700000000, 0).UTC().Format(time.RFC3339)
	if rec := postFinalizeJSON(t, handler, "/slides", `{"id":"slide-1","label":"sample","instrument":"scope","captured_at":"`+captured+`"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create slide status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := postFinalizeJSON(t, handler, "/sessions", `{"id":"session-1","slide_id":"slide-1","reviewer":"reviewer"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create session status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := postFinalizeJSON(t, handler, "/sessions/session-1/frames", `{"frame_id":"frame-1","source":"scope","quality":0.8}`); rec.Code != http.StatusCreated {
		t.Fatalf("append frame status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := postFinalizeJSON(t, handler, "/sessions/session-1/finalize", `{}`); rec.Code != http.StatusOK {
		t.Fatalf("first finalize status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := postFinalizeJSON(t, handler, "/sessions/session-1/finalize", `{}`); rec.Code != http.StatusConflict {
		t.Fatalf("second finalize status=%d body=%s, want 409", rec.Code, rec.Body.String())
	}
}

func TestHTTPFinalizeWorkflowStillWorks(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	handler := NewRouter(app, app.Metrics())
	captured := time.Unix(1700000000, 0).UTC().Format(time.RFC3339)
	steps := []struct {
		path string
		body string
	}{
		{"/slides", `{"id":"slide-2","label":"sample","instrument":"scope","captured_at":"` + captured + `"}`},
		{"/sessions", `{"id":"session-2","slide_id":"slide-2","reviewer":"reviewer"}`},
		{"/sessions/session-2/frames", `{"frame_id":"frame-2","source":"scope","quality":0.8}`},
	}
	for _, step := range steps {
		status := postFinalizeJSON(t, handler, step.path, step.body).Code
		if status != http.StatusCreated {
			t.Fatalf("%s status=%d", step.path, status)
		}
	}
	if rec := postFinalizeJSON(t, handler, "/sessions/session-2/finalize", `{}`); rec.Code != http.StatusOK {
		t.Fatalf("finalize status=%d body=%s", rec.Code, rec.Body.String())
	}
}
