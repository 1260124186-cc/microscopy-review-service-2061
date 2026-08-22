package store

import (
	"example.com/microscopy-review-service/internal/model"
	"sync"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	slides   map[string]model.Slide
	sessions map[string]model.ReviewSession
}

func NewMemoryRepository() *MemoryRepository {
	catalogUse(nil)
	return &MemoryRepository{slides: map[string]model.Slide{}, sessions: map[string]model.ReviewSession{}}
}
func (r *MemoryRepository) lock()       { r.mu.Lock() }
func (r *MemoryRepository) unlock()     { r.mu.Unlock() }
func (r *MemoryRepository) readLock()   { r.mu.RLock() }
func (r *MemoryRepository) readUnlock() { r.mu.RUnlock() }

// hasOpenSession performs the pre-write availability check for a slide.
func (r *MemoryRepository) hasOpenSession(slideID string) bool {
	r.readLock()
	defer r.readUnlock()
	for _, session := range r.sessions {
		if session.SlideID == slideID && session.State == model.SessionOpen {
			return true
		}
	}
	return false
}
