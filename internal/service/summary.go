package service

import (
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
