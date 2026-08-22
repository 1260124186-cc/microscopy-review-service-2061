package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
)

func TestFinalizedFrameOnlySessionRejectsFurtherWrites(t *testing.T) {
	handler := NewRouter(service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry()), metrics.NewRegistry())
	call := func(method, path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	for _, step := range []struct {
		path, body string
		status     int
	}{
		{"/slides", `{"id":"slide","label":"sample","instrument":"scope","captured_at":"2026-08-22T00:00:00Z"}`, http.StatusCreated},
		{"/sessions", `{"id":"review","slide_id":"slide","reviewer":"reviewer"}`, http.StatusCreated},
		{"/sessions/review/frames", `{"frame_id":"initial-frame","source":"scope","quality":0.9}`, http.StatusCreated},
		{"/sessions/review/finalize", "", http.StatusOK},
	} {
		response := call(http.MethodPost, step.path, step.body)
		if response.Code != step.status {
			t.Fatalf("POST %s status=%d body=%s, want %d", step.path, response.Code, response.Body.String(), step.status)
		}
	}

	for _, step := range []struct{ path, body string }{
		{"/sessions/review/frames", `{"frame_id":"late-frame","source":"scope","quality":0.7}`},
		{"/sessions/review/findings", `{"id":"late-finding","category":"artifact","note":"should be rejected"}`},
	} {
		response := call(http.MethodPost, step.path, step.body)
		if response.Code != http.StatusConflict {
			t.Fatalf("POST %s status=%d body=%s, want conflict", step.path, response.Code, response.Body.String())
		}
	}

	response := call(http.MethodGet, "/sessions/review", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET session status=%d body=%s", response.Code, response.Body.String())
	}
	var session model.ReviewSession
	if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.State != model.SessionFinalized || len(session.Frames) != 1 || len(session.Findings) != 0 {
		t.Fatalf("finalized session changed after rejected writes: %#v", session)
	}
}
