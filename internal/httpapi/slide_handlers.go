package httpapi

import (
	"example.com/microscopy-review-service/internal/codec"
	"example.com/microscopy-review-service/internal/model"
	"net/http"
	"strings"
)

func (r *Router) slides(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/slides" {
		if req.Method == http.MethodPost {
			r.createSlide(w, req)
			return
		}
		if req.Method == http.MethodGet {
			items, err := r.app.ListSlides(req.Context(), model.SlideState(req.URL.Query().Get("state")))
			if err != nil {
				writeServiceError(w, err)
				return
			}
			codec.WriteJSON(w, http.StatusOK, items)
			return
		}
		readMethod(w, req, http.MethodGet)
		return
	}
	id := strings.TrimPrefix(req.URL.Path, "/slides/")
	if strings.HasSuffix(id, "/archive") {
		if req.Method != http.MethodPost {
			readMethod(w, req, http.MethodPost)
			return
		}
		r.archiveSlide(w, req, strings.TrimSuffix(id, "/archive"))
		return
	}
	if !readMethod(w, req, http.MethodGet) {
		return
	}
	slide, err := r.app.GetSlide(req.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusOK, slide)
}
func (r *Router) createSlide(w http.ResponseWriter, req *http.Request) {
	var input codec.SlideRequest
	if err := codec.DecodeBody(req, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	slide, err := r.app.RegisterSlide(req.Context(), model.Slide{ID: input.ID, Label: input.Label, Instrument: input.Instrument, CapturedAt: input.CapturedAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusCreated, slide)
}

func (r *Router) archiveSlide(w http.ResponseWriter, req *http.Request, id string) {
	slide, err := r.app.ArchiveSlide(req.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusOK, slide)
}
