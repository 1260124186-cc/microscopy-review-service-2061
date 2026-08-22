package model

import "time"

type Finding struct {
	ID            string    `json:"id"`
	Category      string    `json:"category"`
	Note          string    `json:"note"`
	FrameSequence int       `json:"frame_sequence,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

var findingCategories = map[string]struct{}{"morphology": {}, "artifact": {}, "quality": {}, "unknown": {}}

func ValidFindingCategory(category string) bool { _, ok := findingCategories[category]; return ok }
func (f Finding) IsUsable() bool {
	return f.ID != "" && ValidFindingCategory(f.Category) && len(f.Note) >= 3
}
