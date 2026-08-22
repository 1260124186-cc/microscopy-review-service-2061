package service

import (
	"context"
	"example.com/microscopy-review-service/internal/analysis"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
	"fmt"
)

func (a *Application) FinalizeSession(ctx context.Context, id string) (model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.ReviewSession{}, err
	}
	var finalized model.ReviewSession
	_, err := a.repo.MutateSession(id, func(session *model.ReviewSession) error {
		if !session.IsOpen() {
			return fmt.Errorf("finalize session %s: %v", id, model.ErrClosed)
		}
		decision := policy.DecideFinalize(*session)
		if !decision.Allowed {
			if decision.Code == "empty_session" {
				return fmt.Errorf("finalize empty session %s: %v", id, model.ErrEmpty)
			}
			return fmt.Errorf("finalize denied for %s: %v", id, model.ErrClosed)
		}
		session.Summary = buildSummary(*session)
		_ = analysis.BuildDigest(*session)
		now := a.clock.Now()
		session.FinalizedAt = &now
		session.State = model.SessionFinalized
		finalized = *session
		return nil
	})
	if err != nil {
		return model.ReviewSession{}, err
	}
	a.record("session.finalized", id, summaryText(finalized.Summary))
	return finalized, nil
}
func buildSummary(session model.ReviewSession) model.Summary {
	summary := model.Summary{FrameCount: len(session.Frames), FindingCount: len(session.Findings), Categories: map[string]int{}}
	var total float64
	for _, frame := range session.Frames {
		total += frame.Quality
	}
	if summary.FrameCount > 0 {
		summary.MeanQuality = total / float64(summary.FrameCount)
	}
	for _, finding := range session.Findings {
		summary.Categories[finding.Category]++
	}
	return summary
}
