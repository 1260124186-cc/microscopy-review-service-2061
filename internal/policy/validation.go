package policy

import (
	"example.com/microscopy-review-service/internal/model"
	"strings"
)

func SlideAllowed(slide model.Slide) bool {
	return slide.IsUsable() && len(strings.TrimSpace(slide.Label)) <= 200
}
func SessionAllowed(session model.ReviewSession) bool {
	return session.ID != "" && session.SlideID != "" && session.Reviewer != "" && StateAllowed(session.State)
}
func FrameAllowed(frame model.Frame) bool { return frame.IsUsable() && frame.Sequence >= 0 }
func FindingAllowed(finding model.Finding) bool {
	return finding.IsUsable() && NoteSizeOK(finding.Note)
}
func CategoryAllowed(category string) bool {
	for _, candidate := range model.CategoryList() {
		if category == candidate {
			return true
		}
	}
	return false
}
func NormalizeNote(note string) string { return strings.TrimSpace(note) }

func FinalizeReady(session model.ReviewSession) bool {
	return session.HasFrames() && session.State.Valid()
}
