package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
	"sort"
	"strings"
)

func (a *Application) SearchSessions(ctx context.Context, query store.SessionQuery) ([]model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return nil, err
	}
	items := a.repo.FindSessions(query)
	sort.Slice(items, func(i, j int) bool { return items[i].OpenedAt.Before(items[j].OpenedAt) })
	return items, nil
}
func (a *Application) SearchFindings(ctx context.Context, sessionID, category string) ([]model.Finding, error) {
	if err := a.contextOK(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" {
		return nil, model.ErrInvalid
	}
	if _, err := a.repo.GetSession(sessionID); err != nil {
		return nil, err
	}
	return a.repo.FindFindings(sessionID, strings.TrimSpace(category)), nil
}
func (a *Application) QualityFrames(ctx context.Context, sessionID string, minimum float64) ([]model.Frame, error) {
	if err := a.contextOK(ctx); err != nil {
		return nil, err
	}
	if minimum < 0 || minimum > 1 {
		return nil, model.ErrInvalid
	}
	if _, err := a.repo.GetSession(sessionID); err != nil {
		return nil, err
	}
	return a.repo.FindFrames(sessionID, minimum), nil
}
