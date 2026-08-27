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

func (r *MemoryRepository) ArchiveSlide(id string, canArchive func(model.Slide, int) bool) (model.Slide, error) {
	r.lock()
	defer r.unlock()
	slide, ok := r.slides[id]
	if !ok {
		return model.Slide{}, model.ErrNotFound
	}
	active := 0
	for _, session := range r.sessions {
		if session.SlideID == id && session.State == model.SessionOpen {
			active++
		}
	}
	if !canArchive(slide, active) {
		return model.Slide{}, model.ErrConflict
	}
	slide = slide.Archive()
	r.slides[id] = model.CloneSlide(slide)
	return model.CloneSlide(slide), nil
}
