package httpapi

import "net/http"

func setResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
func allowMethods(w http.ResponseWriter, methods ...string) {
	value := ""
	for i, method := range methods {
		if i > 0 {
			value += ", "
		}
		value += method
	}
	w.Header().Set("Allow", value)
}
func isJSON(r *http.Request) bool {
	value := r.Header.Get("Content-Type")
	return value == "" || value == "application/json" || len(value) > 16 && value[:16] == "application/json;"
}
