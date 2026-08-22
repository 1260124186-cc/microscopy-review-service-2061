package model

import (
	"strings"
	"time"
)

type ValidationIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func ValidateSlide(slide Slide) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 4)
	if strings.TrimSpace(slide.ID) == "" {
		issues = append(issues, ValidationIssue{"id", "required"})
	}
	if strings.TrimSpace(slide.Label) == "" {
		issues = append(issues, ValidationIssue{"label", "required"})
	}
	if strings.TrimSpace(slide.Instrument) == "" {
		issues = append(issues, ValidationIssue{"instrument", "required"})
	}
	if slide.CapturedAt.IsZero() {
		issues = append(issues, ValidationIssue{"captured_at", "required"})
	}
	return issues
}
func ValidateSession(session ReviewSession) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 3)
	if strings.TrimSpace(session.ID) == "" {
		issues = append(issues, ValidationIssue{"id", "required"})
	}
	if strings.TrimSpace(session.SlideID) == "" {
		issues = append(issues, ValidationIssue{"slide_id", "required"})
	}
	if strings.TrimSpace(session.Reviewer) == "" {
		issues = append(issues, ValidationIssue{"reviewer", "required"})
	}
	return issues
}
func ValidateFrame(frame Frame) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 3)
	if frame.ID == "" {
		issues = append(issues, ValidationIssue{"frame_id", "required"})
	}
	if frame.Source == "" {
		issues = append(issues, ValidationIssue{"source", "required"})
	}
	if !frame.ValidQuality() {
		issues = append(issues, ValidationIssue{"quality", "must be between 0 and 1"})
	}
	return issues
}
func ValidateFinding(finding Finding) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 3)
	if finding.ID == "" {
		issues = append(issues, ValidationIssue{"id", "required"})
	}
	if !ValidFindingCategory(finding.Category) {
		issues = append(issues, ValidationIssue{"category", "unsupported"})
	}
	if len(strings.TrimSpace(finding.Note)) < 3 {
		issues = append(issues, ValidationIssue{"note", "too_short"})
	}
	return issues
}
func NormalizeCapturedAt(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	return value.UTC().Truncate(time.Microsecond)
}
