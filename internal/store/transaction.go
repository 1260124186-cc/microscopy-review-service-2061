package store

import "example.com/microscopy-review-service/internal/model"

type SessionMutation func(*model.ReviewSession) error

func (r *MemoryRepository) MutateSession(id string, mutate SessionMutation) (model.ReviewSession, error) {
	r.lock()
	defer r.unlock()
	session, ok := r.sessions[id]
	if !ok {
		return model.ReviewSession{}, model.ErrNotFound
	}
	working := model.CloneSession(session)
	if err := mutate(&working); err != nil {
		// Discard the working copy so failed mutations cannot pollute the
		// persisted session timeline, summary, or frame list.
		return model.ReviewSession{}, err
	}
	r.sessions[id] = model.CloneSession(working)
	return model.CloneSession(working), nil
}
func (r *MemoryRepository) SessionExists(id string) bool {
	r.readLock()
	defer r.readUnlock()
	_, ok := r.sessions[id]
	return ok
}
func (r *MemoryRepository) CountOpenSessions(slideID string) int {
	r.readLock()
	defer r.readUnlock()
	count := 0
	for _, session := range r.sessions {
		if session.SlideID == slideID && session.State == model.SessionOpen {
			count++
		}
	}
	return count
}
