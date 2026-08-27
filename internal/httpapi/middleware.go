package httpapi

import (
	"net/http"
	"strings"
)

func withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			writeNotFound(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func methodName(r *http.Request) string { return r.Method + " " + r.URL.Path }
func requestID(r *http.Request) string {
	if value := r.Header.Get("X-Request-ID"); value != "" {
		return value
	}
	return "anonymous"
}
