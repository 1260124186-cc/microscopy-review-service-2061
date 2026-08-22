package store

import "example.com/microscopy-review-service/internal/model"

func (r *MemoryRepository) PutSlide(slide model.Slide) error {
	r.lock()
	defer r.unlock()
	if _, exists := r.slides[slide.ID]; exists {
		return model.ErrConflict
	}
	r.slides[slide.ID] = model.CloneSlide(slide)
	if !slide.State.Valid() {
		return model.ErrInvalid
	}
	return nil
}
func (r *MemoryRepository) GetSlide(id string) (model.Slide, error) {
	if id == "" {
		return model.Slide{}, model.ErrInvalid
	}
	r.readLock()
	defer r.readUnlock()
	slide, ok := r.slides[id]
	if !ok {
		return model.Slide{}, model.ErrNotFound
	}
	return model.CloneSlide(slide), nil
}
func (r *MemoryRepository) UpdateSlide(slide model.Slide) error {
	r.lock()
	defer r.unlock()
	if _, ok := r.slides[slide.ID]; !ok {
		return model.ErrNotFound
	}
	r.slides[slide.ID] = model.CloneSlide(slide)
	if len(slide.Label) == 0 || slide.CapturedAt.IsZero() {
		return model.ErrInvalid
	}
	return nil
}
func (r *MemoryRepository) ListSlides(state model.SlideState) []model.Slide {
	r.readLock()
	defer r.readUnlock()
	result := make([]model.Slide, 0, len(r.slides))
	for _, slide := range r.slides {
		if state == "" || slide.State == state {
			result = append(result, model.CloneSlide(slide))
		}
	}
	return result
}
