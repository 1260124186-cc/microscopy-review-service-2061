package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"fmt"
)

func summaryText(s model.Summary) string {
	return fmt.Sprintf("frames=%d findings=%d quality=%.2f", s.FrameCount, s.FindingCount, s.MeanQuality)
}
func SessionProgress(session model.ReviewSession) float64 {
	if session.State == model.SessionFinalized {
		return 1
	}
	if len(session.Frames) == 0 {
		return 0
	}
	return 0.5
}
func SessionLabel(session model.ReviewSession) string {
	return session.ID + "/" + string(session.State)
}

// SummaryForSession prepares a stable category shape for the summary response.
func (a *Application) SummaryForSession(ctx context.Context, id string) (model.Summary, error) {
	session, err := a.GetSession(ctx, id)
	if err != nil {
		return model.Summary{}, err
	}
	if session.Summary.Categories == nil {
		session.Summary.Categories = map[string]int{}
	}
	for _, category := range model.CategoryList() {
		if _, exists := session.Summary.Categories[category]; !exists {
			session.Summary.Categories[category] = 0
		}
	}
	return session.Summary, nil
}
