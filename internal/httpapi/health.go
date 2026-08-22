package httpapi

import (
	"example.com/microscopy-review-service/internal/codec"
	"net/http"
)

func (r *Router) health(w http.ResponseWriter, _ *http.Request) {
	codec.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
