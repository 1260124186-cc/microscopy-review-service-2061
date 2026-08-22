package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
	"strings"
)

func (a *Application) OpenSession(ctx context.Context, session model.ReviewSession) (model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.ReviewSession{}, err
	}
	session.ID = strings.TrimSpace(session.ID)
	session.SlideID = strings.TrimSpace(session.SlideID)
	session.Reviewer = strings.TrimSpace(session.Reviewer)
	if session.ID == "" || session.SlideID == "" || session.Reviewer == "" {
		return model.ReviewSession{}, model.ErrInvalid
	}
	slide, err := a.repo.GetSlide(session.SlideID)
	if err != nil {
		return model.ReviewSession{}, err
	}
	if !policy.SlideAllowed(slide) {
		if slide.State == model.SlideArchived {
			return model.ReviewSession{}, model.ErrArchivedSlide
		}
		return model.ReviewSession{}, model.ErrConflict
	}
	if a.repo.CountOpenSessions(session.SlideID) > 0 {
		return model.ReviewSession{}, model.ErrConflict
	}
	session.State = model.SessionOpen
	session.OpenedAt = a.clock.Now()
	session.Frames = []model.Frame{}
	session.Findings = []model.Finding{}
	if err := a.repo.PutSession(session); err != nil {
		return model.ReviewSession{}, err
	}
	a.record("session.opened", session.ID, session.SlideID)
	return session, nil
}
func (a *Application) GetSession(ctx context.Context, id string) (model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.ReviewSession{}, err
	}
	return a.repo.GetSession(strings.TrimSpace(id))
}
func (a *Application) ListSessions(ctx context.Context, slideID string) ([]model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return nil, err
	}
	return a.repo.ListSessions(strings.TrimSpace(slideID)), nil
}
