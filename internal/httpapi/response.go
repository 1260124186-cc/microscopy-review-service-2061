package httpapi

import (
	"errors"
	"example.com/microscopy-review-service/internal/codec"
	"example.com/microscopy-review-service/internal/model"
	"net/http"
)

func writeNotFound(w http.ResponseWriter) { codec.WriteError(w, http.StatusNotFound, "not_found") }
func writeServiceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, model.ErrInvalid):
		status = http.StatusBadRequest
		code = "invalid_input"
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		code = "not_found"
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
		code = "conflict"
	case errors.Is(err, model.ErrClosed):
		status = http.StatusConflict
		code = "session_closed"
	case errors.Is(err, model.ErrEmpty):
		status = http.StatusUnprocessableEntity
		code = "empty_session"
	case errors.Is(err, model.ErrArchivedSlide):
		status = http.StatusConflict
		code = "archived_slide"
	}
	codec.WriteError(w, status, code)
}
func readMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		w.Header().Set("Allow", method)
		codec.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return false
	}
	return true
}
