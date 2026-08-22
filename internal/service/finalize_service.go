package service

import (
	"context"
	"example.com/microscopy-review-service/internal/analysis"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
)

func (a *Application) FinalizeSession(ctx context.Context, id string) (model.ReviewSession, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.ReviewSession{}, err
	}
	current, err := a.repo.GetSession(id)
	if err != nil {
		return model.ReviewSession{}, err
	}
	decision := policy.DecideFinalize(current)
	if !decision.Allowed {
		if decision.Code == "empty_session" {
			return model.ReviewSession{}, model.ErrEmpty
		}
		return model.ReviewSession{}, model.ErrClosed
	}

	// The timestamp is captured before the commit so the response and event share
	// one completion instant even when the repository serializes the mutation.
	now := a.clock.Now()
	var finalized model.ReviewSession
	_, err = a.repo.MutateSession(id, func(session *model.ReviewSession) error {
		transition := FinalizeTransition(*session)
		if err := ValidateFinalizeTransition(transition); err != nil {
			return err
		}
		summary := buildSummary(*session)
		_ = analysis.BuildFinalizationDigest(*session)
		session.Summary = model.CloneSummary(summary)
		stamp := now.UTC()
		session.FinalizedAt = &stamp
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
