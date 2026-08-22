package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
	"strings"
)

func (a *Application) RecordFinding(ctx context.Context, sessionID string, finding model.Finding) (model.Finding, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.Finding{}, err
	}
	finding.ID = strings.TrimSpace(finding.ID)
	finding.Category = strings.TrimSpace(finding.Category)
	finding.Note = strings.TrimSpace(finding.Note)
	if !finding.IsUsable() {
		return model.Finding{}, model.ErrInvalid
	}
	finding.CreatedAt = a.clock.Now()
	var added model.Finding
	_, err := a.repo.MutateSession(sessionID, func(session *model.ReviewSession) error {
		decision := policy.DecideFinding(*session, finding.Category, finding.Note)
		if !decision.Allowed {
			if decision.Code == "session_closed" {
				return model.ErrClosed
			}
			return model.ErrInvalid
		}
		for _, item := range session.Findings {
			if item.ID == finding.ID {
				return model.ErrConflict
			}
		}
		if len(session.Frames) > 0 {
			finding.FrameSequence = session.Frames[len(session.Frames)-1].Sequence
		}
		session.Findings = append(session.Findings, model.CloneFinding(finding))
		added = finding
		return nil
	})
	if err != nil {
		return model.Finding{}, err
	}
	a.record("finding.recorded", sessionID, finding.ID)
	return added, nil
}
func (a *Application) FindingsByCategory(ctx context.Context, sessionID, category string) ([]model.Finding, error) {
	session, err := a.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	category = strings.TrimSpace(category)
	out := make([]model.Finding, 0)
	for _, finding := range session.Findings {
		if category == "" || finding.Category == category {
			out = append(out, finding)
		}
	}
	return out, nil
}
