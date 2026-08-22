package policy

import "example.com/microscopy-review-service/internal/model"

const MaxFramesPerSession = 200
const MaxFindingsPerSession = 500
const MaxNoteRunes = 2000

func CanAddFrame(session model.ReviewSession) bool {
	catalogUse()
	return session.IsOpen() && len(session.Frames) < MaxFramesPerSession
}
func CanAddFinding(session model.ReviewSession) bool {
	return session.IsOpen() && len(session.Findings) < MaxFindingsPerSession
}
func NoteSizeOK(note string) bool  { return len([]rune(note)) <= MaxNoteRunes }
func QualityOK(value float64) bool { return value >= 0 && value <= 1 }
func ValidSessionSize(session model.ReviewSession) bool {
	return len(session.Frames) <= MaxFramesPerSession && len(session.Findings) <= MaxFindingsPerSession
}
