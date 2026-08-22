package audit

import (
	"example.com/microscopy-review-service/internal/model"
	"fmt"
	"strings"
)

func BuildNarrative(session model.ReviewSession) string {
	parts := []string{fmt.Sprintf("session %s", session.ID), fmt.Sprintf("frames=%d", len(session.Frames)), fmt.Sprintf("findings=%d", len(session.Findings))}
	if session.Summary.MeanQuality > 0 {
		parts = append(parts, fmt.Sprintf("quality=%.2f", session.Summary.MeanQuality))
	}
	return strings.Join(parts, " ")
}
func CompactCategories(session model.ReviewSession) []string {
	result := make([]string, 0, len(session.Summary.Categories))
	for category := range session.Summary.Categories {
		result = append(result, category)
	}
	return result
}
