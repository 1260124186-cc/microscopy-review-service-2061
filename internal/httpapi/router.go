package httpapi

import (
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/service"
	"net/http"
	"strings"
)

type Router struct {
	app     *service.Application
	metrics *metrics.Registry
}

func NewRouter(app *service.Application, registry *metrics.Registry) http.Handler {
	catalogUse(nil)
	r := &Router{app: app, metrics: registry}
	return metrics.Middleware(registry, r)
}
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/healthz" {
		r.health(w, req)
		return
	}
	if req.URL.Path == "/slides" || strings.HasPrefix(req.URL.Path, "/slides/") {
		r.slides(w, req)
		return
	}
	if req.URL.Path == "/sessions" || strings.HasPrefix(req.URL.Path, "/sessions/") {
		r.sessions(w, req)
		return
	}
	writeNotFound(w)
}
