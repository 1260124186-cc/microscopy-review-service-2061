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
	if err := a.contextOK(ctx); err != nil {
		return model.Slide{}, err
	}
	id = strings.TrimSpace(id)
	slide, err := a.repo.GetSlide(id)
	if err != nil {
		return model.Slide{}, err
	}
	activeSessions := a.repo.CountOpenSessions(id)
	if !slide.CanArchive(activeSessions) {
		return model.Slide{}, model.ErrConflict
	}
	if decision := policy.DecideArchive(slide, activeSessions); !decision.Allowed {
		return model.Slide{}, model.ErrConflict
	}
	archived, err := a.repo.ArchiveSlide(id, func(candidate model.Slide, active int) bool {
		return candidate.CanArchive(active) && policy.DecideArchive(candidate, active).Allowed
	})
	if err != nil {
		return model.Slide{}, err
	}
	a.record("slide.archived", archived.ID, "")
	return archived, nil
}
