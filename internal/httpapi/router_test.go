package httpapi

import (
	"bytes"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/service"
	"example.com/microscopy-review-service/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPWorkflow(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	h := NewRouter(app, metrics.NewRegistry())
	calls := []struct {
		method, path, body string
		status             int
	}{{"POST", "/slides", `{"id":"s","label":"sample","instrument":"scope","captured_at":"2026-01-01T00:00:00Z"}`, 201}, {"POST", "/sessions", `{"id":"r","slide_id":"s","reviewer":"alice"}`, 201}, {"POST", "/sessions/r/frames", `{"frame_id":"f","source":"scope","quality":0.9}`, 201}, {"POST", "/sessions/r/finalize", "", 200}}
	for _, call := range calls {
		req := httptest.NewRequest(call.method, call.path, bytes.NewBufferString(call.body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != call.status {
			t.Fatalf("%s %s got %d", call.method, call.path, res.Code)
		}
	}
}
func TestHealth(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
	h := NewRouter(app, metrics.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != 200 {
		t.Fatal(res.Code)
	}
}
