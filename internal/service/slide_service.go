package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
	"strings"
)

func (a *Application) RegisterSlide(ctx context.Context, slide model.Slide) (model.Slide, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.Slide{}, err
	}
	slide.ID = strings.TrimSpace(slide.ID)
	slide.Label = strings.TrimSpace(slide.Label)
	slide.Instrument = strings.TrimSpace(slide.Instrument)
	if slide.ID == "" || slide.Label == "" || slide.Instrument == "" || slide.CapturedAt.IsZero() {
		return model.Slide{}, model.ErrInvalid
	}
	slide.State = model.SlideAvailable
	slide.CreatedAt = a.clock.Now()
	if err := a.repo.PutSlide(slide); err != nil {
		return model.Slide{}, err
	}
	a.record("slide.registered", slide.ID, slide.Label)
	return slide, nil
}
func (a *Application) GetSlide(ctx context.Context, id string) (model.Slide, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.Slide{}, err
	}
	return a.repo.GetSlide(strings.TrimSpace(id))
}
func (a *Application) ListSlides(ctx context.Context, state model.SlideState) ([]model.Slide, error) {
	if err := a.contextOK(ctx); err != nil {
		return nil, err
	}
	if state != "" && !state.Valid() {
		return nil, model.ErrInvalid
	}
	return a.repo.ListSlides(state), nil
}
func (a *Application) ArchiveSlide(ctx context.Context, id string) (model.Slide, error) {
	slide, err := a.GetSlide(ctx, id)
	if err != nil {
		return model.Slide{}, err
	}
	hasOpenSession := a.repo.HasOpenSession(slide.ID)
	if decision := policy.DecideArchive(slide, hasOpenSession); !decision.Allowed {
		return model.Slide{}, model.ErrConflict
	}
	if err := a.repo.UpdateSlide(slide.Archive()); err != nil {
		return model.Slide{}, err
	}
	a.record("slide.archived", slide.ID, "")
	return slide.Archive(), nil
}
