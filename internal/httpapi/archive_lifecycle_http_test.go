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
    "example.com/microscopy-review-service/internal/service"
    "example.com/microscopy-review-service/internal/store"
)

func archiveRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
    t.Helper()
    req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    return rec
}

func TestHTTPArchiveSlideRejectsWhileSessionIsOpen(t *testing.T) {
    app := service.NewApplication(store.NewMemoryRepository(), audit.NewEventLog(), metrics.NewRegistry())
    handler := NewRouter(app, app.Metrics())
    captured := time.Unix(1700000000, 0).UTC().Format(time.RFC3339)
    if rec := archiveRequest(t, handler, http.MethodPost, "/slides", `{"id":"slide-http-archive","label":"sample","instrument":"scope","captured_at":"`+captured+`"}`); rec.Code != http.StatusCreated {
        t.Fatalf("create slide status=%d body=%s", rec.Code, rec.Body.String())
    }
    if rec := archiveRequest(t, handler, http.MethodPost, "/sessions", `{"id":"session-http-archive","slide_id":"slide-http-archive","reviewer":"reviewer"}`); rec.Code != http.StatusCreated {
        t.Fatalf("create session status=%d body=%s", rec.Code, rec.Body.String())
    }
    if rec := archiveRequest(t, handler, http.MethodPost, "/slides/slide-http-archive/archive", ``); rec.Code != http.StatusConflict {
        t.Fatalf("archive status=%d body=%s, want 409", rec.Code, rec.Body.String())
    }
    slide, err := app.GetSlide(context.Background(), "slide-http-archive")
    if err != nil { t.Fatal(err) }
    if slide.State != "available" { t.Fatalf("slide state=%s after rejected archive", slide.State) }
}
