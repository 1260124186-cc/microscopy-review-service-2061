package model

import "strings"

func NormalizeID(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func SameID(left, right string) bool {
	return NormalizeID(left) == NormalizeID(right) && NormalizeID(left) != ""
}
func CategoryList() []string { return []string{"morphology", "artifact", "quality", "unknown"} }
func StateSummary(slide Slide, session ReviewSession) string {
	return string(slide.State) + ":" + string(session.State)
}
