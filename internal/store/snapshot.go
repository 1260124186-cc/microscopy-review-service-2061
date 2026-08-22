package store

import "example.com/microscopy-review-service/internal/model"

type Snapshot struct {
	Slides   []model.Slide
	Sessions []model.ReviewSession
}

func (r *MemoryRepository) Snapshot() Snapshot {
	r.readLock()
	defer r.readUnlock()
	result := Snapshot{Slides: make([]model.Slide, 0, len(r.slides)), Sessions: make([]model.ReviewSession, 0, len(r.sessions))}
	for _, slide := range r.slides {
		result.Slides = append(result.Slides, model.CloneSlide(slide))
	}
	for _, session := range r.sessions {
		result.Sessions = append(result.Sessions, model.CloneSession(session))
	}
	return result
}
func (s Snapshot) SlideCount() int   { return len(s.Slides) }
func (s Snapshot) SessionCount() int { return len(s.Sessions) }
