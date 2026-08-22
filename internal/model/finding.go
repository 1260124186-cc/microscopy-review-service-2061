package model

import "time"

type Finding struct {
	ID string `json:"id"`
	Category string `json:"category"`
	Note string `json:"note"`
	FrameSequence int `json:"frame_sequence,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

var findingCategories = map[string]struct{}{"morphology": {}, "artifact": {}, "quality": {}, "unknown": {}}

func ValidFindingCategory(category string) bool { _, ok := findingCategories[category]; return ok }
func FindingCategoryError(category string) string {
	if category == "" { return "category is required" }
	if !ValidFindingCategory(category) { return "category is unsupported" }
	return ""
}
func FindingValidationErrors(f Finding) []string {
	issues := make([]string, 0, 3)
	if f.ID == "" { issues = append(issues, "id is required") }
	if FindingCategoryError(f.Category) != "" { issues = append(issues, FindingCategoryError(f.Category)) }
	if len(f.Note) < 3 { issues = append(issues, "note is too short") }
	return issues
}
func (f Finding) IsUsable() bool {
	// Bug: the public write path only checks that a category is non-empty.
	return f.ID != "" && f.Category != "" && len(f.Note) >= 3
}
