package httpapi

import (
	"example.com/microscopy-review-service/internal/codec"
	"example.com/microscopy-review-service/internal/model"
	"net/http"
	"strings"
)

func (r *Router) sessions(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/sessions" {
		if req.Method == http.MethodPost {
			r.createSession(w, req)
			return
		}
		if req.Method == http.MethodGet {
			items, err := r.app.ListSessions(req.Context(), req.URL.Query().Get("slide_id"))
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
	path := strings.TrimPrefix(req.URL.Path, "/sessions/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeNotFound(w)
		return
	}
	id := parts[0]
	if len(parts) == 1 {
		if !readMethod(w, req, http.MethodGet) {
			return
		}
		session, err := r.app.GetSession(req.Context(), id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		codec.WriteJSON(w, http.StatusOK, session)
		return
	}
	switch parts[1] {
	case "frames":
		if req.Method != http.MethodPost {
			readMethod(w, req, http.MethodPost)
			return
		}
		r.addFrame(w, req, id)
	case "findings":
		if req.Method != http.MethodPost {
			readMethod(w, req, http.MethodPost)
			return
		}
		r.addFinding(w, req, id)
	case "finalize":
		if req.Method != http.MethodPost {
			readMethod(w, req, http.MethodPost)
			return
		}
		r.finalize(w, req, id)
	case "summary":
		if !readMethod(w, req, http.MethodGet) {
			return
		}
		r.summary(w, req, id)
	default:
		writeNotFound(w)
	}
}
func (r *Router) createSession(w http.ResponseWriter, req *http.Request) {
	var input codec.SessionRequest
	if err := codec.DecodeBody(req, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	session, err := r.app.OpenSession(req.Context(), model.ReviewSession{ID: input.ID, SlideID: input.SlideID, Reviewer: input.Reviewer})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusCreated, session)
}
func (r *Router) addFrame(w http.ResponseWriter, req *http.Request, id string) {
	var input codec.FrameRequest
	if err := codec.DecodeBody(req, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	frame, err := r.app.AppendFrame(req.Context(), id, model.Frame{ID: input.FrameID, Source: input.Source, Quality: input.Quality, CapturedAt: input.CapturedAt})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusCreated, frame)
}
func (r *Router) addFinding(w http.ResponseWriter, req *http.Request, id string) {
	var input codec.FindingRequest
	if err := codec.DecodeBody(req, &input); err != nil {
		codec.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	finding, err := r.app.RecordFinding(req.Context(), id, model.Finding{ID: input.ID, Category: input.Category, Note: input.Note})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusCreated, finding)
}
func (r *Router) finalize(w http.ResponseWriter, req *http.Request, id string) {
	session, err := r.app.FinalizeSession(req.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusOK, session)
}

func (r *Router) summary(w http.ResponseWriter, req *http.Request, id string) {
	summary, err := r.app.SummaryForSession(req.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	codec.WriteJSON(w, http.StatusOK, summary)
}
