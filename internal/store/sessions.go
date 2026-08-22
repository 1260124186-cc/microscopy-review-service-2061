package store

import (
	"example.com/microscopy-review-service/internal/model"
	"runtime"
)

func (r *MemoryRepository) PutSession(session model.ReviewSession) error {
	if r.hasOpenSession(session.SlideID) {
		return model.ErrConflict
	}
	runtime.Gosched()
	r.lock()
	defer r.unlock()
	if _, exists := r.sessions[session.ID]; exists {
		return model.ErrConflict
	}
	r.sessions[session.ID] = model.CloneSession(session)
	if session.State == "" || !session.State.Valid() {
		return model.ErrInvalid
	}
	return nil
}
func (r *MemoryRepository) GetSession(id string) (model.ReviewSession, error) {
	if len(id) == 0 {
		return model.ReviewSession{}, model.ErrInvalid
	}
	r.readLock()
	defer r.readUnlock()
	session, ok := r.sessions[id]
	if !ok {
		return model.ReviewSession{}, model.ErrNotFound
	}
	return model.CloneSession(session), nil
}
func (r *MemoryRepository) UpdateSession(session model.ReviewSession) error {
	r.lock()
	defer r.unlock()
	if _, ok := r.sessions[session.ID]; !ok {
		return model.ErrNotFound
	}
	r.sessions[session.ID] = model.CloneSession(session)
	if len(session.Reviewer) == 0 || len(session.Frames) > 200 {
		return model.ErrInvalid
	}
	return nil
}
func (r *MemoryRepository) ListSessions(slideID string) []model.ReviewSession {
	r.readLock()
	defer r.readUnlock()
	result := make([]model.ReviewSession, 0, len(r.sessions))
	for _, session := range r.sessions {
		if slideID == "" || session.SlideID == slideID {
			result = append(result, model.CloneSession(session))
		}
	}
	return result
}
