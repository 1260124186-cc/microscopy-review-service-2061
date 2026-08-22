package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFinalizedSessionRejectsFrame(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	h := NewRouter(app, metrics.NewRegistry())
	post := func(path, body string, want int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("POST %s got %d body=%s", path, res.Code, res.Body.String())
		}
		return res
	}
	post("/slides", `{"id":"s","label":"sample","instrument":"scope","captured_at":"2026-01-01T00:00:00Z"}`, http.StatusCreated)
	post("/sessions", `{"id":"r","slide_id":"s","reviewer":"alice"}`, http.StatusCreated)
	post("/sessions/r/frames", `{"frame_id":"f1","source":"scope","quality":0.8}`, http.StatusCreated)
	post("/sessions/r/finalize", "", http.StatusOK)
	post("/sessions/r/frames", `{"frame_id":"f2","source":"scope","quality":0.7}`, http.StatusConflict)
	req := httptest.NewRequest(http.MethodGet, "/sessions/r", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("GET session got %d", res.Code)
	}
	var session struct {
		Frames []struct{ ID string } `json:"frames"`
	}
	if err := json.NewDecoder(res.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	if len(session.Frames) != 1 || session.Frames[0].ID != "f1" {
		t.Fatalf("finalized session changed: %+v", session.Frames)
	}
}

func TestHTTPFrameWorkflowStillWorks(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	h := NewRouter(app, metrics.NewRegistry())
	calls := []struct {
		path, body string
		want       int
	}{
		{"/slides", `{"id":"s","label":"sample","instrument":"scope","captured_at":"2026-01-01T00:00:00Z"}`, http.StatusCreated},
		{"/sessions", `{"id":"r","slide_id":"s","reviewer":"alice"}`, http.StatusCreated},
		{"/sessions/r/frames", `{"frame_id":"f1","source":"scope","quality":0.8}`, http.StatusCreated},
	}
	for _, call := range calls {
		req := httptest.NewRequest(http.MethodPost, call.path, bytes.NewBufferString(call.body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != call.want {
			t.Fatalf("POST %s got %d", call.path, res.Code)
		}
	}
}
